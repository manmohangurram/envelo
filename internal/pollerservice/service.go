// Package pollerservice walks every configured folder, stores envelopes, and
// advances one cursor per folder. Bodies are never fetched here.
package pollerservice

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mohan9182/envelo/internal/clock"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/imap"
	"github.com/mohan9182/envelo/internal/repo"
)

// FirstPollLimit keeps the first poll to a teachable sample instead of years of mail.
const FirstPollLimit = 20

// evalBatch bounds a poll's evaluator work so a long backlog cannot hold it open.
const evalBatch = 25

// maxConcurrentPolls stops one unreachable host serialising the rest behind its timeout.
const maxConcurrentPolls = 3

type Connector interface {
	Connect(ctx context.Context, mailbox *repo.Mailbox) (imap.Client, error)
}

type BodyFetch = func(ctx context.Context) ([]byte, error)

// Evaluator turns one stored envelope into matches; a function type so tests pass a closure.
type Evaluator func(ctx context.Context, mailbox *repo.Mailbox, message repo.Message, fetch BodyFetch) error

// Deps is a struct because five positional arguments are read by counting at the call site.
type Deps struct {
	Mailboxes repo.MailboxRepo
	Folders   repo.FolderStateRepo
	Messages  repo.MessageRepo
	Connector Connector
	Evaluator Evaluator
}

type Service struct {
	mailboxes repo.MailboxRepo
	folders   repo.FolderStateRepo
	messages  repo.MessageRepo
	connector Connector
	evaluator Evaluator
	locks     sync.Map // mailbox id -> *sync.Mutex

	backfillMu   sync.Mutex
	backfillIDs  map[string]bool
	backfillWake chan struct{}
}

func New(deps Deps) *Service {
	return &Service{
		mailboxes:    deps.Mailboxes,
		folders:      deps.Folders,
		messages:     deps.Messages,
		connector:    deps.Connector,
		evaluator:    deps.Evaluator,
		backfillIDs:  map[string]bool{},
		backfillWake: make(chan struct{}, 1),
	}
}

// RequestBackfill queues a re-evaluation of every stored envelope in these mailboxes.
// The reset and IMAP drain run on the poller's worker under the mailbox lock, so the
// HTTP handler that saved the parser never waits on IMAP.
func (s *Service) RequestBackfill(mailboxIDs []string) {
	if s.evaluator == nil || len(mailboxIDs) == 0 {
		return
	}

	s.backfillMu.Lock()
	if s.backfillIDs == nil {
		s.backfillIDs = map[string]bool{}
	}
	for _, id := range mailboxIDs {
		if id != "" {
			s.backfillIDs[id] = true
		}
	}
	s.backfillMu.Unlock()

	select {
	case s.backfillWake <- struct{}{}:
	default:
	}
}

type FolderResult struct {
	Folder string
	Stored int
	// Reset is true when the server reported a new UIDVALIDITY for the folder.
	Reset bool
	Error string
}

type Summary struct {
	MailboxID string
	Skipped   bool
	Stored    int
	Folders   []FolderResult
}

// Poll reads one mailbox now, folder by folder; a failing folder does not stop the others.
// One poll of a mailbox runs at a time, or a tick and a manual poll would double the IMAP work.
func (s *Service) Poll(ctx context.Context, mailboxID string) (Summary, error) {
	unlock := s.lockMailbox(mailboxID)
	defer unlock()

	summary := Summary{MailboxID: mailboxID}

	mailbox, err := s.mailboxes.Get(ctx, mailboxID)
	if err != nil {
		return summary, apperrors.Internal(err)
	}
	if mailbox == nil {
		return summary, apperrors.NotFound("mailbox_not_found", "That mailbox does not exist.")
	}
	if !mailbox.Enabled {
		summary.Skipped = true
		return summary, nil
	}

	client, err := s.connector.Connect(ctx, mailbox)
	if err != nil {
		_ = s.mailboxes.UpdatePollSummary(ctx, mailbox.ID, clock.NowStamp(), messageOf(err))
		return summary, err
	}
	defer client.Close()

	stamp := clock.NowStamp()
	var failures []string
	for _, folder := range mailbox.Folders {
		result := s.pollFolder(ctx, client, mailbox, folder, stamp)
		if result.Error != "" {
			failures = append(failures, folder+": "+result.Error)
		}
		summary.Stored += result.Stored
		summary.Folders = append(summary.Folders, result)
	}

	if err := s.mailboxes.UpdatePollSummary(ctx, mailbox.ID, stamp, strings.Join(failures, "; ")); err != nil {
		slog.Error("updating poll summary", "mailbox", mailbox.ID, "err", err)
	}

	if summary.Stored > 0 {
		slog.Info("poll stored new mail", "mailbox", mailbox.Label, "stored", summary.Stored)
	} else {
		slog.Debug("poll found nothing new", "mailbox", mailbox.Label)
	}
	return summary, nil
}

