// Package settingsservice owns the few values an operator can change, and the
// retention sweep that keeps the database from growing without limit.
package settingsservice

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"github.com/mohan9182/envelo/internal/clock"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/repo"
)

const (
	RetentionKey         = "retention_days"
	DefaultRetentionDays = 30
	// idempotencyTTL only has to outlive a double-click or a retried request.
	idempotencyTTL = 24 * time.Hour
)

type Deps struct {
	Settings    repo.SettingsRepo
	Messages    repo.MessageRepo
	Idempotency repo.IdempotencyRepo
	Retention   int
	Version     string
}

type Service struct {
	settings    repo.SettingsRepo
	messages    repo.MessageRepo
	idempotency repo.IdempotencyRepo
	fallback    int
	version     string
}

func New(deps Deps) *Service {
	fallback := deps.Retention
	if fallback < 1 {
		fallback = DefaultRetentionDays
	}
	return &Service{
		settings:    deps.Settings,
		messages:    deps.Messages,
		idempotency: deps.Idempotency,
		fallback:    fallback,
		version:     deps.Version,
	}
}

type View struct {
	RetentionDays int    `json:"retentionDays"`
	Version       string `json:"version"`
}

type Input struct {
	RetentionDays int `json:"retentionDays"`
}

func (s *Service) Get(ctx context.Context) (View, error) {
	days, err := s.RetentionDays(ctx)
	if err != nil {
		return View{}, err
	}
	return View{RetentionDays: days, Version: s.version}, nil
}

func (s *Service) Update(ctx context.Context, input Input) (View, error) {
	if input.RetentionDays < 1 || input.RetentionDays > 3650 {
		return View{}, apperrors.BadRequest("invalid_retention", "Keep mail between 1 and 3650 days.")
	}
	if err := s.settings.Set(ctx, RetentionKey, strconv.Itoa(input.RetentionDays)); err != nil {
		return View{}, apperrors.Internal(err)
	}
	return s.Get(ctx)
}

func (s *Service) RetentionDays(ctx context.Context) (int, error) {
	stored, err := s.settings.All(ctx)
	if err != nil {
		return 0, apperrors.Internal(err)
	}
	raw, ok := stored[RetentionKey]
	if !ok {
		return s.fallback, nil
	}
	days, err := strconv.Atoi(raw)
	if err != nil || days < 1 || days > 3650 {
		return s.fallback, nil
	}
	return days, nil
}

// Sweep deletes messages older than the retention window, and idempotency keys
// that are too old to replay. Matches go with the messages by cascade, except
// those still waiting for a delivery attempt.
func (s *Service) Sweep(ctx context.Context, now time.Time) (int, error) {
	days, err := s.RetentionDays(ctx)
	if err != nil {
		return 0, err
	}
	cutoff := clock.Stamp(now.AddDate(0, 0, -days))
	deleted, err := s.messages.DeleteBefore(ctx, cutoff)
	if err != nil {
		return 0, apperrors.Internal(err)
	}
	if deleted > 0 {
		slog.Info("retention sweep", "deleted", deleted, "days", days)
	}

	if s.idempotency != nil {
		if _, err := s.idempotency.DeleteBefore(ctx, clock.Stamp(now.Add(-idempotencyTTL))); err != nil {
			slog.Warn("pruning idempotency keys", "err", err)
		}
	}
	return deleted, nil
}

func (s *Service) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 24 * time.Hour
	}

	if _, err := s.Sweep(ctx, clock.Now()); err != nil {
		slog.Error("retention sweep", "err", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := s.Sweep(ctx, clock.Now()); err != nil {
				slog.Error("retention sweep", "err", err)
			}
		}
	}
}
