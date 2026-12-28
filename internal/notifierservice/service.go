// Package notifierservice owns where a document goes: one ntfy topic or one
// webhook. Tokens are encrypted at rest and never leave this package in clear.
package notifierservice

import (
	"context"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/mohan9182/envelo/internal/clock"
	"github.com/mohan9182/envelo/internal/deliveryservice"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/repo"
	"github.com/mohan9182/envelo/internal/secrets"
)

type Input struct {
	Name  string
	Kind  string
	URL   string
	Topic string
	// Token is nil to keep the stored one, empty to clear it, and a value to replace
	// it: that distinction is what makes editing a notifier safe.
	Token   *string
	Enabled *bool
}

type Service struct {
	notifiers repo.NotifierRepo
	cipher    *secrets.Cipher
	delivery  *deliveryservice.Service
}

func New(notifiers repo.NotifierRepo, cipher *secrets.Cipher, delivery *deliveryservice.Service) *Service {
	return &Service{notifiers: notifiers, cipher: cipher, delivery: delivery}
}

func (s *Service) List(ctx context.Context) ([]repo.Notifier, error) {
	notifiers, err := s.notifiers.List(ctx)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	return notifiers, nil
}

func (s *Service) Get(ctx context.Context, id string) (*repo.Notifier, error) {
	notifier, err := s.notifiers.Get(ctx, id)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	if notifier == nil {
		return nil, apperrors.NotFound("notifier_not_found", "That notifier does not exist.")
	}
	return notifier, nil
}

func (s *Service) Create(ctx context.Context, input Input) (*repo.Notifier, error) {
	validated, err := validate(input, nil)
	if err != nil {
		return nil, err
	}

	now := clock.NowStamp()
	notifier := repo.Notifier{
		ID:        uuid.Must(uuid.NewV7()).String(),
		Name:      validated.Name,
		Kind:      validated.Kind,
		URL:       validated.URL,
		Topic:     validated.Topic,
		Enabled:   validated.Enabled == nil || *validated.Enabled,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if validated.Token != nil && *validated.Token != "" {
		encrypted, err := s.cipher.Encrypt(*validated.Token)
		if err != nil {
			return nil, apperrors.Internal(err)
		}
		notifier.TokenEnc = encrypted
	}
	if err := s.notifiers.Create(ctx, notifier); err != nil {
		return nil, apperrors.Internal(err)
	}
	return s.Get(ctx, notifier.ID)
}

func (s *Service) Update(ctx context.Context, id string, input Input) (*repo.Notifier, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	validated, err := validate(input, existing)
	if err != nil {
		return nil, err
	}

	updated := *existing
	updated.Name = validated.Name
	updated.Kind = validated.Kind
	updated.URL = validated.URL
	updated.Topic = validated.Topic
	updated.UpdatedAt = clock.NowStamp()
	if validated.Enabled != nil {
		updated.Enabled = *validated.Enabled
	}

	switch {
	case validated.Token == nil:
	case *validated.Token == "":
		updated.TokenEnc = ""
	default:
		encrypted, err := s.cipher.Encrypt(*validated.Token)
		if err != nil {
			return nil, apperrors.Internal(err)
		}
		updated.TokenEnc = encrypted
	}

	if err := s.notifiers.Update(ctx, updated); err != nil {
		return nil, apperrors.Internal(err)
	}
	return s.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	if err := s.notifiers.Delete(ctx, id); err != nil {
		return apperrors.Internal(err)
	}
	return nil
}

// TestResult is the real answer from the far side, not a promise.
type TestResult struct {
	OK     bool   `json:"ok"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

func (s *Service) Test(ctx context.Context, id string) (TestResult, error) {
	notifier, err := s.Get(ctx, id)
	if err != nil {
		return TestResult{}, err
	}

	result, sendErr := s.delivery.SendTest(ctx, *notifier)
	detail := result.Body
	failure := ""
	if sendErr != nil {
		detail = sendErr.Error()
		failure = detail
	}
	if err := s.notifiers.UpdateLastError(ctx, notifier.ID, failure); err != nil {
		return TestResult{}, apperrors.Internal(err)
	}

	return TestResult{OK: sendErr == nil, Status: result.Status, Detail: detail}, nil
}

func validate(input Input, existing *repo.Notifier) (Input, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || len(input.Name) > 80 {
		return input, apperrors.BadRequest("invalid_name", "Give the notifier a name under 80 characters.")
	}

	input.Kind = strings.ToLower(strings.TrimSpace(input.Kind))
	if input.Kind == "" && existing != nil {
		input.Kind = existing.Kind
	}
	switch input.Kind {
	case "ntfy", "webhook":
	default:
		return input, apperrors.BadRequest("invalid_kind", "Choose ntfy or webhook.")
	}

	input.URL = strings.TrimSpace(input.URL)
	parsed, err := url.Parse(input.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return input, apperrors.BadRequest("invalid_url", "Enter an http or https URL.")
	}
	// ntfy also accepts a token as ?auth=, and the URL is stored in clear. The
	// token field is the encrypted path, so the URL refuses to smuggle one.
	if parsed.Query().Has("auth") {
		return input, apperrors.BadRequest("token_in_url",
			"Put the access token in the token field: it is encrypted at rest, a URL is not.")
	}

	input.Topic = strings.TrimSpace(input.Topic)
	if input.Kind == "ntfy" {
		if input.Topic == "" {
			return input, apperrors.BadRequest("missing_topic", "ntfy needs a topic.")
		}
		if strings.ContainsAny(input.Topic, "/ ") {
			return input, apperrors.BadRequest("invalid_topic", "A topic cannot contain spaces or slashes.")
		}
	} else {
		input.Topic = ""
	}

	return input, nil
}