func (s *Service) pollFolder(ctx context.Context, client imap.Client, mailbox *repo.Mailbox, folder, stamp string) FolderResult {
	result := FolderResult{Folder: folder}

	state, err := s.folders.Get(ctx, mailbox.ID, folder)
	if err != nil {
		result.Error = messageOf(err)
		return result
	}
	if state == nil {
		state = &repo.FolderState{MailboxID: mailbox.ID, Folder: folder}
	}

	selection, err := client.Select(ctx, folder)
	if err != nil {
		result.Error = messageOf(err)
		s.saveState(ctx, *state, stamp, result.Error)
		return result
	}

	cursor := state.CursorUID
	if state.CursorUIDValidity != 0 && selection.UIDValidity != state.CursorUIDValidity {
		// The folder was rebuilt: stored UIDs point at different messages now.
		result.Reset = true
		cursor = 0
	}

	envelopes, err := client.Headers(ctx, cursor, FirstPollLimit)
	if err != nil {
		result.Error = messageOf(err)
		s.saveState(ctx, *state, stamp, result.Error)
		return result
	}

	highest := cursor
	for _, envelope := range envelopes {
		inserted, err := s.messages.Insert(ctx, messageFrom(mailbox, folder, selection.UIDValidity, envelope))
		if err != nil {
			result.Error = messageOf(err)
			break
		}
		if inserted {
			result.Stored++
		}
		if envelope.UID > highest {
			highest = envelope.UID
		}
	}

	// An empty folder still needs a cursor past everything it has, or every poll re-reads
	// the newest twenty.
	if len(envelopes) == 0 && selection.UIDNext > 0 && highest == 0 {
		highest = selection.UIDNext - 1
	}

	state.CursorUID = highest
	state.CursorUIDValidity = selection.UIDValidity
	state.LastPolledAt = stamp
	state.LastError = result.Error
	s.saveState(ctx, *state, stamp, result.Error)

	// Cursor before evaluation, so a crash leaves evaluated_at NULL and the next poll
	// picks the message up.
	s.evaluatePending(ctx, client, mailbox, folder, selection.UIDValidity)

	return result
}

func (s *Service) evaluatePending(ctx context.Context, client imap.Client, mailbox *repo.Mailbox, folder string, uidValidity uint32) {
	if s.evaluator == nil {
		return
	}

	pending, err := s.messages.PendingForEval(ctx, mailbox.ID, folder, uidValidity, evalBatch)
	if err != nil {
		slog.Error("listing pending messages", "mailbox", mailbox.ID, "folder", folder, "err", err)
		return
	}
	s.evaluateBatch(ctx, client, mailbox, pending)
}

func (s *Service) evaluateBatch(ctx context.Context, client imap.Client, mailbox *repo.Mailbox, pending []repo.Message) bool {
	progressed := false
	for _, message := range pending {
		uid := message.UID
		fetch := func(ctx context.Context) ([]byte, error) { return client.Body(ctx, uid) }
		if err := s.evaluator(ctx, mailbox, message, fetch); err != nil {
			// Left unevaluated so the next poll retries it.
			slog.Error("evaluating message", "mailbox", mailbox.ID, "message", message.ID, "err", err)
			continue
		}
		if err := s.messages.MarkEvaluated(ctx, message.ID, clock.NowStamp()); err != nil {
			slog.Error("marking message evaluated", "message", message.ID, "err", err)
			continue
		}
		progressed = true
	}
	return progressed
}

func (s *Service) drainBackfill(ctx context.Context) {
	s.backfillMu.Lock()
	ids := make([]string, 0, len(s.backfillIDs))
	for id := range s.backfillIDs {
		ids = append(ids, id)
	}
	s.backfillIDs = map[string]bool{}
	s.backfillMu.Unlock()

	for _, id := range ids {
		if ctx.Err() != nil {
			return
		}
		s.backfillMailbox(ctx, id)
	}
}

func (s *Service) backfillMailbox(ctx context.Context, mailboxID string) {
	if s.evaluator == nil {
		return
	}
	unlock := s.lockMailbox(mailboxID)
	defer unlock()

	mailbox, err := s.mailboxes.Get(ctx, mailboxID)
	if err != nil {
		slog.Error("loading mailbox for backfill", "mailbox", mailboxID, "err", err)
		return
	}
	if mailbox == nil || !mailbox.Enabled {
		return
	}

	stored, err := s.messages.Count(ctx, repo.MessageFilter{MailboxID: mailboxID})
	if err != nil {
		slog.Error("counting stored messages for backfill", "mailbox", mailboxID, "err", err)
		return
	}
	if stored == 0 {
		return
	}
	if _, err := s.messages.ResetEvaluated(ctx, []string{mailboxID}); err != nil {
		slog.Error("requeueing stored messages", "mailbox", mailboxID, "err", err)
		return
	}

	client, err := s.connector.Connect(ctx, mailbox)
	if err != nil {
		// The envelopes stay pending, so the next poll retries them.
		slog.Warn("backfill could not connect", "mailbox", mailbox.ID, "err", err)
		return
	}
	defer client.Close()

	for _, folder := range mailbox.Folders {
		selection, err := client.Select(ctx, folder)
		if err != nil {
			slog.Warn("backfill could not select folder", "mailbox", mailbox.ID, "folder", folder, "err", err)
			continue
		}
		s.evaluateAll(ctx, client, mailbox, folder, selection.UIDValidity)
	}
}

