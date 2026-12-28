package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/repo"
)

type IdempotencyRepo struct {
	dbs *db.DBs
}

func NewIdempotencyRepo(dbs *db.DBs) *IdempotencyRepo {
	return &IdempotencyRepo{dbs: dbs}
}

func (r *IdempotencyRepo) Claim(ctx context.Context, record repo.IdempotencyRecord) (bool, error) {
	res, err := r.dbs.Write.ExecContext(ctx, `INSERT INTO idempotency
		(key, method, path, request_hash, created_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (key) DO NOTHING`,
		record.Key, record.Method, record.Path, record.RequestHash, record.CreatedAt)
	if err != nil {
		return false, fmt.Errorf("claiming idempotency key: %w", err)
	}
	affected, _ := res.RowsAffected()
	return affected > 0, nil
}

func (r *IdempotencyRepo) Get(ctx context.Context, key string) (*repo.IdempotencyRecord, error) {
	row := r.dbs.Read.QueryRowContext(ctx, `SELECT key, method, path, request_hash,
		status, COALESCE(response, ''), created_at FROM idempotency WHERE key = ?`, key)

	var record repo.IdempotencyRecord
	if err := row.Scan(&record.Key, &record.Method, &record.Path, &record.RequestHash,
		&record.Status, &record.Response, &record.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading idempotency key: %w", err)
	}
	return &record, nil
}

func (r *IdempotencyRepo) Finish(ctx context.Context, key string, status int, response string) error {
	if _, err := r.dbs.Write.ExecContext(ctx,
		`UPDATE idempotency SET status = ?, response = ? WHERE key = ?`,
		status, response, key); err != nil {
		return fmt.Errorf("finishing idempotency key: %w", err)
	}
	return nil
}

func (r *IdempotencyRepo) Release(ctx context.Context, key string) error {
	if _, err := r.dbs.Write.ExecContext(ctx, `DELETE FROM idempotency WHERE key = ?`, key); err != nil {
		return fmt.Errorf("releasing idempotency key: %w", err)
	}
	return nil
}

func (r *IdempotencyRepo) DeleteBefore(ctx context.Context, before string) (int, error) {
	res, err := r.dbs.Write.ExecContext(ctx, `DELETE FROM idempotency WHERE created_at < ?`, before)
	if err != nil {
		return 0, fmt.Errorf("deleting old idempotency keys: %w", err)
	}
	affected, _ := res.RowsAffected()
	return int(affected), nil
}
