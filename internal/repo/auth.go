// Package repo declares what the storage layer must do: the records, the
// interfaces the services depend on, and nothing about SQL. Every method takes a
// context and reports "not found" as a nil record with a nil error.
package repo

import "context"

// User is the single operator account; a nil User with a nil error means "not found"
// everywhere in this package.
type User struct {
	ID                string
	Username          string
	PasswordHash      string
	CreatedAt         string
	PasswordChangedAt string
}

type Session struct {
	ID        string
	UserID    string
	ExpiresAt string
	CreatedAt string
}

type AuthRepo interface {
	CountUsers(ctx context.Context) (int, error)
	CreateUser(ctx context.Context, user User) error
	UserByUsername(ctx context.Context, username string) (*User, error)
	UserByID(ctx context.Context, id string) (*User, error)
	UpdatePassword(ctx context.Context, userID, hash, changedAt string) error

	CreateSession(ctx context.Context, session Session) error
	SessionByID(ctx context.Context, id string) (*Session, error)
	// TouchSession extends a session still in use, which makes the expiry sliding
	// rather than absolute.
	TouchSession(ctx context.Context, id, expiresAt string) error
	DeleteSession(ctx context.Context, id string) error
	// DeleteUserSessions removes every session for a user except exceptID, which is how
	// a password change signs out other browsers.
	DeleteUserSessions(ctx context.Context, userID, exceptID string) (int, error)
	DeleteExpiredSessions(ctx context.Context, before string) (int, error)
}
