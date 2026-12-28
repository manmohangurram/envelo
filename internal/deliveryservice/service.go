// Package deliveryservice renders a match into a payload and posts it to the
// parser's notifier. It owns the whole delivery state machine: three attempts,
// a fixed backoff, and a manual retry for the operator.
package deliveryservice

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/mohan9182/envelo/internal/clock"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/repo"
	"github.com/mohan9182/envelo/internal/secrets"
)

const (
	StatusDelivered = "DELIVERED"
	StatusRetrying  = "RETRYING"
	StatusFailed    = "FAILED_DELIVERY"

	// maxAttempts is the spec's budget: three sends, then the operator decides.
	maxAttempts = 3
	batch       = 20
	// maxConcurrentSends bounds how many notifiers are hit at once: a dead endpoint
	// costs ten seconds and must not delay the rest.
	maxConcurrentSends = 4
)

// retryDelays[i] is the wait after failure i+1; three attempts use only two gaps.
var retryDelays = []time.Duration{time.Minute, 5 * time.Minute}

type Service struct {
	matches   repo.MatchRepo
	notifiers repo.NotifierRepo
	cipher    *secrets.Cipher
	sender    *Sender
	now       func() time.Time
}

func New(matches repo.MatchRepo, notifiers repo.NotifierRepo, cipher *secrets.Cipher) *Service {
	sender := NewSender()
	return &Service{
		matches:   matches,
		notifiers: notifiers,
		cipher:    cipher,
		sender:    sender,
		now:       clock.Now,
	}
}

