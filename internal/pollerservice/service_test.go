package pollerservice

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/mohan9182/envelo/internal/clock"
	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/imap"
	"github.com/mohan9182/envelo/internal/repo"
	sqliterepo "github.com/mohan9182/envelo/internal/repo/sqlite"
)

type fixture struct {
	svc       *Service
	mailboxes repo.MailboxRepo
	folders   repo.FolderStateRepo
	messages  repo.MessageRepo
	fake      *imap.FakeClient
	connector *testConnector
	mailboxID string
}

// testConnector stands in for mailboxservice: the poller only needs "open this
// mailbox", so the test does not have to encrypt anything.
type testConnector struct {
	client *imap.FakeClient
	err    error
	opens  int
}

func (c *testConnector) Connect(context.Context, *repo.Mailbox) (imap.Client, error) {
	c.opens++
	if c.err != nil {
		return nil, c.err
	}
	return c.client, nil
}

func newFixture(t *testing.T, folderCount int) *fixture {
	t.Helper()

	dbs, err := db.Open(filepath.Join(t.TempDir(), "envelo.db"))
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	t.Cleanup(func() { dbs.Close() })

	mailboxRepo := sqliterepo.NewMailboxRepo(dbs)
	folderRepo := sqliterepo.NewFolderStateRepo(dbs)
	messageRepo := sqliterepo.NewMessageRepo(dbs)

	fake := &imap.FakeClient{
		Selection: imap.Selected{UIDValidity: 7, NumMessages: 0, UIDNext: 1},
		Bodies:    map[uint32][]byte{},
	}
	connector := &testConnector{client: fake}

	mailbox := repo.Mailbox{
		ID:              "mb1",
		Label:           "HDFC primary",
		Host:            "imap.example.com",
		Port:            993,
		TLS:             "implicit",
		Username:        "me",
		PasswordEnc:     "enc:v1:x",
		Folders:         []string{"INBOX"},
		PollIntervalSec: 300,
		Enabled:         true,
		CreatedAt:       clock.NowStamp(),
		UpdatedAt:       clock.NowStamp(),
	}
	if folderCount > 1 {
		mailbox.Folders = []string{"INBOX", "Bills"}
	}
	if err := mailboxRepo.Create(context.Background(), mailbox); err != nil {
		t.Fatalf("creating mailbox: %v", err)
	}

	return &fixture{
		svc: New(Deps{
			Mailboxes: mailboxRepo,
			Folders:   folderRepo,
			Messages:  messageRepo,
			Connector: connector,
		}),
		connector: connector,
		mailboxes: mailboxRepo,
		folders:   folderRepo,
		messages:  messageRepo,
		fake:      fake,
		mailboxID: mailbox.ID,
	}
}

func envelope(uid uint32) imap.Envelope {
	return imap.Envelope{
		UID:       uid,
		MessageID: "id-" + string(rune('a'+uid%26)),
		From:      "alerts@idfcfirstbank.com",
		To:        "me@example.com",
		Subject:   "Transaction alert",
		Date:      time.Date(2026, 11, 29, 11, 14, 0, 0, time.UTC),
	}
}

func envelopes(from, to uint32) []imap.Envelope {
	var list []imap.Envelope
	for uid := from; uid <= to; uid++ {
		list = append(list, envelope(uid))
	}
	return list
}

func (f *fixture) folderState(t *testing.T, folder string) repo.FolderState {
	t.Helper()
	state, err := f.folders.Get(context.Background(), f.mailboxID, folder)
	if err != nil {
		t.Fatalf("reading folder state: %v", err)
	}
	if state == nil {
		t.Fatalf("no state for %s", folder)
	}
	return *state
}

func (f *fixture) messageCount(t *testing.T) int {
	t.Helper()
	total, err := f.messages.Count(context.Background(), repo.MessageFilter{})
	if err != nil {
		t.Fatalf("counting messages: %v", err)
	}
	return total
}

