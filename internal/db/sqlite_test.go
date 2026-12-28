package db

import (
	"path/filepath"
	"testing"
)

func open(t *testing.T) *DBs {
	t.Helper()
	dbs, err := Open(filepath.Join(t.TempDir(), "envelo.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { dbs.Close() })
	return dbs
}

func TestOpenAppliesBaseline(t *testing.T) {
	dbs := open(t)

	tables := []string{
		"users", "sessions", "mailboxes", "notifiers", "parsers", "parser_mailboxes",
		"parser_fields", "parser_conditions", "parser_templates", "messages", "matches", "settings",
	}
	for _, table := range tables {
		var n int
		if err := dbs.Read.QueryRow(
			`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, table,
		).Scan(&n); err != nil {
			t.Fatalf("checking table %s: %v", table, err)
		}
		if n != 1 {
			t.Errorf("table %s missing", table)
		}
	}
}

func TestReopenDoesNotReapplyMigrations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "envelo.db")

	first, err := Open(path)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	first.Close()

	second, err := Open(path)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	defer second.Close()

	var applied int
	if err := second.Read.QueryRow(`SELECT count(*) FROM _envelo_applied_migrations`).Scan(&applied); err != nil {
		t.Fatalf("reading tracker: %v", err)
	}
	if applied != 1 {
		t.Fatalf("applied migrations = %d, want 1", applied)
	}
}

func TestMessageUIDIsUniquePerMailboxFolderEpoch(t *testing.T) {
	dbs := open(t)
	now := "2026-11-29T11:14:00Z"

	mustExec(t, dbs, `INSERT INTO mailboxes
		(id, label, host, port, username, password_enc, created_at, updated_at)
		VALUES ('mb1', 'HDFC', 'imap.example.com', 993, 'me', 'enc:v1:x', ?, ?)`, now, now)

	insert := `INSERT INTO messages
		(id, mailbox_id, folder, uidvalidity, uid, subject, received_at, stored_at)
		VALUES (?, 'mb1', ?, 7, 42, 'Statement', ?, ?)`

	mustExec(t, dbs, insert, "m1", "INBOX", now, now)

	if _, err := dbs.Write.Exec(insert, "m2", "INBOX", now, now); err == nil {
		t.Fatal("duplicate (mailbox, folder, uidvalidity, uid) was accepted")
	}

	// The same UID in another folder is a different message.
	mustExec(t, dbs, insert, "m3", "Bills", now, now)

	// A different epoch is a different message too.
	mustExec(t, dbs, `INSERT INTO messages
		(id, mailbox_id, folder, uidvalidity, uid, subject, received_at, stored_at)
		VALUES ('m4', 'mb1', 'INBOX', 8, 42, 'Statement', ?, ?)`, now, now)
}

func TestFolderStateFollowsItsMailbox(t *testing.T) {
	dbs := open(t)
	now := "2026-11-29T11:14:00Z"

	mustExec(t, dbs, `INSERT INTO mailboxes
		(id, label, host, port, username, password_enc, created_at, updated_at)
		VALUES ('mb1', 'HDFC', 'imap.example.com', 993, 'me', 'enc:v1:x', ?, ?)`, now, now)
	mustExec(t, dbs, `INSERT INTO mailbox_folders (mailbox_id, folder, cursor_uid, cursor_uidvalidity)
		VALUES ('mb1', 'INBOX', 120, 7)`)

	if _, err := dbs.Write.Exec(`DELETE FROM mailboxes WHERE id = 'mb1'`); err != nil {
		t.Fatalf("deleting mailbox: %v", err)
	}

	var remaining int
	if err := dbs.Read.QueryRow(`SELECT count(*) FROM mailbox_folders`).Scan(&remaining); err != nil {
		t.Fatalf("counting folder state: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("folder state survived its mailbox: %d rows", remaining)
	}
}

func TestParserFieldKeysAreUniquePerParser(t *testing.T) {
	dbs := open(t)
	now := "2026-11-29T11:14:00Z"

	mustExec(t, dbs, `INSERT INTO parsers (id, name, created_at, updated_at) VALUES ('p1', 'IDFC', ?, ?)`, now, now)
	mustExec(t, dbs, `INSERT INTO parser_fields (id, parser_id, key, type, position) VALUES ('f1', 'p1', 'amount', 'string', 0)`)

	if _, err := dbs.Write.Exec(
		`INSERT INTO parser_fields (id, parser_id, key, type, position) VALUES ('f2', 'p1', 'amount', 'string', 1)`,
	); err == nil {
		t.Fatal("duplicate field key was accepted")
	}
}

func TestDeletingParserCascades(t *testing.T) {
	dbs := open(t)
	now := "2026-11-29T11:14:00Z"

	mustExec(t, dbs, `INSERT INTO parsers (id, name, created_at, updated_at) VALUES ('p1', 'IDFC', ?, ?)`, now, now)
	mustExec(t, dbs, `INSERT INTO parser_fields (id, parser_id, key, type, position) VALUES ('f1', 'p1', 'amount', 'string', 0)`)

	if _, err := dbs.Write.Exec(`DELETE FROM parsers WHERE id = 'p1'`); err != nil {
		t.Fatalf("deleting parser: %v", err)
	}

	var fields int
	if err := dbs.Read.QueryRow(`SELECT count(*) FROM parser_fields WHERE parser_id = 'p1'`).Scan(&fields); err != nil {
		t.Fatalf("counting fields: %v", err)
	}
	if fields != 0 {
		t.Fatalf("fields left behind: %d", fields)
	}
}

func mustExec(t *testing.T, dbs *DBs, query string, args ...any) {
	t.Helper()
	if _, err := dbs.Write.Exec(query, args...); err != nil {
		t.Fatalf("exec: %v\n%s", err, query)
	}
}
