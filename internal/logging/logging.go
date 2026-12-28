// Package logging builds the process logger once, so every package emits the
// same shape and one environment variable changes the whole process.
package logging

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// New returns the process logger: text for a terminal, JSON for a shipper, both with
// the same fields and level.
func New(format string, level slog.Level) *slog.Logger {
	options := &slog.HandlerOptions{Level: level}
	if strings.EqualFold(format, "json") {
		return slog.New(slog.NewJSONHandler(os.Stdout, options))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, options))
}

// ParseLevel reads ENVELO_LOG_LEVEL. An empty value means info.
func ParseLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("ENVELO_LOG_LEVEL must be debug, info, warn or error")
	}
}

// ParseFormat reads ENVELO_LOG_FORMAT.
func ParseFormat(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "text":
		return "text", nil
	case "json":
		return "json", nil
	default:
		return "text", fmt.Errorf("ENVELO_LOG_FORMAT must be text or json")
	}
}
