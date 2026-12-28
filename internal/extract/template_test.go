package extract

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("reading fixture %s: %v", name, err)
	}
	return Normalize(string(raw))
}

// idfcTemplate is the template a user would build by selecting the four values
// in the sample email.
func idfcTemplate() Template {
	return Template{
		ID:   "t-new",
		Name: "IDFC v3",
		Segments: []Segment{
			{Kind: KindText, Value: "INR "},
			{Kind: KindSlot, Field: "amount"},
			{Kind: KindText, Value: " was spent using your IDFC FIRST Bank Credit Card ending XX"},
			{Kind: KindSlot, Field: "card_last4"},
			{Kind: KindText, Value: " at "},
			{Kind: KindSlot, Field: "merchant"},
			{Kind: KindText, Value: " on "},
			{Kind: KindSlot, Field: "posted_on"},
			{Kind: KindText, Value: " at "},
			{Kind: KindSlot, Field: "posted_at"},
			{Kind: KindText, Value: "."},
		},
	}
}

func idfcFields() []Field {
	return []Field{
		{Key: "amount"},
		{Key: "card_last4"},
		{Key: "merchant"},
		{Key: "posted_on"},
		{Key: "posted_at"},
	}
}

func TestExtractFindsEveryField(t *testing.T) {
	document, err := idfcTemplate().Extract(fixture(t, "idfc_body.txt"))
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}

	want := map[string]string{
		"amount":     "569.00",
		"card_last4": "2483",
		"merchant":   "FRESHTOHOME FOODS PRIV",
		"posted_on":  "29 NOV 2026",
		"posted_at":  "11:14 AM",
	}
	for field, expected := range want {
		if got := document[field]; got != expected {
			t.Errorf("%s = %q, want %q", field, got, expected)
		}
	}
}

func TestExtractResolvesRepeatedAnchorByOrder(t *testing.T) {
	body := "a at 1 on 2 at 3."
	template := Template{
		ID:   "t",
		Name: "repeated",
		Segments: []Segment{
			{Kind: KindText, Value: "a at "},
			{Kind: KindSlot, Field: "first"},
			{Kind: KindText, Value: " on "},
			{Kind: KindSlot, Field: "second"},
			{Kind: KindText, Value: " at "},
			{Kind: KindSlot, Field: "third"},
			{Kind: KindText, Value: "."},
		},
	}

	document, err := template.Extract(body)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if document["first"] != "1" || document["second"] != "2" || document["third"] != "3" {
		t.Fatalf("document = %v", document)
	}
}

func TestExtractFailsNamingTheAnchorWhenTheWordingChanges(t *testing.T) {
	_, err := idfcTemplate().Extract(fixture(t, "idfc_reworded.txt"))
	if err == nil {
		t.Fatal("a reworded message extracted successfully")
	}

	var fieldError *FieldError
	if !errors.As(err, &fieldError) {
		t.Fatalf("error is not a FieldError: %v", err)
	}
	if fieldError.Anchor != " was spent using your IDFC FIRST Bank Credit Card ending XX" {
		t.Fatalf("anchor = %q", fieldError.Anchor)
	}
	if fieldError.Field != "amount" {
		t.Fatalf("field = %q", fieldError.Field)
	}
	if fieldError.Reason != "closing anchor not found" {
		t.Fatalf("reason = %q", fieldError.Reason)
	}
}

func TestExtractRejectsAnEmptyValue(t *testing.T) {
	body := "INR  was spent using your IDFC"
	template := Template{
		ID:   "t",
		Name: "empty",
		Segments: []Segment{
			{Kind: KindText, Value: "INR "},
			{Kind: KindSlot, Field: "amount"},
			{Kind: KindText, Value: " was spent"},
		},
	}

	_, err := template.Extract(body)
	var fieldError *FieldError
	if !errors.As(err, &fieldError) || fieldError.Field != "amount" {
		t.Fatalf("err = %v", err)
	}
	if fieldError.Reason != "the captured value is empty" {
		t.Fatalf("reason = %q", fieldError.Reason)
	}
}

func TestExtractRejectsAdjacentFields(t *testing.T) {
	template := Template{
		ID:   "t",
		Name: "adjacent",
		Segments: []Segment{
			{Kind: KindSlot, Field: "a"},
			{Kind: KindSlot, Field: "b"},
			{Kind: KindText, Value: "end"},
		},
	}
	if _, err := template.Extract("something end"); err == nil {
		t.Fatal("adjacent fields were accepted")
	}
}

func TestExtractLastSlotRunsToEndOfLine(t *testing.T) {
	body := "first line\nsecond 42\nthird"
	template := Template{
		ID:   "t",
		Name: "last",
		Segments: []Segment{
			{Kind: KindText, Value: "second "},
			{Kind: KindSlot, Field: "value"},
		},
	}

	document, err := template.Extract(body)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if document["value"] != "42" {
		t.Fatalf("value = %q", document["value"])
	}
}

func TestComposeSortsOutOfOrderSelections(t *testing.T) {
	body := fixture(t, "idfc_body.txt")
	fields := idfcFields()

	positions := map[string]string{
		"amount":     "569.00",
		"card_last4": "2483",
		"merchant":   "FRESHTOHOME FOODS PRIV",
		"posted_on":  "29 NOV 2026",
	}

	// Deliberately supplied newest-first rather than left-to-right.
	var selections []Selection
	for _, field := range []string{"posted_on", "merchant", "card_last4", "amount"} {
		value := positions[field]
		start := strings.Index(body, value)
		if start < 0 {
			t.Fatalf("fixture is missing %q", value)
		}
		selections = append(selections, Selection{Start: start, End: start + len(value), Field: field})
	}

	segments, err := Compose(body, selections)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if segments[0].Kind != KindText {
		t.Fatalf("template does not start with an anchor: %+v", segments)
	}

	document, err := Template{ID: "t", Name: "composed", Segments: segments}.Extract(body)
	if err != nil {
		t.Fatalf("Extract(composed): %v", err)
	}
	for field, expected := range positions {
		if document[field] != expected {
			t.Errorf("%s = %q, want %q", field, document[field], expected)
		}
	}

	missing := (Template{Segments: segments}).MissingFields(fields)
	if len(missing) != 1 || missing[0] != "posted_at" {
		t.Fatalf("MissingFields = %v", missing)
	}
}

func TestComposeRejectsOverlappingAndAdjacentSelections(t *testing.T) {
	body := "INR 569.00 was spent"

	if _, err := Compose(body, []Selection{
		{Start: 4, End: 10, Field: "amount"},
		{Start: 8, End: 14, Field: "merchant"},
	}); err == nil {
		t.Fatal("an overlap was accepted")
	}

	if _, err := Compose(body, []Selection{
		{Start: 4, End: 10, Field: "amount"},
		{Start: 10, End: 13, Field: "merchant"},
	}); err == nil {
		t.Fatal("adjacent selections were accepted")
	}
}

func TestComposeCapsALongPrefixButStillMatches(t *testing.T) {
	body := strings.Repeat("header text ", 40) + "INR 569.00 was spent"
	start := strings.Index(body, "569.00")

	segments, err := Compose(body, []Selection{{Start: start, End: start + len("569.00"), Field: "amount"}})
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if len(segments[0].Value) > maxPrefixAnchor {
		t.Fatalf("prefix anchor is %d characters", len(segments[0].Value))
	}

	document, err := Template{Segments: segments}.Extract(body)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if document["amount"] != "569.00" {
		t.Fatalf("amount = %q", document["amount"])
	}
}
