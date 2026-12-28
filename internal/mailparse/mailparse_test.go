package mailparse

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("reading %s: %v", name, err)
	}
	return raw
}

func TestTextFromAPlainMessage(t *testing.T) {
	text, err := Text(read(t, "plain.eml"))
	if err != nil {
		t.Fatalf("Text: %v", err)
	}
	if !strings.Contains(text, "INR 569.00 was spent") {
		t.Fatalf("text = %q", text)
	}
	if strings.Contains(text, "From:") {
		t.Fatalf("headers leaked into the body: %q", text)
	}
}

func TestTextFromAnHTMLOnlyMessage(t *testing.T) {
	text, err := Text(read(t, "html.eml"))
	if err != nil {
		t.Fatalf("Text: %v", err)
	}
	if text != "INR 569.00 was spent\nAvailable Limit: INR 188658.88" {
		t.Fatalf("text = %q", text)
	}
}

func TestTextPrefersThePlainAlternative(t *testing.T) {
	text, err := Text(read(t, "alternative.eml"))
	if err != nil {
		t.Fatalf("Text: %v", err)
	}
	if text != "PLAIN PART" {
		t.Fatalf("text = %q", text)
	}
}

func messageWithBody(contentType string, body string) []byte {
	var builder strings.Builder
	builder.WriteString("From: alerts@idfcfirstbank.com\r\n")
	builder.WriteString("To: me@example.com\r\n")
	builder.WriteString("Subject: Big statement\r\n")
	builder.WriteString("MIME-Version: 1.0\r\n")
	builder.WriteString("Content-Type: " + contentType + "\r\n")
	builder.WriteString("\r\n")
	builder.WriteString(body)
	return []byte(builder.String())
}

func TestAnOversizedBodyIsAnErrorNotATruncation(t *testing.T) {
	huge := strings.Repeat("a", (8<<20)+1)

	_, err := Text(messageWithBody("text/plain; charset=utf-8", huge))
	if err == nil {
		t.Fatal("a truncated body was reported as readable text")
	}
	if !strings.Contains(err.Error(), "8 MB") {
		t.Fatalf("error = %v", err)
	}
}

func TestASmallPlainPartWinsOverAnOversizedHTMLPart(t *testing.T) {
	huge := strings.Repeat("b", (8<<20)+1)
	message := strings.Join([]string{
		"From: alerts@idfcfirstbank.com",
		"To: me@example.com",
		"Subject: Big statement",
		"MIME-Version: 1.0",
		`Content-Type: multipart/alternative; boundary="edge"`,
		"",
		"--edge",
		"Content-Type: text/plain; charset=utf-8",
		"",
		"INR 100 was spent.",
		"--edge",
		"Content-Type: text/html; charset=utf-8",
		"",
		huge,
		"--edge--",
		"",
	}, "\r\n")

	text, err := Text([]byte(message))
	if err != nil {
		t.Fatalf("Text: %v", err)
	}
	if !strings.Contains(text, "INR 100") {
		t.Fatalf("text = %q", text)
	}
}
