package evaluatorservice

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mohan9182/envelo/internal/clock"
	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/extract"
	"github.com/mohan9182/envelo/internal/repo"
	sqliterepo "github.com/mohan9182/envelo/internal/repo/sqlite"
)

const body = `From: alerts@idfcfirstbank.com
To: me@example.com
Subject: Card transaction
Date: Sat, 29 Nov 2026 11:14:00 +0000
Content-Type: text/plain; charset=utf-8

Your card was used for INR 4,500.00 at AMAZON on 29 Nov 2026.
`

type fixture struct {
	svc      *Service
	parsers  *sqliterepo.ParserRepo
	matches  *sqliterepo.MatchRepo
	mailbox  *repo.Mailbox
	message  repo.Message
	fetches  int
	fetchErr error
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	dbs, err := db.Open(filepath.Join(t.TempDir(), "envelo.db"))
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	t.Cleanup(func() { dbs.Close() })

	ctx := context.Background()
	now := clock.NowStamp()

	mailboxes := sqliterepo.NewMailboxRepo(dbs)
	mailbox := repo.Mailbox{
		ID: "mb1", Label: "IDFC", Host: "imap.test", Port: 993, TLS: "implicit",
		Username: "me", PasswordEnc: "enc:v1:x", Folders: []string{"INBOX"},
		PollIntervalSec: 300, Enabled: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := mailboxes.Create(ctx, mailbox); err != nil {
		t.Fatalf("seeding mailbox: %v", err)
	}

	notifiers := sqliterepo.NewNotifierRepo(dbs)
	if err := notifiers.Create(ctx, repo.Notifier{
		ID: "n1", Name: "push", Kind: "ntfy", URL: "https://ntfy.test", Topic: "envelo",
		Enabled: true, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("seeding notifier: %v", err)
	}

	messages := sqliterepo.NewMessageRepo(dbs)
	message := repo.Message{
		ID: "msg1", MailboxID: "mb1", Folder: "INBOX", UIDValidity: 7, UID: 42,
		MessageID: "<abc@idfc>", From: "alerts@idfcfirstbank.com", To: "me@example.com",
		Subject: "Card transaction", ReceivedAt: now, StoredAt: now,
	}
	if inserted, err := messages.Insert(ctx, message); err != nil || !inserted {
		t.Fatalf("storing message: %v", err)
	}

	parsers := sqliterepo.NewParserRepo(dbs)
	matches := sqliterepo.NewMatchRepo(dbs)

	return &fixture{
		svc:     New(parsers, matches),
		parsers: parsers,
		matches: matches,
		mailbox: &mailbox,
		message: message,
	}
}

func (f *fixture) fetch(ctx context.Context) ([]byte, error) {
	f.fetches++
	if f.fetchErr != nil {
		return nil, f.fetchErr
	}
	return []byte(body), nil
}

func segmentsJSON(t *testing.T, segments ...extract.Segment) string {
	t.Helper()
	encoded, err := json.Marshal(segments)
	if err != nil {
		t.Fatalf("encoding segments: %v", err)
	}
	return string(encoded)
}

func (f *fixture) addParser(t *testing.T, id string, mutate func(*repo.Parser)) {
	t.Helper()

	parser := repo.Parser{
		ID: id, Name: "IDFC " + id, Enabled: true, NotifierID: "n1",
		ConditionsMode: "ALL", State: "OK", PayloadTemplate: `{"data": {{data}}}`,
		MailboxIDs: []string{"mb1"},
		Fields: []repo.ParserField{
			{ID: id + "f1", Key: "amount"},
			{ID: id + "f2", Key: "merchant"},
		},
		Conditions: []repo.ParserCondition{
			{ID: id + "c1", Field: "from", Operator: "endsWith", Value: "@idfcfirstbank.com"},
		},
		Templates: []repo.ParserTemplate{{
			ID: id + "t1", Name: "v1", Complete: true, CreatedAt: clock.NowStamp(),
			Segments: segmentsJSON(t,
				extract.Segment{Kind: extract.KindText, Value: "INR "},
				extract.Segment{Kind: extract.KindSlot, Field: "amount"},
				extract.Segment{Kind: extract.KindText, Value: " at "},
				extract.Segment{Kind: extract.KindSlot, Field: "merchant"},
				extract.Segment{Kind: extract.KindText, Value: " on "},
			),
		}},
		CreatedAt: clock.NowStamp(),
		UpdatedAt: clock.NowStamp(),
	}
	if mutate != nil {
		mutate(&parser)
	}
	if err := f.parsers.Create(context.Background(), parser); err != nil {
		t.Fatalf("seeding parser: %v", err)
	}
}

func (f *fixture) matchesFor(t *testing.T) []repo.MatchRow {
	t.Helper()
	rows, err := f.matches.List(context.Background(), repo.MatchFilter{})
	if err != nil {
		t.Fatalf("listing matches: %v", err)
	}
	return rows
}

func TestHandleMessageStoresTheDocument(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "p1", nil)

	if err := f.svc.HandleMessage(context.Background(), f.mailbox, f.message, f.fetch); err != nil {
		t.Fatalf("HandleMessage: %v", err)
	}

	rows := f.matchesFor(t)
	if len(rows) != 1 {
		t.Fatalf("matches = %d, want 1", len(rows))
	}
	if rows[0].Status != StatusPendingDelivery {
		t.Fatalf("status = %q", rows[0].Status)
	}
	if rows[0].TemplateID != "p1t1" {
		t.Fatalf("template = %q", rows[0].TemplateID)
	}
	if rows[0].TiedWith != "[]" {
		t.Fatalf("tiedWith = %q, want []", rows[0].TiedWith)
	}

	var document map[string]string
	if err := json.Unmarshal([]byte(rows[0].Document), &document); err != nil {
		t.Fatalf("document is not JSON: %v", err)
	}
	if document["amount"] != "4,500.00" || document["merchant"] != "AMAZON" {
		t.Fatalf("document = %v", document)
	}
}

func TestHandleMessageFetchesTheBodyOnceForTwoParsers(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "p1", nil)
	f.addParser(t, "p2", func(parser *repo.Parser) { parser.Name = "second" })

	if err := f.svc.HandleMessage(context.Background(), f.mailbox, f.message, f.fetch); err != nil {
		t.Fatalf("HandleMessage: %v", err)
	}

	if f.fetches != 1 {
		t.Fatalf("body fetched %d times, want 1", f.fetches)
	}
	if rows := f.matchesFor(t); len(rows) != 2 {
		t.Fatalf("matches = %d, want 2", len(rows))
	}
}

