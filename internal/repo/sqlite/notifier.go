package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/repo"
)

type NotifierRepo struct {
	dbs *db.DBs
}

func NewNotifierRepo(dbs *db.DBs) *NotifierRepo {
	return &NotifierRepo{dbs: dbs}
}

const notifierColumns = `id, name, kind, url, topic, token_enc, enabled,
	COALESCE(last_error, ''), created_at, updated_at`

func (r *NotifierRepo) List(ctx context.Context) ([]repo.Notifier, error) {
	rows, err := r.dbs.Read.QueryContext(ctx, `SELECT `+notifierColumns+` FROM notifiers ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("listing notifiers: %w", err)
	}
	defer rows.Close()

	notifiers := []repo.Notifier{}
	for rows.Next() {
		notifier, err := scanNotifier(rows)
		if err != nil {
			return nil, err
		}
		notifiers = append(notifiers, *notifier)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing notifiers: %w", err)
	}
	return notifiers, nil
}

func (r *NotifierRepo) Get(ctx context.Context, id string) (*repo.Notifier, error) {
	row := r.dbs.Read.QueryRowContext(ctx, `SELECT `+notifierColumns+` FROM notifiers WHERE id = ?`, id)
	notifier, err := scanNotifier(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return notifier, err
}

func (r *NotifierRepo) Create(ctx context.Context, notifier repo.Notifier) error {
	_, err := r.dbs.Write.ExecContext(ctx, `INSERT INTO notifiers
		(id, name, kind, url, topic, token_enc, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		notifier.ID, notifier.Name, notifier.Kind, notifier.URL, notifier.Topic,
		notifier.TokenEnc, notifier.Enabled, notifier.CreatedAt, notifier.UpdatedAt)
	if err != nil {
		return fmt.Errorf("creating notifier: %w", err)
	}
	return nil
}

func (r *NotifierRepo) Update(ctx context.Context, notifier repo.Notifier) error {
	res, err := r.dbs.Write.ExecContext(ctx, `UPDATE notifiers SET
		name = ?, kind = ?, url = ?, topic = ?, token_enc = ?, enabled = ?, updated_at = ?
		WHERE id = ?`,
		notifier.Name, notifier.Kind, notifier.URL, notifier.Topic, notifier.TokenEnc,
		notifier.Enabled, notifier.UpdatedAt, notifier.ID)
	if err != nil {
		return fmt.Errorf("updating notifier: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("updating notifier: no notifier %s", notifier.ID)
	}
	return nil
}

func (r *NotifierRepo) Delete(ctx context.Context, id string) error {
	if _, err := r.dbs.Write.ExecContext(ctx, `DELETE FROM notifiers WHERE id = ?`, id); err != nil {
		return fmt.Errorf("deleting notifier: %w", err)
	}
	return nil
}

func (r *NotifierRepo) UpdateLastError(ctx context.Context, id, errText string) error {
	var value any
	if errText != "" {
		value = errText
	}
	if _, err := r.dbs.Write.ExecContext(ctx,
		`UPDATE notifiers SET last_error = ? WHERE id = ?`, value, id); err != nil {
		return fmt.Errorf("recording notifier error: %w", err)
	}
	return nil
}

func scanNotifier(row rowScanner) (*repo.Notifier, error) {
	var notifier repo.Notifier
	if err := row.Scan(
		&notifier.ID, &notifier.Name, &notifier.Kind, &notifier.URL, &notifier.Topic,
		&notifier.TokenEnc, &notifier.Enabled, &notifier.LastError,
		&notifier.CreatedAt, &notifier.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &notifier, nil
}