func TestFirstPollStoresTheNewestTwenty(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	f.fake.Envelopes = envelopes(1, 25)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 25, UIDNext: 26}

	summary, err := f.svc.Poll(ctx, f.mailboxID)
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if summary.Stored != 20 {
		t.Fatalf("stored = %d, want 20", summary.Stored)
	}
	if f.messageCount(t) != 20 {
		t.Fatalf("messages in the database = %d", f.messageCount(t))
	}

	state := f.folderState(t, "INBOX")
	if state.CursorUID != 25 || state.CursorUIDValidity != 7 {
		t.Fatalf("cursor = %d/%d, want 25/7", state.CursorUID, state.CursorUIDValidity)
	}
	if state.LastPolledAt == "" {
		t.Fatal("last_polled_at was not set")
	}
}

func TestSecondPollStoresOnlyNewMessages(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	f.fake.Envelopes = envelopes(1, 25)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 25, UIDNext: 26}
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("first Poll: %v", err)
	}

	f.fake.Envelopes = envelopes(1, 28)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 28, UIDNext: 29}
	summary, err := f.svc.Poll(ctx, f.mailboxID)
	if err != nil {
		t.Fatalf("second Poll: %v", err)
	}
	if summary.Stored != 3 {
		t.Fatalf("stored = %d, want 3", summary.Stored)
	}
	if got := f.folderState(t, "INBOX").CursorUID; got != 28 {
		t.Fatalf("cursor = %d, want 28", got)
	}
}

func TestRePollingTheSameUIDsStoresNothingNew(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	f.fake.Envelopes = envelopes(1, 3)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 3, UIDNext: 4}
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("Poll: %v", err)
	}

	// Cursor is reset by hand, so the same UIDs are offered again.
	if err := f.folders.Upsert(ctx, repo.FolderState{MailboxID: f.mailboxID, Folder: "INBOX", CursorUIDValidity: 7}); err != nil {
		t.Fatalf("resetting cursor: %v", err)
	}

	summary, err := f.svc.Poll(ctx, f.mailboxID)
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if summary.Stored != 0 {
		t.Fatalf("stored = %d, want 0", summary.Stored)
	}
	if f.messageCount(t) != 3 {
		t.Fatalf("messages = %d, want 3", f.messageCount(t))
	}
}

func TestUIDValidityChangeResetsTheCursorAndKeepsHistory(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	f.fake.Envelopes = envelopes(1, 25)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 25, UIDNext: 26}
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("first Poll: %v", err)
	}

	// The server rebuilt the mailbox: same UIDs, new epoch, different messages.
	f.fake.Envelopes = envelopes(1, 3)
	f.fake.Selection = imap.Selected{UIDValidity: 8, NumMessages: 3, UIDNext: 4}

	summary, err := f.svc.Poll(ctx, f.mailboxID)
	if err != nil {
		t.Fatalf("second Poll: %v", err)
	}
	if len(summary.Folders) != 1 || !summary.Folders[0].Reset {
		t.Fatalf("the poll did not report a reset: %+v", summary.Folders)
	}

	state := f.folderState(t, "INBOX")
	if state.CursorUIDValidity != 8 || state.CursorUID != 3 {
		t.Fatalf("cursor = %d/%d, want 3/8", state.CursorUID, state.CursorUIDValidity)
	}
	// 20 from the first epoch plus 3 from the second: history is not deleted.
	if got := f.messageCount(t); got != 23 {
		t.Fatalf("messages = %d, want 23", got)
	}
}

func TestDisabledMailboxIsSkipped(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	mailbox, err := f.mailboxes.Get(ctx, f.mailboxID)
	if err != nil || mailbox == nil {
		t.Fatalf("loading mailbox: %v", err)
	}
	mailbox.Enabled = false
	if err := f.mailboxes.Update(ctx, *mailbox); err != nil {
		t.Fatalf("updating mailbox: %v", err)
	}

	summary, err := f.svc.Poll(ctx, f.mailboxID)
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if !summary.Skipped {
		t.Fatal("a disabled mailbox was polled")
	}
	if f.connector.opens != 0 {
		t.Fatal("a disabled mailbox opened a connection")
	}
}