func TestHandleMessageRespectsConditionsDisabledAndEmptyParsers(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "disabled", func(parser *repo.Parser) { parser.Enabled = false })
	f.addParser(t, "empty", func(parser *repo.Parser) {
		parser.State = "NO_TEMPLATES"
		parser.Templates = nil
	})
	f.addParser(t, "offmailbox", func(parser *repo.Parser) { parser.MailboxIDs = []string{} })
	f.addParser(t, "nofrom", func(parser *repo.Parser) {
		parser.Conditions[0].Value = "@hdfcbank.com"
	})

	if err := f.svc.HandleMessage(context.Background(), f.mailbox, f.message, f.fetch); err != nil {
		t.Fatalf("HandleMessage: %v", err)
	}

	if rows := f.matchesFor(t); len(rows) != 0 {
		t.Fatalf("matches = %d, want 0 (%v)", len(rows), rows)
	}
	if f.fetches != 0 {
		t.Fatalf("the body was fetched %d times for no qualifying parser", f.fetches)
	}
}

func TestHandleMessageRecordsAFailedExtraction(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "p1", func(parser *repo.Parser) {
		// The anchor exists, the closing one does not: the merchant capture has
		// nowhere to stop.
		parser.Templates[0].Segments = segmentsJSON(t,
			extract.Segment{Kind: extract.KindText, Value: "INR "},
			extract.Segment{Kind: extract.KindSlot, Field: "amount"},
			extract.Segment{Kind: extract.KindText, Value: " NEVER APPEARS "},
			extract.Segment{Kind: extract.KindSlot, Field: "merchant"},
		)
	})

	if err := f.svc.HandleMessage(context.Background(), f.mailbox, f.message, f.fetch); err != nil {
		t.Fatalf("HandleMessage: %v", err)
	}

	rows := f.matchesFor(t)
	if len(rows) != 1 || rows[0].Status != StatusFailedExtraction {
		t.Fatalf("rows = %v", rows)
	}

	var failures []extract.Failure
	if err := json.Unmarshal([]byte(rows[0].Diagnostics), &failures); err != nil {
		t.Fatalf("diagnostics are not JSON: %v", err)
	}
	if len(failures) != 1 {
		t.Fatalf("failures = %v", failures)
	}
	if failures[0].TemplateName == "" || !strings.Contains(failures[0].Anchor, "NEVER APPEARS") {
		t.Fatalf("failure does not name the anchor: %+v", failures[0])
	}
}

