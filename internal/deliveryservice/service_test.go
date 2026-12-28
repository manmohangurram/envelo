package deliveryservice

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mohan9182/envelo/internal/clock"
	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/repo"
	sqliterepo "github.com/mohan9182/envelo/internal/repo/sqlite"
	"github.com/mohan9182/envelo/internal/secrets"
)

type deliveryFixture struct {
	svc       *Service
	matches   *sqliterepo.MatchRepo
	notifiers *sqliterepo.NotifierRepo
	messages  *sqliterepo.MessageRepo
	now       time.Time
}

func newDeliveryFixture(t *testing.T, notifierURL, document string) *deliveryFixture {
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

	notifiers := sqliterepo.NewNotifierRepo(dbs)
	if err := notifiers.Create(ctx, repo.Notifier{
		ID: "n1", Name: "ledger", Kind: "webhook", URL: notifierURL,
		Enabled: true, CreatedAt: stamp, UpdatedAt: stamp,
	}); err != nil {
		t.Fatalf("seeding notifier: %v", err)
	}

	parser := repo.Parser{
		ID: "p1", Name: "IDFC card spend", Enabled: true, NotifierID: "n1",
		ConditionsMode: "ALL", State: "OK",
		PayloadTemplate: `{"amount": "{{data.amount}}", "parser": "{{parser.name}}"}`,
		MailboxIDs:      []string{"mb1"},
		Fields:          []repo.ParserField{{ID: "f1", Key: "amount"}},
		CreatedAt:       stamp, UpdatedAt: stamp,
	}
	if err := sqliterepo.NewParserRepo(dbs).Create(ctx, parser); err != nil {
		t.Fatalf("seeding parser: %v", err)
	}

	messages := sqliterepo.NewMessageRepo(dbs)
	if _, err := messages.Insert(ctx, repo.Message{
		ID: "msg1", MailboxID: "mb1", Folder: "INBOX", UIDValidity: 7, UID: 42,
		MessageID: "<abc@idfc>", From: "alerts@idfcfirstbank.com", To: "me@example.com",
		Subject: "Card transaction", ReceivedAt: stamp, StoredAt: stamp,
	}); err != nil {
		t.Fatalf("seeding message: %v", err)
	}

	matches := sqliterepo.NewMatchRepo(dbs)
	if _, err := matches.Insert(ctx, repo.Match{
		ID: "match1", ParserID: "p1", MessageID: "msg1", Status: "PENDING_DELIVERY",
		Document: document, TiedWith: "[]", Diagnostics: "[]", CreatedAt: stamp,
	}); err != nil {
		t.Fatalf("seeding match: %v", err)
	}

	cipher, err := secrets.New([]byte("0123456789012345678901234567890123"))
	if err != nil {
		t.Fatalf("creating cipher: %v", err)
	}

	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	service := New(matches, notifiers, cipher)
	service.now = func() time.Time { return now }

	return &deliveryFixture{svc: service, matches: matches, notifiers: notifiers, messages: messages, now: now}
}

func (f *deliveryFixture) status(t *testing.T) *repo.MatchRow {
	t.Helper()
	row, err := f.matches.Get(context.Background(), "match1")
	if err != nil || row == nil {
		t.Fatalf("reading match: %v", err)
	}
	return row
}

func TestDeliverySucceedsAndIsRecorded(t *testing.T) {
	var received atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
	}))
	defer server.Close()

	f := newDeliveryFixture(t, server.URL, `{"amount":"4,500.00"}`)

	if got := f.svc.DeliverDue(context.Background(), 10); got != 1 {
		t.Fatalf("delivered %d matches, want 1", got)
	}

	row := f.status(t)
	if row.Status != StatusDelivered || row.DeliveredAt == "" {
		t.Fatalf("match = %+v", row)
	}
	if row.Attempts != 1 {
		t.Fatalf("attempts = %d", row.Attempts)
	}
	if received.Load() != 1 {
		t.Fatalf("the notifier received %d requests", received.Load())
	}
}

