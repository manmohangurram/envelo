// Package evaluatorservice applies parsers to stored messages: conditions on the
// envelope, then the body, then the templates. It writes one match per parser
// per message and never drops a failure.
package evaluatorservice

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/mohan9182/envelo/internal/clock"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/extract"
	"github.com/mohan9182/envelo/internal/mailparse"
	"github.com/mohan9182/envelo/internal/parserservice"
	"github.com/mohan9182/envelo/internal/repo"
)

const (
	StatusPendingDelivery  = "PENDING_DELIVERY"
	StatusFailedExtraction = "FAILED_EXTRACTION"
)

// listAllParsers walks the cursor so a loud mailbox never silently stops
// evaluating parsers on page two.
func (s *Service) listAllParsers(ctx context.Context) ([]repo.Parser, error) {
	const pageSize = 201
	filter := repo.ParserFilter{Limit: pageSize}
	var all []repo.Parser
	for {
		page, err := s.parsers.List(ctx, filter)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		if len(page) < pageSize {
			return all, nil
		}
		last := page[len(page)-1]
		filter.Cursor = &repo.Cursor{Key: last.Name, ID: last.ID, Direction: repo.CursorNext}
	}
}

// FetchBody returns the raw message, at most once per message and only after a
// parser's conditions have passed. It is an alias so the poller can declare its own
// copy of the same signature and satisfy both.
type FetchBody = func(ctx context.Context) ([]byte, error)

type Service struct {
	parsers repo.ParserRepo
	matches repo.MatchRepo
}

func New(parsers repo.ParserRepo, matches repo.MatchRepo) *Service {
	return &Service{parsers: parsers, matches: matches}
}

// HandleMessage evaluates every enabled parser that watches this mailbox.
func (s *Service) HandleMessage(ctx context.Context, mailbox *repo.Mailbox, message repo.Message, fetch FetchBody) error {
	parsers, err := s.listAllParsers(ctx)
	if err != nil {
		return apperrors.Internal(err)
	}

	// The body is shared by every parser that qualifies and fetched at most once.
	var body string
	var bodyErr error
	loaded := false
	loadBody := func() (string, error) {
		if loaded {
			return body, bodyErr
		}
		loaded = true
		raw, err := fetch(ctx)
		if err != nil {
			bodyErr = fmt.Errorf("the body could not be fetched: %w", err)
			return "", bodyErr
		}
		text, err := mailparse.Text(raw)
		if err != nil {
			bodyErr = fmt.Errorf("the message has no readable text: %w", err)
			return "", bodyErr
		}
		body = text
		return body, nil
	}

	for i := range parsers {
		parser := parsers[i]
		if !parser.Enabled || parser.State == parserservice.StateNoTemplates {
			continue
		}
		if !watches(parser, mailbox.ID) {
			continue
		}
		if !parserservice.Matches(parser, message) {
			continue
		}

		text, err := loadBody()
		if err != nil {
			if err := s.store(ctx, parser, message, repo.Match{
				Status:      StatusFailedExtraction,
				Diagnostics: marshal([]extract.Failure{{Reason: err.Error()}}),
			}); err != nil {
				return err
			}
			continue
		}

		if err := s.store(ctx, parser, message, outcomeOf(parser, text)); err != nil {
			// The caller keeps the message pending, so the next poll retries instead of
			// losing a match that should have been recorded.
			return err
		}
	}
	return nil
}