type Outcome struct {
	Delivered bool   `json:"delivered"`
	Attempts  int    `json:"attempts"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
}

func (s *Service) DeliverDue(ctx context.Context, limit int) int {
	if limit <= 0 || limit > batch {
		limit = batch
	}

	due, err := s.matches.ListDue(ctx, clock.Stamp(s.now()), limit)
	if err != nil {
		slog.Error("listing matches due for delivery", "err", err)
		return 0
	}

	slots := make(chan struct{}, maxConcurrentSends)
	var wg sync.WaitGroup

	for _, delivery := range due {
		wg.Add(1)
		go func(delivery repo.Delivery) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()

			if ctx.Err() != nil {
				return
			}
			outcome := s.deliverOne(ctx, delivery)
			if outcome.Delivered {
				slog.Info("delivered", "match", delivery.MatchID, "parser", delivery.ParserName)
				return
			}
			slog.Warn("delivery failed", "match", delivery.MatchID, "parser", delivery.ParserName,
				"attempts", outcome.Attempts, "status", outcome.Status, "err", outcome.Error)
		}(delivery)
	}
	wg.Wait()
	return len(due)
}

func (s *Service) Run(ctx context.Context, tick time.Duration) {
	if tick <= 0 {
		tick = 15 * time.Second
	}

	s.drain(ctx)
	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.drain(ctx)
		}
	}
}

func (s *Service) drain(ctx context.Context) {
	for ctx.Err() == nil && s.DeliverDue(ctx, batch) == batch {
	}
}

// Retry sends a failed delivery now, so the caller reports a real result, not a promise.
func (s *Service) Retry(ctx context.Context, matchID string) (Outcome, error) {
	delivery, err := s.matches.GetDelivery(ctx, matchID)
	if err != nil {
		return Outcome{}, apperrors.Internal(err)
	}
	if delivery == nil {
		return Outcome{}, apperrors.NotFound("match_not_found", "That match does not exist.")
	}
	if delivery.Status != StatusFailed {
		return Outcome{}, apperrors.Conflict("match_not_retryable",
			"Only a failed delivery can be retried; this match is "+strings.ToLower(delivery.Status)+".")
	}
	if err := s.matches.Requeue(ctx, matchID, clock.Stamp(s.now().Add(time.Minute))); err != nil {
		return Outcome{}, apperrors.Internal(err)
	}

	delivery.Attempts = 0
	return s.deliverOne(ctx, *delivery), nil
}

// SendTest posts a fixed payload so a notifier can be tried before a parser depends
// on it.
func (s *Service) SendTest(ctx context.Context, notifier repo.Notifier) (Result, error) {
	token, err := s.token(notifier)
	if err != nil {
		return Result{}, err
	}
	return s.sender.Send(ctx, notifier, token, testPayload(notifier.Kind, s.now()))
}

func (s *Service) deliverOne(ctx context.Context, delivery repo.Delivery) Outcome {
	attempts := delivery.Attempts + 1

	fail := func(reason string, permanent bool) Outcome {
		// attempts >= maxAttempts is the policy; the second test guards the delay table.
		if permanent || attempts >= maxAttempts || attempts > len(retryDelays) {
			if err := s.matches.MarkFailed(ctx, delivery.MatchID, attempts, reason); err != nil {
				slog.Error("marking match failed", "match", delivery.MatchID, "err", err)
			}
			return Outcome{Attempts: attempts, Status: StatusFailed, Error: reason}
		}
		next := s.now().Add(retryDelays[attempts-1])
		if err := s.matches.MarkRetry(ctx, delivery.MatchID, attempts, clock.Stamp(next), reason); err != nil {
			slog.Error("scheduling retry", "match", delivery.MatchID, "err", err)
		}
		return Outcome{Attempts: attempts, Status: StatusRetrying, Error: reason}
	}

	payload, renderErr := renderFor(delivery)
	if renderErr != nil {
		// A payload that cannot be rendered never will: retrying reaches the same answer.
		return fail(renderErr.Error(), true)
	}

	notifier, err := s.notifiers.Get(ctx, delivery.NotifierID)
	if err != nil {
		return fail("the notifier could not be read: "+err.Error(), false)
	}
	if notifier == nil {
		return fail("the parser's notifier no longer exists", true)
	}
	if !notifier.Enabled {
		return fail("the notifier is turned off", true)
	}

	token, err := s.token(*notifier)
	if err != nil {
		return fail("the notifier token could not be decrypted: "+err.Error(), true)
	}

	result, sendErr := s.sender.Send(ctx, *notifier, token, payload)
	if sendErr != nil {
		reason := sendErr.Error()
		if result.Status != 0 {
			reason = fmt.Sprintf("%d: %s", result.Status, result.Body)
		}
		if err := s.notifiers.UpdateLastError(ctx, notifier.ID, reason); err != nil {
			slog.Error("recording notifier error", "notifier", notifier.ID, "err", err)
		}
		return fail(reason, false)
	}

	if err := s.matches.MarkDelivered(ctx, delivery.MatchID, clock.NowStamp()); err != nil {
		slog.Error("marking match delivered", "match", delivery.MatchID, "err", err)
	}
	if notifier.LastError != "" {
		if err := s.notifiers.UpdateLastError(ctx, notifier.ID, ""); err != nil {
			slog.Error("clearing notifier error", "notifier", notifier.ID, "err", err)
		}
	}
	return Outcome{Delivered: true, Attempts: attempts, Status: StatusDelivered}
}

func (s *Service) token(notifier repo.Notifier) (string, error) {
	if notifier.TokenEnc == "" {
		return "", nil
	}
	if s.cipher == nil {
		return "", fmt.Errorf("no cipher is configured")
	}
	return s.cipher.Decrypt(notifier.TokenEnc)
}

func renderFor(delivery repo.Delivery) ([]byte, error) {
	if strings.TrimSpace(delivery.PayloadTemplate) == "" {
		return nil, fmt.Errorf("the parser has no payload template")
	}

	document := map[string]string{}
	if strings.TrimSpace(delivery.Document) != "" {
		if err := json.Unmarshal([]byte(delivery.Document), &document); err != nil {
			return nil, fmt.Errorf("the stored document is not a JSON object")
		}
	}

	return Render(delivery.PayloadTemplate, Context{
		ParserID:    delivery.ParserID,
		ParserName:  delivery.ParserName,
		MessageID:   delivery.MessageID,
		MessageMail: delivery.MessageMail,
		From:        delivery.From,
		To:          delivery.To,
		Cc:          delivery.Cc,
		Subject:     delivery.Subject,
		SentAt:      delivery.SentAt,
		ReceivedAt:  delivery.ReceivedAt,
		Mailbox:     delivery.Mailbox,
		Folder:      delivery.Folder,
		UID:         delivery.UID,
		Data:        document,
	})
}

func testPayload(kind string, now time.Time) []byte {
	if kind == "ntfy" {
		return []byte(`{"title":"Envelo test","message":"This is a test notification from Envelo.","priority":3,"tags":["test"]}`)
	}
	return []byte(fmt.Sprintf(
		`{"event":"envelo.test","message":"This is a test payload from Envelo.","sentAt":%q}`,
		clock.Stamp(now)))
}