func TestConnectionFailureIsRecordedOnTheMailbox(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	f.connector.err = errors.New("IMAP auth failed")
	if _, err := f.svc.Poll(ctx, f.mailboxID); err == nil {
		t.Fatal("Poll succeeded although the connection failed")
	}

	mailbox, err := f.mailboxes.Get(ctx, f.mailboxID)
	if err != nil || mailbox == nil {
		t.Fatalf("loading mailbox: %v", err)
	}
	if mailbox.LastError == "" {
		t.Fatal("last_error was not recorded")
	}
}

func TestOneFailingFolderDoesNotStopTheOthers(t *testing.T) {
	f := newFixture(t, 2)
	ctx := context.Background()

	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 2, UIDNext: 3}
	f.fake.Envelopes = envelopes(1, 2)
	f.fake.SelectErrors = map[string]error{"Bills": errors.New("no such folder")}

	summary, err := f.svc.Poll(ctx, f.mailboxID)
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if len(summary.Folders) != 2 {
		t.Fatalf("folders = %+v", summary.Folders)
	}
	if summary.Folders[0].Stored != 2 || summary.Folders[0].Error != "" {
		t.Fatalf("INBOX = %+v", summary.Folders[0])
	}
	if summary.Folders[1].Error == "" {
		t.Fatalf("Bills should have failed: %+v", summary.Folders[1])
	}
}

func TestPollDueRespectsTheInterval(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	f.fake.Envelopes = envelopes(1, 1)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 1, UIDNext: 2}

	now := clock.Now()
	summaries := f.svc.PollDue(ctx, now)
	if len(summaries) != 1 {
		t.Fatalf("first PollDue = %d summaries, want 1", len(summaries))
	}

	// Immediately after, nothing is due.
	if got := f.svc.PollDue(ctx, now); len(got) != 0 {
		t.Fatalf("second PollDue = %d summaries, want 0", len(got))
	}

	// After the interval (300s), it is due again.
	later := now.Add(301 * time.Second)
	if got := f.svc.PollDue(ctx, later); len(got) != 1 {
		t.Fatalf("PollDue after the interval = %d summaries, want 1", len(got))
	}
}

// withEvaluator swaps in a service that records what it is asked to evaluate, so
// the wiring between storing an envelope and evaluating it stays observable.
func (f *fixture) withEvaluator(eval Evaluator) {
	f.svc = New(Deps{
		Mailboxes: f.mailboxes,
		Folders:   f.folders,
		Messages:  f.messages,
		Connector: f.connector,
		Evaluator: eval,
	})
}

func TestPollEvaluatesNewMessagesExactlyOnce(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	var evaluated []string
	f.withEvaluator(func(_ context.Context, _ *repo.Mailbox, message repo.Message, _ BodyFetch) error {
		evaluated = append(evaluated, message.ID)
		return nil
	})

	f.fake.Envelopes = envelopes(1, 3)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 3, UIDNext: 4}
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if len(evaluated) != 3 {
		t.Fatalf("evaluated %d messages, want 3", len(evaluated))
	}

	// A second poll stores nothing new, so nothing is evaluated again.
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("second Poll: %v", err)
	}
	if len(evaluated) != 3 {
		t.Fatalf("evaluated %d messages after the second poll, want 3", len(evaluated))
	}
}

func TestAFailedEvaluationIsRetriedOnTheNextPoll(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	attempts := 0
	f.withEvaluator(func(_ context.Context, _ *repo.Mailbox, _ repo.Message, _ BodyFetch) error {
		attempts++
		if attempts == 1 {
			return errors.New("the database was busy")
		}
		return nil
	})

	f.fake.Envelopes = envelopes(1, 1)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 1, UIDNext: 2}
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("Poll: %v", err)
	}

	// The message is still behind the cursor, but it is not evaluated yet, so the
	// next poll of the folder hands it over again.
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("second Poll: %v", err)
	}
	if attempts != 2 {
		t.Fatalf("evaluation attempts = %d, want 2", attempts)
	}
}

