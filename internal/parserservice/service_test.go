package parserservice

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mohan9182/envelo/internal/clock"
	"github.com/mohan9182/envelo/internal/db"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/extract"
	"github.com/mohan9182/envelo/internal/repo"
	sqliterepo "github.com/mohan9182/envelo/internal/repo/sqlite"
)

func newService(t *testing.T) *Service {
	t.Helper()

	dbs, err := db.Open(filepath.Join(t.TempDir(), "envelo.db"))
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	t.Cleanup(func() { dbs.Close() })

	now := clock.NowStamp()
	ctx := context.Background()

	mailboxes := sqliterepo.NewMailboxRepo(dbs)
	if err := mailboxes.Create(ctx, repo.Mailbox{
		ID: "mb1", Label: "HDFC", Host: "imap.test", Port: 993, TLS: "implicit",
		Username: "me", PasswordEnc: "enc:v1:x", Folders: []string{"INBOX"},
		PollIntervalSec: 300, Enabled: true, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("seeding mailbox: %v", err)
	}

	notifiers := sqliterepo.NewNotifierRepo(dbs)
	for _, notifier := range []repo.Notifier{
		{ID: "n1", Name: "push", Kind: "ntfy", URL: "https://ntfy.sh", Topic: "envelo",
			Enabled: true, CreatedAt: now, UpdatedAt: now},
		{ID: "n2", Name: "ledger", Kind: "webhook", URL: "https://api.test/spend",
			Enabled: true, CreatedAt: now, UpdatedAt: now},
	} {
		if err := notifiers.Create(ctx, notifier); err != nil {
			t.Fatalf("seeding notifier: %v", err)
		}
	}

	parserRepo := sqliterepo.NewParserRepo(dbs)
	return New(parserRepo, mailboxes, notifiers)
}

func baseInput() Input {
	return Input{
		Name:       "IDFC card spend",
		NotifierID: "n1",
		MailboxIDs: []string{"mb1"},
		Conditions: []ConditionInput{{Field: "from", Operator: "endsWith", Value: "@idfcfirstbank.com"}},
		Fields:     []FieldInput{{Key: "amount"}, {Key: "merchant"}},
	}
}

func completeTemplate() TemplateInput {
	return TemplateInput{
		Name: "IDFC v1",
		Segments: []extract.Segment{
			{Kind: extract.KindText, Value: "INR "},
			{Kind: extract.KindSlot, Field: "amount"},
			{Kind: extract.KindText, Value: " at "},
			{Kind: extract.KindSlot, Field: "merchant"},
			{Kind: extract.KindText, Value: "."},
		},
	}
}

func TestCreateWithACompleteTemplateIsOK(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	input := baseInput()
	input.Templates = []TemplateInput{completeTemplate()}

	parser, err := svc.Create(ctx, input)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if parser.State != StateOK {
		t.Fatalf("state = %q, want %q", parser.State, StateOK)
	}
	if len(parser.Templates) != 1 || !parser.Templates[0].Complete {
		t.Fatalf("templates = %+v", parser.Templates)
	}
	if parser.ConditionsMode != ModeAll {
		t.Fatalf("mode = %q", parser.ConditionsMode)
	}
	for _, field := range parser.Fields {
		if field.Type != "string" {
			t.Fatalf("field %q has type %q", field.Key, field.Type)
		}
	}
	if !parser.Enabled {
		t.Fatal("a new parser should start enabled")
	}
}

func TestDefaultPayloadFollowsTheNotifierKind(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	ntfyInput := baseInput()
	ntfyInput.Templates = []TemplateInput{completeTemplate()}
	ntfyParser, err := svc.Create(ctx, ntfyInput)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !strings.Contains(ntfyParser.PayloadTemplate, `"title"`) {
		t.Fatalf("ntfy payload = %s", ntfyParser.PayloadTemplate)
	}

	hookInput := baseInput()
	hookInput.Name = "IDFC webhook"
	hookInput.NotifierID = "n2"
	hookInput.Templates = []TemplateInput{completeTemplate()}
	hookParser, err := svc.Create(ctx, hookInput)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !strings.Contains(hookParser.PayloadTemplate, `"parser"`) ||
		!strings.Contains(hookParser.PayloadTemplate, "{{data}}") {
		t.Fatalf("webhook payload = %s", hookParser.PayloadTemplate)
	}
}

func TestParserWithoutTemplatesIsNoTemplates(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	parser, err := svc.Create(ctx, baseInput())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if parser.State != StateNoTemplates {
		t.Fatalf("state = %q", parser.State)
	}
}

func TestAddingAFieldMarksTemplatesIncomplete(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	input := baseInput()
	input.Templates = []TemplateInput{completeTemplate()}
	parser, err := svc.Create(ctx, input)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	update := baseInput()
	update.Fields = append(update.Fields, FieldInput{Key: "posted_on"})
	update.Templates = []TemplateInput{completeTemplate()}

	updated, err := svc.Update(ctx, parser.ID, update)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.State != StateIncomplete {
		t.Fatalf("state = %q, want %q", updated.State, StateIncomplete)
	}
	if updated.Templates[0].Complete {
		t.Fatal("the template is still marked complete")
	}
}

func TestValidation(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	cases := []struct {
		name   string
		mutate func(*Input)
		code   string
	}{
		{"no name", func(in *Input) { in.Name = " " }, "invalid_name"},
		{"no notifier", func(in *Input) { in.NotifierID = "" }, "missing_notifier"},
		{"unknown notifier", func(in *Input) { in.NotifierID = "nope" }, "unknown_notifier"},
		{"no mailboxes", func(in *Input) { in.MailboxIDs = nil }, "missing_mailboxes"},
		{"unknown mailbox", func(in *Input) { in.MailboxIDs = []string{"nope"} }, "unknown_mailbox"},
		{"no conditions", func(in *Input) { in.Conditions = nil }, "missing_conditions"},
		{"bad condition field", func(in *Input) { in.Conditions[0].Field = "body" }, "invalid_condition_field"},
		{"bad operator", func(in *Input) { in.Conditions[0].Operator = "looksLike" }, "invalid_operator"},
		{"empty value", func(in *Input) { in.Conditions[0].Value = " " }, "empty_condition_value"},
		{"bad regex", func(in *Input) {
			in.Conditions[0].Operator = "matches"
			in.Conditions[0].Value = "([a-z"
		}, "invalid_regex"},
		{"bad field key", func(in *Input) { in.Fields[0].Key = "Amount" }, "invalid_field_key"},
		{"duplicate key", func(in *Input) { in.Fields[1].Key = "amount" }, "duplicate_field_key"},
		{"unknown template field", func(in *Input) {
			in.Templates = []TemplateInput{{Name: "t", Segments: []extract.Segment{
				{Kind: extract.KindText, Value: "x"},
				{Kind: extract.KindSlot, Field: "missing"},
			}}}
		}, "unknown_field"},
		{"duplicate template name", func(in *Input) {
			in.Templates = []TemplateInput{completeTemplate(), completeTemplate()}
		}, "duplicate_template_name"},
		{"unknown placeholder", func(in *Input) { in.PayloadTemplate = `{"x": "{{data.ammount}}"}` }, "unknown_placeholder"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := baseInput()
			testCase.mutate(&input)

			_, err := svc.Create(ctx, input)
			if err == nil {
				t.Fatal("Create accepted invalid input")
			}
			if typed := apperrors.From(err); typed.Code != testCase.code {
				t.Fatalf("code = %q, want %q (%v)", typed.Code, testCase.code, err)
			}
		})
	}
}