func TestHandleMessageRecordsAnUnfetchableBody(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "p1", nil)
	f.fetchErr = errors.New("the server hung up")

	if err := f.svc.HandleMessage(context.Background(), f.mailbox, f.message, f.fetch); err != nil {
		t.Fatalf("HandleMessage: %v", err)
	}

	rows := f.matchesFor(t)
	if len(rows) != 1 || rows[0].Status != StatusFailedExtraction {
		t.Fatalf("rows = %v", rows)
	}
	if !strings.Contains(rows[0].Diagnostics, "hung up") {
		t.Fatalf("diagnostics = %q", rows[0].Diagnostics)
	}
}

func TestHandleMessageIsIdempotentPerParser(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "p1", nil)

	for i := 0; i < 2; i++ {
		if err := f.svc.HandleMessage(context.Background(), f.mailbox, f.message, f.fetch); err != nil {
			t.Fatalf("HandleMessage: %v", err)
		}
	}
	if rows := f.matchesFor(t); len(rows) != 1 {
		t.Fatalf("matches = %d, want 1", len(rows))
	}
}

func TestHandleMessageRepairsAFailedExtractionWhenATemplateChanges(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "p1", func(parser *repo.Parser) {
		parser.Templates[0].Segments = segmentsJSON(t,
			extract.Segment{Kind: extract.KindText, Value: "INR "},
			extract.Segment{Kind: extract.KindSlot, Field: "amount"},
			extract.Segment{Kind: extract.KindText, Value: " NEVER APPEARS "},
			extract.Segment{Kind: extract.KindSlot, Field: "merchant"},
		)
	})
	ctx := context.Background()
	if err := f.svc.HandleMessage(ctx, f.mailbox, f.message, f.fetch); err != nil {
		t.Fatalf("first HandleMessage: %v", err)
	}

	parser, err := f.parsers.Get(ctx, "p1")
	if err != nil || parser == nil {
		t.Fatalf("reading parser: %v", err)
	}
	parser.Templates[0].Segments = segmentsJSON(t,
		extract.Segment{Kind: extract.KindText, Value: "INR "},
		extract.Segment{Kind: extract.KindSlot, Field: "amount"},
		extract.Segment{Kind: extract.KindText, Value: " at "},
		extract.Segment{Kind: extract.KindSlot, Field: "merchant"},
		extract.Segment{Kind: extract.KindText, Value: " on "},
	)
	if err := f.parsers.Update(ctx, *parser); err != nil {
		t.Fatalf("updating parser: %v", err)
	}

	if err := f.svc.HandleMessage(ctx, f.mailbox, f.message, f.fetch); err != nil {
		t.Fatalf("second HandleMessage: %v", err)
	}

	rows := f.matchesFor(t)
	if len(rows) != 1 {
		t.Fatalf("matches = %d, want 1", len(rows))
	}
	if rows[0].Status != StatusPendingDelivery {
		t.Fatalf("status = %q, want %q", rows[0].Status, StatusPendingDelivery)
	}
	var document map[string]string
	if err := json.Unmarshal([]byte(rows[0].Document), &document); err != nil {
		t.Fatalf("document is not JSON: %v", err)
	}
	if document["merchant"] != "AMAZON" {
		t.Fatalf("document = %v", document)
	}
}

func TestHandleMessageDoesNotOverwriteADeliveredMatch(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "p1", nil)
	ctx := context.Background()
	if err := f.svc.HandleMessage(ctx, f.mailbox, f.message, f.fetch); err != nil {
		t.Fatalf("HandleMessage: %v", err)
	}

	rows := f.matchesFor(t)
	if len(rows) != 1 {
		t.Fatalf("matches = %d, want 1", len(rows))
	}
	if err := f.matches.MarkDelivered(ctx, rows[0].ID, clock.NowStamp()); err != nil {
		t.Fatalf("marking delivered: %v", err)
	}

	if err := f.svc.HandleMessage(ctx, f.mailbox, f.message, f.fetch); err != nil {
		t.Fatalf("second HandleMessage: %v", err)
	}
	parser, err := f.parsers.Get(ctx, "p1")
	if err != nil || parser == nil {
		t.Fatalf("reading parser: %v", err)
	}
	parser.Templates[0].Segments = segmentsJSON(t,
		extract.Segment{Kind: extract.KindText, Value: " at "},
		extract.Segment{Kind: extract.KindSlot, Field: "merchant"},
		extract.Segment{Kind: extract.KindText, Value: "."},
		extract.Segment{Kind: extract.KindSlot, Field: "amount"},
	)
	if err := f.parsers.Update(ctx, *parser); err != nil {
		t.Fatalf("updating parser: %v", err)
	}
	if err := f.svc.HandleMessage(ctx, f.mailbox, f.message, f.fetch); err != nil {
		t.Fatalf("third HandleMessage: %v", err)
	}

	rows = f.matchesFor(t)
	if len(rows) != 1 || rows[0].Status != "DELIVERED" {
		t.Fatalf("a delivered match changed: %+v", rows)
	}
}