// Preview runs the same engine without writing anything. A draft template, when
// given, is tried before the saved ones so the teach flow can show what the
// operator is still building.
func (s *Service) Preview(ctx context.Context, parser *repo.Parser, message repo.Message, draft *extract.Template, fetch FetchBody) (Preview, error) {
	preview := Preview{ConditionsPassed: parserservice.Matches(*parser, message), Failures: []extract.Failure{}}
	if !preview.ConditionsPassed {
		return preview, nil
	}

	raw, err := fetch(ctx)
	if err != nil {
		return preview, apperrors.BadRequest("body_unavailable", "The message body could not be fetched: "+err.Error())
	}
	text, err := mailparse.Text(raw)
	if err != nil {
		return preview, apperrors.BadRequest("unreadable_body", "That message has no readable text part.")
	}

	templates, fields := templatesOf(*parser)
	if draft != nil {
		templates = append([]extract.Template{*draft}, templates...)
	}
	result, evalErr := extract.Evaluate(templates, fields, text)
	preview.Failures = append(preview.Failures, result.Failures...)
	if evalErr != nil {
		return preview, nil
	}

	preview.Document = result.Document
	preview.TemplateID = result.Template.ID
	preview.TemplateName = result.Template.Name
	preview.TiedWith = result.TiedWith
	preview.Draft = draft != nil && result.Template.ID == draft.ID
	return preview, nil
}

type Preview struct {
	ConditionsPassed bool              `json:"conditionsPassed"`
	Document         map[string]string `json:"document,omitempty"`
	TemplateID       string            `json:"templateId,omitempty"`
	TemplateName     string            `json:"templateName,omitempty"`
	TiedWith         []string          `json:"tiedWith,omitempty"`
	Failures         []extract.Failure `json:"failures"`
	Draft            bool              `json:"draft"`
}

func (s *Service) store(ctx context.Context, parser repo.Parser, message repo.Message, match repo.Match) error {
	match.ID = uuid.Must(uuid.NewV7()).String()
	match.ParserID = parser.ID
	match.MessageID = message.ID
	match.CreatedAt = clock.NowStamp()
	if match.TiedWith == "" || match.TiedWith == "null" {
		match.TiedWith = "[]"
	}
	if match.Diagnostics == "" || match.Diagnostics == "null" {
		match.Diagnostics = "[]"
	}

	inserted, err := s.matches.Insert(ctx, match)
	if err != nil {
		slog.Error("storing match", "parser", parser.ID, "message", message.ID, "err", err)
		return err
	}
	if !inserted {
		slog.Debug("match already recorded", "parser", parser.ID, "message", message.ID)
		return nil
	}
	if match.Status == StatusFailedExtraction {
		slog.Info("extraction failed", "parser", parser.Name, "message", message.ID)
	}
	return nil
}

func outcomeOf(parser repo.Parser, body string) repo.Match {
	templates, fields := templatesOf(parser)
	result, err := extract.Evaluate(templates, fields, body)
	if err != nil {
		return repo.Match{Status: StatusFailedExtraction, Diagnostics: marshal(result.Failures)}
	}
	tiedWith := result.TiedWith
	if tiedWith == nil {
		tiedWith = []string{}
	}
	return repo.Match{
		Status:     StatusPendingDelivery,
		TemplateID: result.Template.ID,
		Document:   marshal(result.Document),
		Tied:       len(tiedWith) > 0,
		TiedWith:   marshal(tiedWith),
	}
}

func templatesOf(parser repo.Parser) ([]extract.Template, []extract.Field) {
	fields := make([]extract.Field, 0, len(parser.Fields))
	for _, field := range parser.Fields {
		fields = append(fields, extract.Field{Key: field.Key, Type: field.Type})
	}

	templates := make([]extract.Template, 0, len(parser.Templates))
	for _, stored := range parser.Templates {
		if !stored.Complete {
			continue
		}
		var segments []extract.Segment
		if err := json.Unmarshal([]byte(stored.Segments), &segments); err != nil {
			slog.Error("decoding template segments", "template", stored.ID, "err", err)
			continue
		}
		templates = append(templates, extract.Template{
			ID: stored.ID, Name: stored.Name, Segments: segments,
		})
	}
	return templates, fields
}

func watches(parser repo.Parser, mailboxID string) bool {
	for _, id := range parser.MailboxIDs {
		if id == mailboxID {
			return true
		}
	}
	return false
}

func marshal(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}
