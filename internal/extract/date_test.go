package extract

import (
	"strings"
	"testing"
)

func TestNormalizeDateRecognisesEverySupportedShape(t *testing.T) {
	cases := []struct {
		value string
		want  string
	}{
		{"29 Nov 2026", "2026-11-29T00:00:00Z"},
		{"2 Nov 2026", "2026-11-02T00:00:00Z"},
		{"Nov 29, 2026", "2026-11-29T00:00:00Z"},
		{"29/11/2026", "2026-11-29T00:00:00Z"},
		{"11/29/2026", "2026-11-29T00:00:00Z"},
		{"29-11-2026", "2026-11-29T00:00:00Z"},
		{"29.11.2026", "2026-11-29T00:00:00Z"},
		{"2026-11-29", "2026-11-29T00:00:00Z"},
		{"2026/11/29", "2026-11-29T00:00:00Z"},
		// A zone is honoured: +05:30 becomes 05:00Z the same day.
		{"2026-11-29T10:30:00+05:30", "2026-11-29T05:00:00Z"},
		{"2026-11-29T10:30:00Z", "2026-11-29T10:30:00Z"},
	}

	for _, testCase := range cases {
		got, err := NormalizeDate(testCase.value)
		if err != nil {
			t.Fatalf("NormalizeDate(%q): %v", testCase.value, err)
		}
		if got != testCase.want {
			t.Fatalf("NormalizeDate(%q) = %q, want %q", testCase.value, got, testCase.want)
		}
	}
}

func TestNormalizeDateRejectsWhatIsNotADate(t *testing.T) {
	for _, value := range []string{"", "   ", "AMAZON", "99/99/2026"} {
		if _, err := NormalizeDate(value); err == nil {
			t.Fatalf("NormalizeDate(%q) accepted a non-date", value)
		}
	}
}

func TestEvaluateCoercesADateFieldAndFailsAnUnparseableOne(t *testing.T) {
	fields := []Field{{Key: "amount"}, {Key: "posted_on", Type: "date"}}
	template := Template{ID: "t1", Name: "v1", Segments: []Segment{
		{Kind: KindText, Value: "INR "},
		{Kind: KindSlot, Field: "amount"},
		{Kind: KindText, Value: " on "},
		{Kind: KindSlot, Field: "posted_on"},
		{Kind: KindText, Value: "."},
	}}

	body := "Spent INR 569.00 on 29 Nov 2026."
	result, err := Evaluate([]Template{template}, fields, body)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if result.Document["posted_on"] != "2026-11-29T00:00:00Z" {
		t.Fatalf("date was not normalised: %q", result.Document["posted_on"])
	}

	// A body whose date does not parse fails the template and names the field.
	badBody := "Spent INR 569.00 on tomorrow."
	result, err = Evaluate([]Template{template}, fields, badBody)
	if err == nil || result.Template != nil {
		t.Fatalf("an unparseable date produced a document: %+v", result.Document)
	}
	if len(result.Failures) != 1 || result.Failures[0].Field != "posted_on" {
		t.Fatalf("failures = %+v", result.Failures)
	}
	if !strings.Contains(result.Failures[0].Reason, "tomorrow") {
		t.Fatalf("the failure does not name the value: %+v", result.Failures[0])
	}
}
