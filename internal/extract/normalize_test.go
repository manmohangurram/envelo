package extract

import "testing"

func TestNormalizeConvertsHTMLToText(t *testing.T) {
	raw := `<html><body><style>p{color:red}</style>
	<p>INR&nbsp;569.00 was spent</p><p>Available Limit: INR&nbsp;188658.88</p></body></html>`

	got := Normalize(raw)
	want := "INR 569.00 was spent\nAvailable Limit: INR 188658.88"
	if got != want {
		t.Fatalf("Normalize() = %q\nwant %q", got, want)
	}
}

func TestNormalizeCollapsesWhitespace(t *testing.T) {
	raw := "Line one   \r\n\tLine   two\t\r\n\r\n\r\n\r\nLine three"
	got := Normalize(raw)
	want := "Line one\nLine two\n\nLine three"
	if got != want {
		t.Fatalf("Normalize() = %q\nwant %q", got, want)
	}
}

func TestNormalizeDecodesEntities(t *testing.T) {
	raw := "AT&amp;T &#8377;569 &#x20B9;1 &quot;quoted&quot;"
	got := Normalize(raw)
	want := `AT&T ₹569 ₹1 "quoted"`
	if got != want {
		t.Fatalf("Normalize() = %q\nwant %q", got, want)
	}
}

func TestNormalizeKeepsPlainTextIntact(t *testing.T) {
	raw := "INR 569.00 was spent at FRESHTOHOME FOODS PRIV on 29 NOV 2026."
	if got := Normalize(raw); got != raw {
		t.Fatalf("Normalize() rewrote plain text: %q", got)
	}
}