func TestAddTemplateTurnsADraftIntoAWorkingParser(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	parser, err := svc.Create(ctx, baseInput())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if parser.State != StateNoTemplates {
		t.Fatalf("state = %q", parser.State)
	}

	updated, err := svc.AddTemplate(ctx, parser.ID, completeTemplate())
	if err != nil {
		t.Fatalf("AddTemplate: %v", err)
	}
	if updated.State != StateOK {
		t.Fatalf("state = %q, want %q", updated.State, StateOK)
	}
	if len(updated.Templates) != 1 {
		t.Fatalf("templates = %+v", updated.Templates)
	}
}

func TestDeleteRemovesTheParser(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	parser, err := svc.Create(ctx, baseInput())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := svc.Delete(ctx, parser.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.Get(ctx, parser.ID); err == nil {
		t.Fatal("the parser still exists")
	} else if typed := apperrors.From(err); typed.Status != 404 {
		t.Fatalf("status = %d", typed.Status)
	}
}

func TestFieldTypesAreValidatedAndStored(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	input := baseInput()
	input.Templates = []TemplateInput{{
		Name: "with a date",
		Segments: []extract.Segment{
			{Kind: extract.KindText, Value: "INR "},
			{Kind: extract.KindSlot, Field: "amount"},
			{Kind: extract.KindText, Value: " on "},
			{Kind: extract.KindSlot, Field: "posted_on"},
		},
	}}
	input.Fields = []FieldInput{{Key: "amount"}, {Key: "posted_on", Type: "date"}}

	parser, err := svc.Create(ctx, input)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if parser.Fields[1].Type != "date" {
		t.Fatalf("field type was not stored: %+v", parser.Fields[1])
	}

	// A type outside the contract is refused before anything is written.
	input.Fields = []FieldInput{{Key: "amount", Type: "money"}}
	input.Templates = nil
	_, err = svc.Create(ctx, input)
	if err == nil {
		t.Fatal("an unknown field type was accepted")
	}
	if apperrors.From(err).Code != "invalid_field_type" {
		t.Fatalf("code = %q", apperrors.From(err).Code)
	}
}