func TestBackfillReEvaluatesAlreadyEvaluatedMessages(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	evaluated := 0
	f.withEvaluator(func(_ context.Context, _ *repo.Mailbox, _ repo.Message, _ BodyFetch) error {
		evaluated++
		return nil
	})

	f.fake.Envelopes = envelopes(1, 3)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 3, UIDNext: 4}
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if evaluated != 3 {
		t.Fatalf("evaluated after poll = %d, want 3", evaluated)
	}

	f.svc.RequestBackfill([]string{f.mailboxID})
	f.svc.drainBackfill(ctx)
	if evaluated != 6 {
		t.Fatalf("evaluated after backfill = %d, want 6", evaluated)
	}

	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("Poll after backfill: %v", err)
	}
	if evaluated != 6 {
		t.Fatalf("a backfilled message was evaluated again by the next poll: %d", evaluated)
	}
}

func TestBackfillDrainsEveryPendingBatch(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	f.fake.Envelopes = envelopes(1, 20)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 20, UIDNext: 21}
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("first Poll: %v", err)
	}
	f.fake.Envelopes = envelopes(1, 30)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 30, UIDNext: 31}
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("second Poll: %v", err)
	}

	evaluated := 0
	f.withEvaluator(func(_ context.Context, _ *repo.Mailbox, _ repo.Message, _ BodyFetch) error {
		evaluated++
		return nil
	})
	f.svc.RequestBackfill([]string{f.mailboxID})
	f.svc.drainBackfill(ctx)
	if evaluated != 30 {
		t.Fatalf("backfill evaluated %d messages, want 30", evaluated)
	}
	pending, err := f.messages.PendingForEval(ctx, f.mailboxID, "INBOX", 7, 50)
	if err != nil {
		t.Fatalf("listing pending messages: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("pending after backfill = %d, want 0", len(pending))
	}
}

func TestBackfillStopsWhenTheEvaluatorKeepsFailing(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	attempts := 0
	f.withEvaluator(func(_ context.Context, _ *repo.Mailbox, _ repo.Message, _ BodyFetch) error {
		attempts++
		return errors.New("the database was busy")
	})

	f.fake.Envelopes = envelopes(1, 3)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 3, UIDNext: 4}
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("Poll: %v", err)
	}

	f.svc.RequestBackfill([]string{f.mailboxID})
	f.svc.drainBackfill(ctx)
	if attempts != 6 {
		t.Fatalf("attempts = %d, want 6 (one retry pass, no spin)", attempts)
	}
}

func TestBackfillSkipsADisabledMailbox(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	f.fake.Envelopes = envelopes(1, 2)
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 2, UIDNext: 3}
	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("Poll: %v", err)
	}

	mailbox, err := f.mailboxes.Get(ctx, f.mailboxID)
	if err != nil || mailbox == nil {
		t.Fatalf("loading mailbox: %v", err)
	}
	mailbox.Enabled = false
	if err := f.mailboxes.Update(ctx, *mailbox); err != nil {
		t.Fatalf("updating mailbox: %v", err)
	}

	evaluated := 0
	f.withEvaluator(func(_ context.Context, _ *repo.Mailbox, _ repo.Message, _ BodyFetch) error {
		evaluated++
		return nil
	})
	f.svc.RequestBackfill([]string{f.mailboxID})
	f.svc.drainBackfill(ctx)
	if evaluated != 0 {
		t.Fatalf("a disabled mailbox was backfilled: %d", evaluated)
	}
	if f.connector.opens != 1 {
		t.Fatalf("connections = %d, want 1 (one poll, no backfill)", f.connector.opens)
	}
}

// barrierConnector hands out a fresh fake client per call and holds every call
// until the test releases them, so a sequential poll pass cannot get past the
// first mailbox.
type barrierConnector struct {
	started chan struct{}
	release chan struct{}
}

func (c *barrierConnector) Connect(context.Context, *repo.Mailbox) (imap.Client, error) {
	c.started <- struct{}{}
	<-c.release
	return &imap.FakeClient{
		Selection: imap.Selected{UIDValidity: 1, NumMessages: 0, UIDNext: 1},
		Bodies:    map[uint32][]byte{},
	}, nil
}

