package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/repo"
)

type FolderStateRepo struct {
	dbs *db.DBs
}

func NewFolderStateRepo(dbs *db.DBs) *FolderStateRepo {
	return &FolderStateRepo{dbs: dbs}
}

func (r *FolderStateRepo) List(ctx context.Context, mailboxID string) ([]repo.FolderState, error) {
	rows, err := r.dbs.Read.QueryContext(ctx, `SELECT
		mailbox_id, folder, cursor_uid, cursor_uidvalidity,
		COALESCE(last_polled_at, ''), COALESCE(last_error, '')
		FROM mailbox_folders WHERE mailbox_id = ? ORDER BY folder`, mailboxID)
	if err != nil {
		return nil, fmt.Errorf("listing folder state: %w", err)
	}
	defer rows.Close()

	states := []repo.FolderState{}
	for rows.Next() {
		var state repo.FolderState
		if err := rows.Scan(&state.MailboxID, &state.Folder, &state.CursorUID,
			&state.CursorUIDValidity, &state.LastPolledAt, &state.LastError); err != nil {
			return nil, fmt.Errorf("reading folder state: %w", err)
		}
		states = append(states, state)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing folder state: %w", err)
	}
	return states, nil
}

func (r *FolderStateRepo) Get(ctx context.Context, mailboxID, folder string) (*repo.FolderState, error) {
	var state repo.FolderState
	err := r.dbs.Read.QueryRowContext(ctx, `SELECT
		mailbox_id, folder, cursor_uid, cursor_uidvalidity,
		COALESCE(last_polled_at, ''), COALESCE(last_error, '')
		FROM mailbox_folders WHERE mailbox_id = ? AND folder = ?`, mailboxID, folder).
		Scan(&state.MailboxID, &state.Folder, &state.CursorUID, &state.CursorUIDValidity,
			&state.LastPolledAt, &state.LastError)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading folder state: %w", err)
	}
	return &state, nil
}

func (r *FolderStateRepo) Upsert(ctx context.Context, state repo.FolderState) error {
	_, err := r.dbs.Write.ExecContext(ctx, `INSERT INTO mailbox_folders
		(mailbox_id, folder, cursor_uid, cursor_uidvalidity, last_polled_at, last_error)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (mailbox_id, folder) DO UPDATE SET
			cursor_uid = excluded.cursor_uid,
			cursor_uidvalidity = excluded.cursor_uidvalidity,
			last_polled_at = excluded.last_polled_at,
			last_error = excluded.last_error`,
		state.MailboxID, state.Folder, state.CursorUID, state.CursorUIDValidity,
		nullIfEmpty(state.LastPolledAt), nullIfEmpty(state.LastError))
	if err != nil {
		return fmt.Errorf("saving folder state: %w", err)
	}
	return nil
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