func TestAFailureSchedulesARetryAndWaitsForIt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	f := newDeliveryFixture(t, server.URL, `{"amount":"4,500.00"}`)
	ctx := context.Background()

	f.svc.DeliverDue(ctx, 10)
	row := f.status(t)
	if row.Status != StatusRetrying || row.Attempts != 1 {
		t.Fatalf("match = %+v", row)
	}
	if row.NextAttemptAt != clock.Stamp(f.now.Add(time.Minute)) {
		t.Fatalf("next attempt = %q, want one minute later", row.NextAttemptAt)
	}
	if row.LastError == "" {
		t.Fatal("the failure reason was not recorded")
	}

	// Still inside the backoff: nothing is due.
	if got := f.svc.DeliverDue(ctx, 10); got != 0 {
		t.Fatalf("delivered %d matches inside the backoff", got)
	}

	// Past the backoff: due again, and the second gap is five minutes.
	f.svc.now = func() time.Time { return f.now.Add(90 * time.Second) }
	if got := f.svc.DeliverDue(ctx, 10); got != 1 {
		t.Fatalf("delivered %d matches after the backoff, want 1", got)
	}
	row = f.status(t)
	if row.Attempts != 2 || row.NextAttemptAt != clock.Stamp(f.now.Add(90*time.Second+5*time.Minute)) {
		t.Fatalf("match = %+v", row)
	}
}

func TestThreeFailuresEndInAFailedDelivery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	f := newDeliveryFixture(t, server.URL, `{"amount":"4,500.00"}`)
	ctx := context.Background()

	f.svc.DeliverDue(ctx, 10)
	f.svc.now = func() time.Time { return f.now.Add(2 * time.Minute) }
	f.svc.DeliverDue(ctx, 10)
	f.svc.now = func() time.Time { return f.now.Add(10 * time.Minute) }
	f.svc.DeliverDue(ctx, 10)

	row := f.status(t)
	if row.Status != StatusFailed || row.Attempts != maxAttempts {
		t.Fatalf("match = %+v", row)
	}
	if row.NextAttemptAt != "" {
		t.Fatalf("a failed delivery still has a next attempt: %q", row.NextAttemptAt)
	}
}

func TestRetrySendsAgainAfterAFailure(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The first three attempts fail, which is the whole retry budget.
		if calls.Add(1) <= 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
	}))
	defer server.Close()

	f := newDeliveryFixture(t, server.URL, `{"amount":"4,500.00"}`)
	ctx := context.Background()

	f.svc.DeliverDue(ctx, 10)
	f.svc.now = func() time.Time { return f.now.Add(2 * time.Minute) }
	f.svc.DeliverDue(ctx, 10)
	f.svc.now = func() time.Time { return f.now.Add(10 * time.Minute) }
	f.svc.DeliverDue(ctx, 10)
	if row := f.status(t); row.Status != StatusFailed {
		t.Fatalf("status = %q", row.Status)
	}

	// The operator fixes the far side and retries by hand.
	outcome, err := f.svc.Retry(ctx, "match1")
	if err != nil {
		t.Fatalf("Retry: %v", err)
	}
	if !outcome.Delivered {
		t.Fatalf("outcome = %+v", outcome)
	}
	if row := f.status(t); row.Status != StatusDelivered {
		t.Fatalf("status = %q", row.Status)
	}
}

func TestRetryRefusesAMatchThatIsNotAFailedDelivery(t *testing.T) {
	f := newDeliveryFixture(t, "https://unused.test", `{"amount":"4,500.00"}`)

	_, err := f.svc.Retry(context.Background(), "match1")
	if err == nil {
		t.Fatal("a pending match was retried")
	}
	if _, err := f.svc.Retry(context.Background(), "nope"); err == nil {
		t.Fatal("a missing match was retried")
	}
}

