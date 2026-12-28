package extract

import (
	"errors"
	"strings"
	"testing"
)

func TestEvaluateReturnsTheFirstCompleteTemplate(t *testing.T) {
	body := fixture(t, "idfc_body.txt")

	newest := idfcTemplate()
	older := idfcTemplate()
	older.ID = "t-old"
	older.Name = "IDFC v1"

	result, err := Evaluate([]Template{newest, older}, idfcFields(), body)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if result.Template == nil || result.Template.ID != "t-new" {
		t.Fatalf("winner = %+v", result.Template)
	}
	if len(result.TiedWith) != 1 || result.TiedWith[0] != "IDFC v1" {
		t.Fatalf("ties = %v", result.TiedWith)
	}
	if result.Document["amount"] != "569.00" {
		t.Fatalf("document = %v", result.Document)
	}
}

func TestEvaluateReportsEveryFailure(t *testing.T) {
	body := fixture(t, "idfc_reworded.txt")

	result, err := Evaluate([]Template{idfcTemplate()}, idfcFields(), body)
	if !errors.Is(err, ErrNoTemplate) {
		t.Fatalf("err = %v, want ErrNoTemplate", err)
	}
	if result.Template != nil || len(result.Document) != 0 {
		t.Fatalf("a document was returned for a failed extraction: %+v", result.Document)
	}
	if len(result.Failures) != 1 {
		t.Fatalf("failures = %+v", result.Failures)
	}

	failure := result.Failures[0]
	if failure.TemplateName != "IDFC v3" {
		t.Fatalf("template name = %q", failure.TemplateName)
	}
	if !strings.Contains(failure.Anchor, "was spent using your") {
		t.Fatalf("anchor = %q", failure.Anchor)
	}
}

func TestEvaluateSkipsATemplateThatDoesNotMapEveryField(t *testing.T) {
	body := fixture(t, "idfc_body.txt")

	incomplete := Template{
		ID:   "t-partial",
		Name: "IDFC partial",
		Segments: []Segment{
			{Kind: KindText, Value: "INR "},
			{Kind: KindSlot, Field: "amount"},
			{Kind: KindText, Value: "."},
		},
	}

	result, err := Evaluate([]Template{incomplete, idfcTemplate()}, idfcFields(), body)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if result.Template == nil || result.Template.ID != "t-new" {
		t.Fatalf("winner = %+v", result.Template)
	}
	if len(result.Failures) != 1 {
		t.Fatalf("failures = %+v", result.Failures)
	}
	if result.Failures[0].TemplateName != "IDFC partial" {
		t.Fatalf("failure = %+v", result.Failures[0])
	}
	if !strings.Contains(result.Failures[0].Field, "card_last4") {
		t.Fatalf("missing fields = %q", result.Failures[0].Field)
	}
	if !strings.Contains(result.Failures[0].Reason, "does not map every declared field") {
		t.Fatalf("reason = %q", result.Failures[0].Reason)
	}
}

func TestEvaluateRefusesToGuessWithoutFields(t *testing.T) {
	if _, err := Evaluate([]Template{idfcTemplate()}, nil, "anything"); err == nil {
		t.Fatal("evaluate accepted a parser with no declared fields")
	}
}

func TestEvaluateWithoutTemplates(t *testing.T) {
	result, err := Evaluate(nil, idfcFields(), "anything")
	if !errors.Is(err, ErrNoTemplate) {
		t.Fatalf("err = %v", err)
	}
	if len(result.Failures) != 0 {
		t.Fatalf("failures = %+v", result.Failures)
	}
}
