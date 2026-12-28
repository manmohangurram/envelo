package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/repo"
)

type MailboxRepo struct {
	dbs *db.DBs
}

func NewMailboxRepo(dbs *db.DBs) *MailboxRepo {
	return &MailboxRepo{dbs: dbs}
}

const mailboxColumns = `id, label, host, port, tls, username, password_enc, folders,
	poll_interval_sec, enabled, COALESCE(last_polled_at, ''),
	COALESCE(last_error, ''), created_at, updated_at`

func (r *MailboxRepo) List(ctx context.Context) ([]repo.Mailbox, error) {
	rows, err := r.dbs.Read.QueryContext(ctx, `SELECT `+mailboxColumns+` FROM mailboxes ORDER BY label`)
	if err != nil {
		return nil, fmt.Errorf("listing mailboxes: %w", err)
	}
	defer rows.Close()

	mailboxes := []repo.Mailbox{}
	for rows.Next() {
		mailbox, err := scanMailbox(rows)
		if err != nil {
			return nil, err
		}
		mailboxes = append(mailboxes, *mailbox)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing mailboxes: %w", err)
	}
	return mailboxes, nil
}

func (r *MailboxRepo) Get(ctx context.Context, id string) (*repo.Mailbox, error) {
	row := r.dbs.Read.QueryRowContext(ctx, `SELECT `+mailboxColumns+` FROM mailboxes WHERE id = ?`, id)
	mailbox, err := scanMailbox(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return mailbox, err
}

func (r *MailboxRepo) Create(ctx context.Context, mailbox repo.Mailbox) error {
	folders, err := json.Marshal(mailbox.Folders)
	if err != nil {
		return fmt.Errorf("encoding folders: %w", err)
	}
	_, err = r.dbs.Write.ExecContext(ctx, `INSERT INTO mailboxes
		(id, label, host, port, tls, username, password_enc, folders, poll_interval_sec,
		 enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		mailbox.ID, mailbox.Label, mailbox.Host, mailbox.Port, mailbox.TLS, mailbox.Username,
		mailbox.PasswordEnc, string(folders), mailbox.PollIntervalSec, mailbox.Enabled,
		mailbox.CreatedAt, mailbox.UpdatedAt)
	if err != nil {
		return fmt.Errorf("creating mailbox: %w", err)
	}
	return nil
}

func (r *MailboxRepo) Update(ctx context.Context, mailbox repo.Mailbox) error {
	folders, err := json.Marshal(mailbox.Folders)
	if err != nil {
		return fmt.Errorf("encoding folders: %w", err)
	}
	res, err := r.dbs.Write.ExecContext(ctx, `UPDATE mailboxes SET
		label = ?, host = ?, port = ?, tls = ?, username = ?, password_enc = ?, folders = ?,
		poll_interval_sec = ?, enabled = ?, updated_at = ?
		WHERE id = ?`,
		mailbox.Label, mailbox.Host, mailbox.Port, mailbox.TLS, mailbox.Username,
		mailbox.PasswordEnc, string(folders), mailbox.PollIntervalSec, mailbox.Enabled,
		mailbox.UpdatedAt, mailbox.ID)
	if err != nil {
		return fmt.Errorf("updating mailbox: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("updating mailbox: no mailbox %s", mailbox.ID)
	}
	return nil
}

func (r *MailboxRepo) Delete(ctx context.Context, id string) error {
	if _, err := r.dbs.Write.ExecContext(ctx, `DELETE FROM mailboxes WHERE id = ?`, id); err != nil {
		return fmt.Errorf("deleting mailbox: %w", err)
	}
	return nil
}

func (r *MailboxRepo) UpdatePollSummary(ctx context.Context, id, polledAt, errText string) error {
	if _, err := r.dbs.Write.ExecContext(ctx, `UPDATE mailboxes
		SET last_polled_at = ?, last_error = ? WHERE id = ?`,
		nullIfEmpty(polledAt), nullIfEmpty(errText), id); err != nil {
		return fmt.Errorf("updating poll summary: %w", err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMailbox(row rowScanner) (*repo.Mailbox, error) {
	var mailbox repo.Mailbox
	var folders string
	if err := row.Scan(
		&mailbox.ID, &mailbox.Label, &mailbox.Host, &mailbox.Port, &mailbox.TLS, &mailbox.Username,
		&mailbox.PasswordEnc, &folders, &mailbox.PollIntervalSec, &mailbox.Enabled,
		&mailbox.LastPolledAt, &mailbox.LastError,
		&mailbox.CreatedAt, &mailbox.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(folders), &mailbox.Folders); err != nil {
		return nil, fmt.Errorf("decoding folders for %s: %w", mailbox.ID, err)
	}
	if mailbox.Folders == nil {
		mailbox.Folders = []string{}
	}
	return &mailbox, nil
}
