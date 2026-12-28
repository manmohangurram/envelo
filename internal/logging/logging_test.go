package logging

import (
	"log/slog"
	"testing"
)

func TestParseLevel(t *testing.T) {
	cases := []struct {
		raw  string
		want slog.Level
	}{
		{"", slog.LevelInfo},
		{"info", slog.LevelInfo},
		{"DEBUG", slog.LevelDebug},
		{" warn ", slog.LevelWarn},
		{"warning", slog.LevelWarn},
		{"error", slog.LevelError},
	}

	for _, testCase := range cases {
		got, err := ParseLevel(testCase.raw)
		if err != nil {
			t.Fatalf("ParseLevel(%q): %v", testCase.raw, err)
		}
		if got != testCase.want {
			t.Fatalf("ParseLevel(%q) = %v, want %v", testCase.raw, got, testCase.want)
		}
	}

	if _, err := ParseLevel("verbose"); err == nil {
		t.Fatal("an unknown level was accepted, so a typo would silently log everything")
	}
}

func TestParseFormat(t *testing.T) {
	if format, err := ParseFormat(""); err != nil || format != "text" {
		t.Fatalf("default format = %q, %v", format, err)
	}
	if format, err := ParseFormat("JSON"); err != nil || format != "json" {
		t.Fatalf("json format = %q, %v", format, err)
	}
	if _, err := ParseFormat("xml"); err == nil {
		t.Fatal("an unknown format was accepted")
	}
}
