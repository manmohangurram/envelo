package settingsservice

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/mohan9182/envelo/internal/clock"
	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/repo"
	sqliterepo "github.com/mohan9182/envelo/internal/repo/sqlite"
)

type retentionFixture struct {
	svc      *Service
	settings repo.SettingsRepo
	messages repo.MessageRepo
	matches  repo.MatchRepo
	now      time.Time
}

func newRetentionFixture(t *testing.T) *retentionFixture {
	t.Helper()

	dbs, err := db.Open(filepath.Join(t.TempDir(), "envelo.db"))
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	t.Cleanup(func() { dbs.Close() })

	ctx := context.Background()
	stamp := clock.NowStamp()

	if err := sqliterepo.NewMailboxRepo(dbs).Create(ctx, repo.Mailbox{
		ID: "mb1", Label: "IDFC", Host: "imap.test", Port: 993, TLS: "implicit",
		Username: "me", PasswordEnc: "enc:v1:x", Folders: []string{"INBOX"},
		PollIntervalSec: 300, Enabled: true, CreatedAt: stamp, UpdatedAt: stamp,
	}); err != nil {
		t.Fatalf("seeding mailbox: %v", err)
	}
	if err := sqliterepo.NewNotifierRepo(dbs).Create(ctx, repo.Notifier{
		ID: "n1", Name: "push", Kind: "ntfy", URL: "https://ntfy.test", Topic: "envelo",
		Enabled: true, CreatedAt: stamp, UpdatedAt: stamp,
	}); err != nil {
		t.Fatalf("seeding notifier: %v", err)
	}
	if err := sqliterepo.NewParserRepo(dbs).Create(ctx, repo.Parser{
		ID: "p1", Name: "IDFC", Enabled: true, NotifierID: "n1", ConditionsMode: "ALL",
		State: "OK", PayloadTemplate: `{"data": {{data}}}`, MailboxIDs: []string{"mb1"},
		Fields:    []repo.ParserField{{ID: "f1", Key: "amount"}},
		CreatedAt: stamp, UpdatedAt: stamp,
	}); err != nil {
		t.Fatalf("seeding parser: %v", err)
	}

	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	messages := sqliterepo.NewMessageRepo(dbs)

	// One message from 40 days ago, one from 2 days ago, and one from 40 days ago
	// whose delivery is still in flight.
	seed := func(id string, age time.Duration) {
		received := clock.Stamp(now.Add(-age))
		if _, err := messages.Insert(ctx, repo.Message{
			ID: id, MailboxID: "mb1", Folder: "INBOX", UIDValidity: 1, UID: uint32(len(id)),
			MessageID: id, From: "a@b.test", To: "me@example.com", Subject: "old",
			ReceivedAt: received, StoredAt: received,
		}); err != nil {
			t.Fatalf("seeding message: %v", err)
		}
	}
	seed("ancient", 40*24*time.Hour)
	seed("recent", 48*time.Hour)
	seed("inflight", 40*24*time.Hour)

	matches := sqliterepo.NewMatchRepo(dbs)
	if _, err := matches.Insert(ctx, repo.Match{
		ID: "m1", ParserID: "p1", MessageID: "inflight", Status: "PENDING_DELIVERY",
		Document: `{"amount":"1"}`, TiedWith: "[]", Diagnostics: "[]", CreatedAt: stamp,
	}); err != nil {
		t.Fatalf("seeding match: %v", err)
	}

	settings := sqliterepo.NewSettingsRepo(dbs)
	idempotency := sqliterepo.NewIdempotencyRepo(dbs)
	return &retentionFixture{
		svc: New(Deps{
			Settings:    settings,
			Messages:    messages,
			Idempotency: idempotency,
			Retention:   DefaultRetentionDays,
			Version:     "test",
		}),
		settings: settings,
		messages: messages,
		matches:  matches,
		now:      now,
	}
}

func (f *retentionFixture) remaining(t *testing.T) map[string]bool {
	t.Helper()
	ctx := context.Background()
	stored, err := f.messages.List(ctx, repo.MessageFilter{Limit: 100})
	if err != nil {
		t.Fatalf("listing messages: %v", err)
	}
	ids := map[string]bool{}
	for _, message := range stored {
		ids[message.ID] = true
	}
	return ids
}

func TestSweepDeletesOnlyWhatIsPastRetention(t *testing.T) {
	f := newRetentionFixture(t)

	deleted, err := f.svc.Sweep(context.Background(), f.now)
	if err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	if deleted != 1 {
		t.Fatalf("deleted = %d, want 1", deleted)
	}

	remaining := f.remaining(t)
	if remaining["ancient"] {
		t.Fatal("an old message survived the sweep")
	}
	if !remaining["recent"] {
		t.Fatal("a message inside the window was deleted")
	}
	if !remaining["inflight"] {
		t.Fatal("a message with a pending delivery was deleted")
	}

	// The match on the protected message is still there.
	if match, err := f.matches.Get(context.Background(), "m1"); err != nil || match == nil {
		t.Fatalf("the pending match was lost: %v", err)
	}
}

func TestAChangedSettingChangesTheSweep(t *testing.T) {
	f := newRetentionFixture(t)
	ctx := context.Background()

	if _, err := f.svc.Update(ctx, Input{RetentionDays: 1}); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if _, err := f.svc.Sweep(ctx, f.now); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	if remaining := f.remaining(t); remaining["recent"] {
		t.Fatal("a two-day-old message survived a one-day window")
	}
}

func TestRetentionFallsBackWhenTheStoredValueIsNonsense(t *testing.T) {
	f := newRetentionFixture(t)
	ctx := context.Background()

	// A hand-edited database is not a reason to delete everything.
	if err := f.settings.Set(ctx, RetentionKey, "soon"); err != nil {
		t.Fatalf("writing a bad setting: %v", err)
	}
	days, err := f.svc.RetentionDays(ctx)
	if err != nil {
		t.Fatalf("RetentionDays: %v", err)
	}
	if days != DefaultRetentionDays {
		t.Fatalf("retention = %d, want the default", days)
	}
}
