// Package db opens the SQLite write and read pools and applies the embedded
// schema. glebarez/sqlite keeps CGO off, so the binary stays portable.
package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "github.com/glebarez/sqlite"
	migrate "github.com/mohan9182/envelo"
)

// DBs holds the single-writer pool and the read pool. SQLite allows one writer
// at a time; the read pool exists so lists do not queue behind a poll's writes.
type DBs struct {
	Write *sql.DB
	Read  *sql.DB
}

func (d *DBs) Close() error {
	var first error
	if d.Write != nil {
		if err := d.Write.Close(); err != nil {
			first = err
		}
	}
	if d.Read != nil {
		if err := d.Read.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// Open opens both pools and applies pending migrations; an empty path means
// data/envelo.db.
func Open(dbPath string) (*DBs, error) {
	if dbPath == "" {
		dbPath = filepath.Join("data", "envelo.db")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("creating data directory: %w", err)
	}

	const params = "?_pragma=busy_timeout(5000)"

	write, err := sql.Open("sqlite", dbPath+params)
	if err != nil {
		return nil, fmt.Errorf("opening write database: %w", err)
	}
	// One connection for the process: the pragmas below then hold for every write, and
	// foreign_keys stays on.
	write.SetMaxOpenConns(1)
	write.SetMaxIdleConns(1)
	write.SetConnMaxLifetime(0)
	if err := write.Ping(); err != nil {
		write.Close()
		return nil, fmt.Errorf("pinging write database: %w", err)
	}
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA foreign_keys=ON",
		"PRAGMA synchronous=NORMAL",
	} {
		if _, err := write.Exec(pragma); err != nil {
			write.Close()
			return nil, fmt.Errorf("applying %s: %w", pragma, err)
		}
	}

	read, err := sql.Open("sqlite", dbPath+params)
	if err != nil {
		write.Close()
		return nil, fmt.Errorf("opening read database: %w", err)
	}
	read.SetMaxOpenConns(5)
	read.SetMaxIdleConns(5)
	read.SetConnMaxLifetime(5 * time.Minute)
	if err := read.Ping(); err != nil {
		write.Close()
		read.Close()
		return nil, fmt.Errorf("pinging read database: %w", err)
	}

	if err := RunMigrations(write); err != nil {
		write.Close()
		read.Close()
		return nil, err
	}

	slog.Info("database ready", "path", dbPath, "journal", "wal", "write_pool", 1, "read_pool", 5)
	return &DBs{Write: write, Read: read}, nil
}

// RunMigrations applies every embedded *.up.sql not yet recorded. The schema is a
// single baseline; there is no legacy history to reconcile.
func RunMigrations(d *sql.DB) error {
	if _, err := d.Exec(`CREATE TABLE IF NOT EXISTS _envelo_applied_migrations (version TEXT PRIMARY KEY)`); err != nil {
		return fmt.Errorf("creating migration tracker: %w", err)
	}

	entries, err := migrate.MigrationsFS.ReadDir("internal/db/migrations")
	if err != nil {
		return fmt.Errorf("reading migrations: %w", err)
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".up.sql") {
			continue
		}
		files = append(files, "internal/db/migrations/"+e.Name())
	}
	sort.Strings(files)

	for _, name := range files {
		version := filepath.Base(name)
		var applied bool
		if err := d.QueryRow(`SELECT EXISTS(SELECT 1 FROM _envelo_applied_migrations WHERE version = ?)`, version).Scan(&applied); err != nil {
			return fmt.Errorf("checking migration %s: %w", version, err)
		}
		if applied {
			continue
		}
		content, err := migrate.MigrationsFS.ReadFile(name)
		if err != nil {
			return fmt.Errorf("reading migration %s: %w", version, err)
		}
		tx, err := d.Begin()
		if err != nil {
			return fmt.Errorf("beginning migration %s: %w", version, err)
		}
		for _, stmt := range splitSQL(string(content)) {
			if _, err := tx.Exec(stmt); err != nil {
				tx.Rollback()
				return fmt.Errorf("executing migration %s: %w", version, err)
			}
		}
		if _, err := tx.Exec(`INSERT INTO _envelo_applied_migrations (version) VALUES (?)`, version); err != nil {
			tx.Rollback()
			return fmt.Errorf("recording migration %s: %w", version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("committing migration %s: %w", version, err)
		}
		slog.Info("migration applied", "migration", version)
	}
	return nil
}

// splitSQL breaks a migration on semicolon-terminated lines; comment-only lines are
// dropped, and the baseline uses them as separators.
func splitSQL(content string) []string {
	var stmts []string
	var cur strings.Builder
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}
		cur.WriteString(line)
		cur.WriteString("\n")
		if strings.HasSuffix(trimmed, ";") {
			if s := strings.TrimSpace(cur.String()); s != "" {
				stmts = append(stmts, s)
			}
			cur.Reset()
		}
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		stmts = append(stmts, s)
	}
	return stmts
}
