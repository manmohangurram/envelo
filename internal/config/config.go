// Package config reads the ENVELO_* variables once at boot, applies defaults,
// and refuses to start without the key that encrypts stored secrets.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/mohan9182/envelo/internal/logging"
)

type Config struct {
	Addr          string
	DataDir       string
	SQLitePath    string
	StaticDir     string
	AllowOrigin   string
	SecretKey     []byte
	SessionTTL    time.Duration
	RetentionDays int
	LogLevel      slog.Level
	LogFormat     string // "text" | "json"
}

// Load reads ENVELO_* variables, applies defaults, and refuses to start without
// the key that encrypts mailbox passwords and notifier tokens.
func Load() (*Config, error) {
	dataDir := env("ENVELO_DATA_DIR", "data")
	cfg := &Config{
		Addr:          env("ENVELO_ADDR", ":8080"),
		DataDir:       dataDir,
		SQLitePath:    env("ENVELO_SQLITE_PATH", filepath.Join(dataDir, "envelo.db")),
		StaticDir:     env("ENVELO_STATIC_DIR", filepath.Join("frontend", "dist")),
		AllowOrigin:   env("ENVELO_ALLOW_ORIGIN", "http://localhost:5173"),
		SessionTTL:    7 * 24 * time.Hour,
		RetentionDays: 30,
	}

	key := os.Getenv("ENVELO_SECRET_KEY")
	if key == "" {
		return nil, fmt.Errorf("ENVELO_SECRET_KEY is required: it encrypts mailbox passwords and notifier tokens. Generate one with: openssl rand -base64 32")
	}
	if len(key) < 32 {
		return nil, fmt.Errorf("ENVELO_SECRET_KEY must be at least 32 characters; generate one with: openssl rand -base64 32")
	}
	cfg.SecretKey = []byte(key)

	if raw := os.Getenv("ENVELO_RETENTION_DAYS"); raw != "" {
		days, err := strconv.Atoi(raw)
		if err != nil || days < 1 || days > 3650 {
			return nil, fmt.Errorf("ENVELO_RETENTION_DAYS must be a whole number between 1 and 3650")
		}
		cfg.RetentionDays = days
	}

	level, err := logging.ParseLevel(os.Getenv("ENVELO_LOG_LEVEL"))
	if err != nil {
		return nil, err
	}
	cfg.LogLevel = level

	format, err := logging.ParseFormat(os.Getenv("ENVELO_LOG_FORMAT"))
	if err != nil {
		return nil, err
	}
	cfg.LogFormat = format

	return cfg, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