func TestPreviewWritesNothing(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "p1", nil)

	parser, err := f.parsers.Get(context.Background(), "p1")
	if err != nil || parser == nil {
		t.Fatalf("reading parser: %v", err)
	}

	preview, err := f.svc.Preview(context.Background(), parser, f.message, nil, f.fetch)
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if !preview.ConditionsPassed {
		t.Fatal("the conditions did not pass")
	}
	if preview.Document["merchant"] != "AMAZON" {
		t.Fatalf("document = %v", preview.Document)
	}
	if preview.TemplateName != "v1" {
		t.Fatalf("template = %q", preview.TemplateName)
	}
	if rows := f.matchesFor(t); len(rows) != 0 {
		t.Fatalf("preview wrote %d matches", len(rows))
	}
}

func TestPreviewTriesTheDraftTemplateFirst(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "p1", nil)

	parser, err := f.parsers.Get(context.Background(), "p1")
	if err != nil || parser == nil {
		t.Fatalf("reading parser: %v", err)
	}

	// The saved template stops the merchant at " on "; the draft lets it run on,
	// so the document tells which one produced it.
	draft := &extract.Template{
		ID:   "draft",
		Name: "in progress",
		Segments: []extract.Segment{
			{Kind: extract.KindText, Value: "INR "},
			{Kind: extract.KindSlot, Field: "amount"},
			{Kind: extract.KindText, Value: " at "},
			{Kind: extract.KindSlot, Field: "merchant"},
		},
	}

	preview, err := f.svc.Preview(context.Background(), parser, f.message, draft, f.fetch)
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if !preview.Draft {
		t.Fatal("the preview did not credit the draft")
	}
	if preview.TemplateName != "in progress" {
		t.Fatalf("template = %q, want the draft", preview.TemplateName)
	}
	if preview.Document["merchant"] == "AMAZON" {
		t.Fatalf("the saved template won: %v", preview.Document)
	}
	if rows := f.matchesFor(t); len(rows) != 0 {
		t.Fatalf("preview wrote %d matches", len(rows))
	}
}

func TestPreviewReportsConditionsAndFailures(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "p1", func(parser *repo.Parser) {
		parser.Conditions[0].Value = "@hdfcbank.com"
	})

	parser, err := f.parsers.Get(context.Background(), "p1")
	if err != nil || parser == nil {
		t.Fatalf("reading parser: %v", err)
	}

	preview, err := f.svc.Preview(context.Background(), parser, f.message, nil, f.fetch)
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	if preview.ConditionsPassed {
		t.Fatal("the conditions passed unexpectedly")
	}
	if f.fetches != 0 {
		t.Fatal("the body was fetched although the conditions failed")
	}
}

func TestHandleMessageNormalisesADateFieldToUTC(t *testing.T) {
	f := newFixture(t)
	f.addParser(t, "p1", func(parser *repo.Parser) {
		parser.Fields = append(parser.Fields, repo.ParserField{ID: "p1f3", Key: "when", Type: "date"})
		parser.Templates[0].Segments = segmentsJSON(t,
			extract.Segment{Kind: extract.KindText, Value: "INR "},
			extract.Segment{Kind: extract.KindSlot, Field: "amount"},
			extract.Segment{Kind: extract.KindText, Value: " at "},
			extract.Segment{Kind: extract.KindSlot, Field: "merchant"},
			extract.Segment{Kind: extract.KindText, Value: " on "},
			extract.Segment{Kind: extract.KindSlot, Field: "when"},
			extract.Segment{Kind: extract.KindText, Value: "."},
		)
	})

	if err := f.svc.HandleMessage(context.Background(), f.mailbox, f.message, f.fetch); err != nil {
		t.Fatalf("HandleMessage: %v", err)
	}

	rows := f.matchesFor(t)
	if len(rows) != 1 || rows[0].Status != StatusPendingDelivery {
		t.Fatalf("rows = %+v", rows)
	}

	var document map[string]string
	if err := json.Unmarshal([]byte(rows[0].Document), &document); err != nil {
		t.Fatalf("document is not JSON: %v", err)
	}
	if document["when"] != "2026-11-29T00:00:00Z" {
		t.Fatalf("when = %q, want a UTC timestamp", document["when"])
	}
	if document["merchant"] != "AMAZON" {
		t.Fatalf("merchant = %q", document["merchant"])
	}
}
