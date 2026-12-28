// Package authservice owns the single operator account: first-run setup, login,
// revocable sessions, and password changes.
package authservice

import (
	"context"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mohan9182/envelo/internal/clock"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/repo"
)

const (
	MinPasswordLength = 12
	loginWindow       = time.Minute
	maxLoginAttempts  = 5
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,64}$`)

type Service struct {
	repo     repo.AuthRepo
	ttl      time.Duration
	mu       sync.Mutex
	failures map[string][]time.Time
}

func New(authRepo repo.AuthRepo, ttl time.Duration) *Service {
	return &Service{repo: authRepo, ttl: ttl, failures: make(map[string][]time.Time)}
}

// TTL is what the HTTP layer uses for the cookie's Max-Age.
func (s *Service) TTL() time.Duration { return s.ttl }

func (s *Service) SetupRequired(ctx context.Context) (bool, error) {
	n, err := s.repo.CountUsers(ctx)
	if err != nil {
		return false, apperrors.Internal(err)
	}
	return n == 0, nil
}

// Setup refuses once an account exists, so the endpoint cannot be replayed to take over.
func (s *Service) Setup(ctx context.Context, username, password string) (*repo.User, *repo.Session, error) {
	username = strings.TrimSpace(username)
	if !usernamePattern.MatchString(username) {
		return nil, nil, apperrors.BadRequest("invalid_username", "Use 3–64 letters, digits, dots, dashes or underscores.")
	}
	if err := validatePassword(password); err != nil {
		return nil, nil, err
	}

	required, err := s.SetupRequired(ctx)
	if err != nil {
		return nil, nil, err
	}
	if !required {
		return nil, nil, apperrors.Conflict("setup_complete", "An account already exists on this instance.")
	}

	hash, err := hashPassword(password)
	if err != nil {
		return nil, nil, apperrors.Internal(err)
	}
	now := clock.NowStamp()
	user := repo.User{
		ID:                newID(),
		Username:          username,
		PasswordHash:      hash,
		CreatedAt:         now,
		PasswordChangedAt: now,
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, nil, apperrors.Internal(err)
	}
	slog.Info("operator account created", "user", user.Username)

	session, err := s.newSession(ctx, user.ID)
	if err != nil {
		return nil, nil, err
	}
	return &user, session, nil
}

// Login answers the same whether the username or the password was wrong, so the
// endpoint cannot enumerate accounts.
func (s *Service) Login(ctx context.Context, username, password, attemptKey string) (*repo.User, *repo.Session, error) {
	if !s.allow(attemptKey) {
		slog.Warn("login refused: too many attempts", "user", strings.TrimSpace(username))
		return nil, nil, apperrors.TooManyRequests("too_many_attempts", "Too many attempts. Try again in a minute.")
	}

	user, err := s.repo.UserByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		return nil, nil, apperrors.Internal(err)
	}
	if user == nil || !verifyPassword(user.PasswordHash, password) {
		s.recordFailure(attemptKey)
		slog.Warn("login failed", "user", strings.TrimSpace(username))
		return nil, nil, apperrors.Unauthorized("invalid_credentials", "Incorrect username or password.")
	}

	s.clearFailures(attemptKey)
	session, err := s.newSession(ctx, user.ID)
	if err != nil {
		return nil, nil, err
	}
	slog.Info("login", "user", user.Username)
	return user, session, nil
}

func (s *Service) Logout(ctx context.Context, sessionID string) error {
	if err := s.repo.DeleteSession(ctx, sessionID); err != nil {
		return apperrors.Internal(err)
	}
	return nil
}

func (s *Service) Authenticate(ctx context.Context, sessionID string) (*repo.User, error) {
	if sessionID == "" {
		return nil, apperrors.Unauthorized("no_session", "Sign in to continue.")
	}
	session, err := s.repo.SessionByID(ctx, sessionID)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	if session == nil {
		return nil, apperrors.Unauthorized("no_session", "Sign in to continue.")
	}
	expires, err := clock.Parse(session.ExpiresAt)
	if err != nil || clock.Now().After(expires) {
		_ = s.repo.DeleteSession(ctx, sessionID)
		return nil, apperrors.Unauthorized("session_expired", "Your session ended. Sign in again.")
	}

	// Sliding expiry: once a live session is past half its life, being used
	// extends it, so an operator is never signed out mid-use.
	if expires.Sub(clock.Now()) < s.ttl/2 {
		if err := s.repo.TouchSession(ctx, sessionID, clock.Stamp(clock.Now().Add(s.ttl))); err != nil {
			slog.Warn("extending session", "err", err)
		}
	}
	user, err := s.repo.UserByID(ctx, session.UserID)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	if user == nil {
		return nil, apperrors.Unauthorized("no_session", "Sign in to continue.")
	}
	return user, nil
}

func (s *Service) ChangePassword(ctx context.Context, user *repo.User, sessionID, current, next string) error {
	if err := validatePassword(next); err != nil {
		return err
	}
	if !verifyPassword(user.PasswordHash, current) {
		return apperrors.BadRequest("wrong_password", "That password is not correct.")
	}
	hash, err := hashPassword(next)
	if err != nil {
		return apperrors.Internal(err)
	}
	if err := s.repo.UpdatePassword(ctx, user.ID, hash, clock.NowStamp()); err != nil {
		return apperrors.Internal(err)
	}
	if _, err := s.repo.DeleteUserSessions(ctx, user.ID, sessionID); err != nil {
		return apperrors.Internal(err)
	}
	slog.Info("password changed", "user", user.Username)
	return nil
}

func (s *Service) newSession(ctx context.Context, userID string) (*repo.Session, error) {
	now := clock.Now()
	session := repo.Session{
		ID:        newID(),
		UserID:    userID,
		ExpiresAt: clock.Stamp(now.Add(s.ttl)),
		CreatedAt: clock.Stamp(now),
	}
	if err := s.repo.CreateSession(ctx, session); err != nil {
		return nil, apperrors.Internal(err)
	}
	return &session, nil
}

// The limiter is in memory: losing counts on restart is fine, the password is the
// real defence.
func (s *Service) allow(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	cutoff := clock.Now().Add(-loginWindow)
	recent := s.prune(key, cutoff)
	return len(recent) < maxLoginAttempts
}

func (s *Service) recordFailure(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failures[key] = append(s.prune(key, clock.Now().Add(-loginWindow)), clock.Now())
}

func (s *Service) clearFailures(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.failures, key)
}

func (s *Service) prune(key string, cutoff time.Time) []time.Time {
	var kept []time.Time
	for _, at := range s.failures[key] {
		if at.After(cutoff) {
			kept = append(kept, at)
		}
	}
	if len(kept) == 0 {
		delete(s.failures, key)
	} else {
		s.failures[key] = kept
	}
	return kept
}

func validatePassword(password string) error {
	if len(password) < MinPasswordLength {
		return apperrors.BadRequest("weak_password", "Use at least 12 characters.")
	}
	return nil
}

func newID() string {
	return uuid.Must(uuid.NewV7()).String()
}

func (s *Service) PruneExpired(ctx context.Context) error {
	deleted, err := s.repo.DeleteExpiredSessions(ctx, clock.NowStamp())
	if err != nil {
		return apperrors.Internal(err)
	}
	if deleted > 0 {
		slog.Info("pruned expired sessions", "deleted", deleted)
	}
	return nil
}

// Run prunes at boot and then daily until the context ends.
func (s *Service) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 24 * time.Hour
	}

	if err := s.PruneExpired(ctx); err != nil {
		slog.Error("pruning sessions", "err", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.PruneExpired(ctx); err != nil {
				slog.Error("pruning sessions", "err", err)
			}
		}
	}
}
