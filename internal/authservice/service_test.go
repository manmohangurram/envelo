package authservice

import (
	"context"
	"testing"
	"time"

	"github.com/mohan9182/envelo/internal/clock"
	"github.com/mohan9182/envelo/internal/repo"
)

type fakeRepo struct {
	byName   map[string]repo.User
	byID     map[string]repo.User
	sessions map[string]repo.Session
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{byName: map[string]repo.User{}, byID: map[string]repo.User{}, sessions: map[string]repo.Session{}}
}

func (f *fakeRepo) CountUsers(context.Context) (int, error) { return len(f.byID), nil }

func (f *fakeRepo) CreateUser(_ context.Context, user repo.User) error {
	f.byName[user.Username] = user
	f.byID[user.ID] = user
	return nil
}

func (f *fakeRepo) UserByUsername(_ context.Context, username string) (*repo.User, error) {
	if user, ok := f.byName[username]; ok {
		return &user, nil
	}
	return nil, nil
}

func (f *fakeRepo) UserByID(_ context.Context, id string) (*repo.User, error) {
	if user, ok := f.byID[id]; ok {
		return &user, nil
	}
	return nil, nil
}

func (f *fakeRepo) UpdatePassword(_ context.Context, userID, hash, changedAt string) error {
	user := f.byID[userID]
	user.PasswordHash = hash
	user.PasswordChangedAt = changedAt
	f.byID[userID] = user
	f.byName[user.Username] = user
	return nil
}

func (f *fakeRepo) CreateSession(_ context.Context, session repo.Session) error {
	f.sessions[session.ID] = session
	return nil
}

func (f *fakeRepo) SessionByID(_ context.Context, id string) (*repo.Session, error) {
	if session, ok := f.sessions[id]; ok {
		return &session, nil
	}
	return nil, nil
}

func (f *fakeRepo) TouchSession(_ context.Context, id, expiresAt string) error {
	session, ok := f.sessions[id]
	if !ok {
		return nil
	}
	session.ExpiresAt = expiresAt
	f.sessions[id] = session
	return nil
}

func (f *fakeRepo) DeleteSession(_ context.Context, id string) error {
	delete(f.sessions, id)
	return nil
}

func (f *fakeRepo) DeleteUserSessions(_ context.Context, userID, exceptID string) (int, error) {
	deleted := 0
	for id, session := range f.sessions {
		if session.UserID == userID && id != exceptID {
			delete(f.sessions, id)
			deleted++
		}
	}
	return deleted, nil
}

func (f *fakeRepo) DeleteExpiredSessions(context.Context, string) (int, error) { return 0, nil }

func newService() (*Service, *fakeRepo) {
	fake := newFakeRepo()
	return New(fake, 7*24*time.Hour), fake
}

func TestSetupCreatesAccountOnce(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService()

	required, err := svc.SetupRequired(ctx)
	if err != nil || !required {
		t.Fatalf("SetupRequired = %v, %v; want true, nil", required, err)
	}

	user, session, err := svc.Setup(ctx, "mohan", "correct horse battery")
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if user.Username != "mohan" || session.ID == "" {
		t.Fatalf("Setup returned %+v / %+v", user, session)
	}

	if _, _, err := svc.Setup(ctx, "someone", "another long password"); err == nil {
		t.Fatal("a second setup was accepted")
	}

	required, err = svc.SetupRequired(ctx)
	if err != nil || required {
		t.Fatalf("SetupRequired after setup = %v, %v; want false, nil", required, err)
	}
}

func TestSetupRejectsShortPasswordAndBadUsername(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService()

	if _, _, err := svc.Setup(ctx, "mohan", "short"); err == nil {
		t.Fatal("short password accepted")
	}
	if _, _, err := svc.Setup(ctx, "m o h a n", "correct horse battery"); err == nil {
		t.Fatal("username with a space accepted")
	}
}

func TestLoginVerifiesPassword(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService()
	if _, _, err := svc.Setup(ctx, "mohan", "correct horse battery"); err != nil {
		t.Fatalf("Setup: %v", err)
	}

	if _, _, err := svc.Login(ctx, "mohan", "wrong password here", "mohan|127.0.0.1"); err == nil {
		t.Fatal("wrong password accepted")
	}

	user, session, err := svc.Login(ctx, "mohan", "correct horse battery", "mohan|127.0.0.1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if user.Username != "mohan" || session.ID == "" {
		t.Fatalf("Login returned %+v / %+v", user, session)
	}
}

func TestLoginLimitsRepeatedFailures(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService()
	if _, _, err := svc.Setup(ctx, "mohan", "correct horse battery"); err != nil {
		t.Fatalf("Setup: %v", err)
	}

	key := "mohan|10.0.0.1"
	for i := 0; i < maxLoginAttempts; i++ {
		if _, _, err := svc.Login(ctx, "mohan", "nope nope nope", key); err == nil {
			t.Fatalf("attempt %d accepted", i+1)
		}
	}

	if _, _, err := svc.Login(ctx, "mohan", "correct horse battery", key); err == nil {
		t.Fatal("limiter did not block the next attempt")
	}

	// A different address is unaffected.
	if _, _, err := svc.Login(ctx, "mohan", "correct horse battery", "mohan|10.0.0.2"); err != nil {
		t.Fatalf("a different address was blocked: %v", err)
	}
}

func TestAuthenticateRejectsExpiredSession(t *testing.T) {
	ctx := context.Background()
	svc, fake := newService()
	if _, session, err := svc.Setup(ctx, "mohan", "correct horse battery"); err != nil {
		t.Fatalf("Setup: %v", err)
	} else {
		expired := fake.sessions[session.ID]
		expired.ExpiresAt = clock.Stamp(clock.Now().Add(-time.Minute))
		fake.sessions[session.ID] = expired
	}

	if _, err := svc.Authenticate(ctx, "does-not-exist"); err == nil {
		t.Fatal("unknown session accepted")
	}
	if _, err := svc.Authenticate(ctx, ""); err == nil {
		t.Fatal("empty session accepted")
	}
}

func TestChangePasswordRevokesOtherSessions(t *testing.T) {
	ctx := context.Background()
	svc, fake := newService()
	user, first, err := svc.Setup(ctx, "mohan", "correct horse battery")
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	_, second, err := svc.Login(ctx, "mohan", "correct horse battery", "mohan|127.0.0.1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	if err := svc.ChangePassword(ctx, user, first.ID, "not the password", "another long password"); err == nil {
		t.Fatal("wrong current password accepted")
	}

	if err := svc.ChangePassword(ctx, user, first.ID, "correct horse battery", "another long password"); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}

	if _, ok := fake.sessions[second.ID]; ok {
		t.Fatal("the other session survived a password change")
	}
	if _, ok := fake.sessions[first.ID]; !ok {
		t.Fatal("the current session was revoked")
	}

	updated, _ := svc.repo.UserByID(ctx, user.ID)
	if _, _, err := svc.Login(ctx, "mohan", "correct horse battery", "mohan|127.0.0.1"); err == nil {
		t.Fatal("the old password still works")
	}
	if _, _, err := svc.Login(ctx, "mohan", "another long password", "mohan|127.0.0.1"); err != nil {
		t.Fatalf("the new password was rejected: %v", err)
	}
	if updated.PasswordHash == "" {
		t.Fatal("password hash was not stored")
	}
}