// evaluateAll drains pending envelopes so a backfill does not stop at one batch.
func (s *Service) evaluateAll(ctx context.Context, client imap.Client, mailbox *repo.Mailbox, folder string, uidValidity uint32) {
	for {
		pending, err := s.messages.PendingForEval(ctx, mailbox.ID, folder, uidValidity, evalBatch)
		if err != nil {
			slog.Error("listing pending messages", "mailbox", mailbox.ID, "folder", folder, "err", err)
			return
		}
		if len(pending) == 0 {
			return
		}
		progressed := s.evaluateBatch(ctx, client, mailbox, pending)
		if !progressed || len(pending) < evalBatch {
			return
		}
	}
}

func (s *Service) lockMailbox(mailboxID string) func() {
	value, _ := s.locks.LoadOrStore(mailboxID, &sync.Mutex{})
	mutex := value.(*sync.Mutex)
	mutex.Lock()
	return mutex.Unlock
}

func (s *Service) saveState(ctx context.Context, state repo.FolderState, stamp, errText string) {
	state.LastPolledAt = stamp
	state.LastError = errText
	if err := s.folders.Upsert(ctx, state); err != nil {
		slog.Error("saving folder state", "mailbox", state.MailboxID, "folder", state.Folder, "err", err)
	}
}

// PollDue polls every enabled mailbox whose interval has elapsed, a few at a time:
// the work waits on IMAP, not the CPU, and one unreachable host must not stall the rest.
func (s *Service) PollDue(ctx context.Context, now time.Time) []Summary {
	mailboxes, err := s.mailboxes.List(ctx)
	if err != nil {
		slog.Error("listing mailboxes for polling", "err", err)
		return nil
	}

	var due []repo.Mailbox
	for _, mailbox := range mailboxes {
		if mailbox.Enabled && s.due(mailbox, now) {
			due = append(due, mailbox)
		}
	}
	if len(due) == 0 {
		return nil
	}

	summaries := make([]Summary, len(due))
	slots := make(chan struct{}, maxConcurrentPolls)
	var wg sync.WaitGroup

	for i, mailbox := range due {
		wg.Add(1)
		go func(i int, mailbox repo.Mailbox) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()

			summary, err := s.Poll(ctx, mailbox.ID)
			if err != nil {
				slog.Warn("poll failed", "mailbox", mailbox.ID, "err", err)
			}
			summaries[i] = summary
		}(i, mailbox)
	}
	wg.Wait()
	return summaries
}

// Run ticks until the context ends; PollDue only dials a mailbox whose interval has elapsed.
func (s *Service) Run(ctx context.Context, tick time.Duration) {
	if tick <= 0 {
		tick = 30 * time.Second
	}
	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	for {
		s.PollDue(ctx, clock.Now())
		select {
		case <-ctx.Done():
			return
		case <-s.backfillWake:
			go s.drainBackfill(ctx)
		case <-ticker.C:
		}
	}
}

func (s *Service) due(mailbox repo.Mailbox, now time.Time) bool {
	if mailbox.LastPolledAt == "" {
		return true
	}
	last, err := clock.Parse(mailbox.LastPolledAt)
	if err != nil {
		return true
	}
	return !now.Before(last.Add(time.Duration(mailbox.PollIntervalSec) * time.Second))
}

func messageFrom(mailbox *repo.Mailbox, folder string, uidValidity uint32, envelope imap.Envelope) repo.Message {
	received := envelope.Date
	if received.IsZero() {
		received = clock.Now()
	}
	// Both timestamps are converted to RFC 3339 UTC here, once, so nothing downstream
	// has to think about zones.
	sentAt := ""
	if !envelope.SentAt.IsZero() {
		sentAt = clock.Stamp(envelope.SentAt)
	} else {
		sentAt = clock.Stamp(received)
	}
	return repo.Message{
		ID:          uuid.Must(uuid.NewV7()).String(),
		MailboxID:   mailbox.ID,
		Folder:      folder,
		UIDValidity: uidValidity,
		UID:         envelope.UID,
		MessageID:   envelope.MessageID,
		From:        envelope.From,
		To:          envelope.To,
		Cc:          envelope.Cc,
		Subject:     envelope.Subject,
		SentAt:      sentAt,
		ReceivedAt:  clock.Stamp(received),
		StoredAt:    clock.NowStamp(),
	}
}

func messageOf(err error) string {
	return apperrors.From(err).Message
}