func TestDueMailboxesArePolledAtTheSameTime(t *testing.T) {
	dbs, err := db.Open(filepath.Join(t.TempDir(), "envelo.db"))
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	t.Cleanup(func() { dbs.Close() })

	ctx := context.Background()
	mailboxes := sqliterepo.NewMailboxRepo(dbs)
	for _, id := range []string{"mb1", "mb2", "mb3"} {
		if err := mailboxes.Create(ctx, repo.Mailbox{
			ID: id, Label: id, Host: "imap.test", Port: 993, TLS: "implicit",
			Username: "me", PasswordEnc: "enc:v1:x", Folders: []string{"INBOX"},
			PollIntervalSec: 300, Enabled: true,
			CreatedAt: clock.NowStamp(), UpdatedAt: clock.NowStamp(),
		}); err != nil {
			t.Fatalf("seeding mailbox %s: %v", id, err)
		}
	}

	connector := &barrierConnector{started: make(chan struct{}, 3), release: make(chan struct{})}
	folders := sqliterepo.NewFolderStateRepo(dbs)
	messages := sqliterepo.NewMessageRepo(dbs)
	svc := New(Deps{
		Mailboxes: mailboxes,
		Folders:   folders,
		Messages:  messages,
		Connector: connector,
	})

	done := make(chan []Summary, 1)
	go func() { done <- svc.PollDue(ctx, clock.Now()) }()

	// All three connections must be open at once. A sequential pass would only
	// ever report the first.
	for i := 0; i < 3; i++ {
		select {
		case <-connector.started:
		case <-time.After(2 * time.Second):
			t.Fatalf("only %d of 3 mailboxes were polled at the same time", i)
		}
	}
	close(connector.release)

	select {
	case summaries := <-done:
		if len(summaries) != 3 {
			t.Fatalf("summaries = %d, want 3", len(summaries))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("PollDue did not finish")
	}
}

func TestPollStoresBothEmailTimestampsInUTC(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	// Sent at 11:14 in IST, delivered (INTERNALDATE) at 12:00 UTC.
	ist := time.FixedZone("IST", 5*3600+30*60)
	f.fake.Envelopes = []imap.Envelope{{
		UID:       1,
		MessageID: "abc@idfc",
		From:      "alerts@idfcfirstbank.com",
		To:        "me@example.com",
		Subject:   "Transaction alert",
		SentAt:    time.Date(2026, 11, 29, 11, 14, 0, 0, ist),
		Date:      time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC),
	}}
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 1, UIDNext: 2}

	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("Poll: %v", err)
	}

	messages, err := f.messages.List(ctx, repo.MessageFilter{})
	if err != nil || len(messages) != 1 {
		t.Fatalf("listing messages: %v (%d)", err, len(messages))
	}
	if messages[0].SentAt != "2026-11-29T05:44:00Z" {
		t.Fatalf("sent_at = %q, want the Date header converted to UTC", messages[0].SentAt)
	}
	if messages[0].ReceivedAt != "2026-11-29T12:00:00Z" {
		t.Fatalf("received_at = %q, want INTERNALDATE in UTC", messages[0].ReceivedAt)
	}
}

func TestPollFallsBackToTheDeliveredTimeWhenThereIsNoDateHeader(t *testing.T) {
	f := newFixture(t, 1)
	ctx := context.Background()

	delivered := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	f.fake.Envelopes = []imap.Envelope{{
		UID: 1, MessageID: "abc@idfc", From: "a@b.test", To: "me@example.com",
		Subject: "No date header", Date: delivered,
	}}
	f.fake.Selection = imap.Selected{UIDValidity: 7, NumMessages: 1, UIDNext: 2}

	if _, err := f.svc.Poll(ctx, f.mailboxID); err != nil {
		t.Fatalf("Poll: %v", err)
	}

	messages, err := f.messages.List(ctx, repo.MessageFilter{})
	if err != nil || len(messages) != 1 {
		t.Fatalf("listing messages: %v (%d)", err, len(messages))
	}
	if messages[0].SentAt != "2026-11-29T12:00:00Z" {
		t.Fatalf("sent_at = %q, want the delivered time", messages[0].SentAt)
	}
}