func TestAMissingDocumentFieldFailsWithoutSpendingRetries(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()

	// The payload names data.amount, the stored document does not have it.
	f := newDeliveryFixture(t, server.URL, `{"merchant":"AMAZON"}`)

	f.svc.DeliverDue(context.Background(), 10)
	row := f.status(t)
	if row.Status != StatusFailed {
		t.Fatalf("status = %q", row.Status)
	}
	if row.Attempts != 1 {
		t.Fatalf("attempts = %d, want 1", row.Attempts)
	}
	if row.LastError == "" {
		t.Fatal("the reason was not recorded")
	}
}

func TestADisabledNotifierFailsTheMatch(t *testing.T) {
	f := newDeliveryFixture(t, "https://unused.test", `{"amount":"4,500.00"}`)
	ctx := context.Background()

	notifier, err := f.notifiers.Get(ctx, "n1")
	if err != nil || notifier == nil {
		t.Fatalf("reading notifier: %v", err)
	}
	notifier.Enabled = false
	if err := f.notifiers.Update(ctx, *notifier); err != nil {
		t.Fatalf("updating notifier: %v", err)
	}

	f.svc.DeliverDue(ctx, 10)
	if row := f.status(t); row.Status != StatusFailed {
		t.Fatalf("status = %q", row.Status)
	}
}

func TestSendTestReportsTheRealAnswer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"bad token"}`))
	}))
	defer server.Close()

	f := newDeliveryFixture(t, server.URL, `{"amount":"1"}`)
	notifier, err := f.notifiers.Get(context.Background(), "n1")
	if err != nil || notifier == nil {
		t.Fatalf("reading notifier: %v", err)
	}

	result, err := f.svc.SendTest(context.Background(), *notifier)
	if err == nil {
		t.Fatal("a 403 was reported as a passing test")
	}
	if result.Status != http.StatusForbidden || result.Body == "" {
		t.Fatalf("result = %+v", result)
	}
}

// seedSecondMatch stores a second message and match on the same parser, so a
// pass has two deliveries to make.
func (f *deliveryFixture) seedSecondMatch(t *testing.T) {
	t.Helper()

	ctx := context.Background()
	stamp := clock.NowStamp()

	if _, err := f.messages.Insert(ctx, repo.Message{
		ID: "msg2", MailboxID: "mb1", Folder: "INBOX", UIDValidity: 7, UID: 43,
		MessageID: "<def@idfc>", From: "alerts@idfcfirstbank.com", To: "me@example.com",
		Subject: "Second transaction", ReceivedAt: stamp, StoredAt: stamp,
	}); err != nil {
		t.Fatalf("seeding second message: %v", err)
	}
	if _, err := f.matches.Insert(ctx, repo.Match{
		ID: "match2", ParserID: "p1", MessageID: "msg2", Status: "PENDING_DELIVERY",
		Document: `{"amount":"100.00"}`, TiedWith: "[]", Diagnostics: "[]", CreatedAt: stamp,
	}); err != nil {
		t.Fatalf("seeding second match: %v", err)
	}
}

func TestDeliveriesRunAtTheSameTime(t *testing.T) {
	var arrived sync.WaitGroup
	arrived.Add(2)
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		arrived.Done()
		select {
		case <-release:
		case <-time.After(2 * time.Second):
		}
	}))
	defer server.Close()

	f := newDeliveryFixture(t, server.URL, `{"amount":"4,500.00"}`)
	f.seedSecondMatch(t)

	finished := make(chan int, 1)
	go func() { finished <- f.svc.DeliverDue(context.Background(), 10) }()

	// Both requests must be in flight at once; the wait below is what releases
	// them. A sequential pass would never reach two.
	go func() {
		arrived.Wait()
		close(release)
	}()

	select {
	case delivered := <-finished:
		if delivered != 2 {
			t.Fatalf("delivered %d matches, want 2", delivered)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the two deliveries did not run at the same time")
	}
}
