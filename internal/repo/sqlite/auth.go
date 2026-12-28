// Package sqlite is the only package that writes SQL. Each repo is a thin
// adapter over the write and read pools, with placeholders always and limits
// clamped on every list.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/repo"
)

type AuthRepo struct {
	dbs *db.DBs
}

func NewAuthRepo(dbs *db.DBs) *AuthRepo {
	return &AuthRepo{dbs: dbs}
}

func (r *AuthRepo) CountUsers(ctx context.Context) (int, error) {
	var n int
	if err := r.dbs.Read.QueryRowContext(ctx, `SELECT count(*) FROM users`).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting users: %w", err)
	}
	return n, nil
}

func (r *AuthRepo) CreateUser(ctx context.Context, user repo.User) error {
	_, err := r.dbs.Write.ExecContext(ctx, `INSERT INTO users
		(id, username, password_hash, created_at, password_changed_at)
		VALUES (?, ?, ?, ?, ?)`,
		user.ID, user.Username, user.PasswordHash, user.CreatedAt, user.PasswordChangedAt)
	if err != nil {
		return fmt.Errorf("creating user: %w", err)
	}
	return nil
}

func (r *AuthRepo) UserByUsername(ctx context.Context, username string) (*repo.User, error) {
	return r.scanUser(r.dbs.Read.QueryRowContext(ctx, `SELECT
		id, username, password_hash, created_at, password_changed_at
		FROM users WHERE username = ?`, username))
}

func (r *AuthRepo) UserByID(ctx context.Context, id string) (*repo.User, error) {
	return r.scanUser(r.dbs.Read.QueryRowContext(ctx, `SELECT
		id, username, password_hash, created_at, password_changed_at
		FROM users WHERE id = ?`, id))
}

func (r *AuthRepo) scanUser(row *sql.Row) (*repo.User, error) {
	var u repo.User
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt, &u.PasswordChangedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading user: %w", err)
	}
	return &u, nil
}

func (r *AuthRepo) UpdatePassword(ctx context.Context, userID, hash, changedAt string) error {
	res, err := r.dbs.Write.ExecContext(ctx,
		`UPDATE users SET password_hash = ?, password_changed_at = ? WHERE id = ?`, hash, changedAt, userID)
	if err != nil {
		return fmt.Errorf("updating password: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("updating password: no user %s", userID)
	}
	return nil
}

func (r *AuthRepo) CreateSession(ctx context.Context, session repo.Session) error {
	_, err := r.dbs.Write.ExecContext(ctx, `INSERT INTO sessions
		(id, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)`,
		session.ID, session.UserID, session.ExpiresAt, session.CreatedAt)
	if err != nil {
		return fmt.Errorf("creating session: %w", err)
	}
	return nil
}

func (r *AuthRepo) SessionByID(ctx context.Context, id string) (*repo.Session, error) {
	var s repo.Session
	err := r.dbs.Read.QueryRowContext(ctx, `SELECT
		id, user_id, expires_at, created_at FROM sessions WHERE id = ?`, id).
		Scan(&s.ID, &s.UserID, &s.ExpiresAt, &s.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading session: %w", err)
	}
	return &s, nil
}

func (r *AuthRepo) TouchSession(ctx context.Context, id, expiresAt string) error {
	if _, err := r.dbs.Write.ExecContext(ctx,
		`UPDATE sessions SET expires_at = ? WHERE id = ?`, expiresAt, id); err != nil {
		return fmt.Errorf("extending session: %w", err)
	}
	return nil
}

func (r *AuthRepo) DeleteSession(ctx context.Context, id string) error {
	if _, err := r.dbs.Write.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, id); err != nil {
		return fmt.Errorf("deleting session: %w", err)
	}
	return nil
}

func (r *AuthRepo) DeleteUserSessions(ctx context.Context, userID, exceptID string) (int, error) {
	res, err := r.dbs.Write.ExecContext(ctx,
		`DELETE FROM sessions WHERE user_id = ? AND id <> ?`, userID, exceptID)
	if err != nil {
		return 0, fmt.Errorf("deleting sessions: %w", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

func (r *AuthRepo) DeleteExpiredSessions(ctx context.Context, before string) (int, error) {
	res, err := r.dbs.Write.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at < ?`, before)
	if err != nil {
		return 0, fmt.Errorf("deleting expired sessions: %w", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
