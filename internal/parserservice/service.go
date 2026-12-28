// Package parserservice validates and saves parsers: the fields that fix a
// document's shape, the conditions that decide which mail is offered, and the
// templates that extract. It also owns the parser's state.
package parserservice

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/mohan9182/envelo/internal/clock"
	"github.com/mohan9182/envelo/internal/deliveryservice"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/extract"
	"github.com/mohan9182/envelo/internal/repo"
)

const (
	ModeAll = "ALL"
	ModeAny = "ANY"

	StateOK          = "OK"
	StateIncomplete  = "INCOMPLETE"
	StateNoTemplates = "NO_TEMPLATES"
)

var keyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type Service struct {
	parsers   repo.ParserRepo
	mailboxes repo.MailboxRepo
	notifiers repo.NotifierRepo
}

func New(parsers repo.ParserRepo, mailboxes repo.MailboxRepo, notifiers repo.NotifierRepo) *Service {
	return &Service{parsers: parsers, mailboxes: mailboxes, notifiers: notifiers}
}

type FieldInput struct {
	Key  string
	Type string // "string" (default) | "date"
}

type ConditionInput struct {
	Field    string
	Operator string
	Value    string
}

type TemplateInput struct {
	ID       string
	Name     string
	Segments []extract.Segment
}

type Input struct {
	Name            string
	Enabled         *bool
	NotifierID      string
	ConditionsMode  string
	MailboxIDs      []string
	Fields          []FieldInput
	Conditions      []ConditionInput
	Templates       []TemplateInput
	PayloadTemplate string
}

func (s *Service) List(ctx context.Context, filter repo.ParserFilter) ([]repo.Parser, error) {
	parsers, err := s.parsers.List(ctx, filter)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	return parsers, nil
}

func (s *Service) Count(ctx context.Context, filter repo.ParserFilter) (int, error) {
	total, err := s.parsers.Count(ctx, filter)
	if err != nil {
		return 0, apperrors.Internal(err)
	}
	return total, nil
}

func (s *Service) Get(ctx context.Context, id string) (*repo.Parser, error) {
	parser, err := s.parsers.Get(ctx, id)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	if parser == nil {
		return nil, apperrors.NotFound("parser_not_found", "That parser does not exist.")
	}
	return parser, nil
}

func (s *Service) Create(ctx context.Context, input Input) (*repo.Parser, error) {
	parser, err := s.build(ctx, nil, input, true)
	if err != nil {
		return nil, err
	}
	parser.ID = newID()
	parser.CreatedAt = clock.NowStamp()
	parser.UpdatedAt = parser.CreatedAt
	if err := s.parsers.Create(ctx, *parser); err != nil {
		return nil, apperrors.Internal(err)
	}
	return s.Get(ctx, parser.ID)
}

func (s *Service) Update(ctx context.Context, id string, input Input) (*repo.Parser, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	parser, err := s.build(ctx, existing, input, false)
	if err != nil {
		return nil, err
	}
	parser.ID = existing.ID
	parser.CreatedAt = existing.CreatedAt
	parser.UpdatedAt = clock.NowStamp()
	if err := s.parsers.Update(ctx, *parser); err != nil {
		return nil, apperrors.Internal(err)
	}
	return s.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	if err := s.parsers.Delete(ctx, id); err != nil {
		return apperrors.Internal(err)
	}
	return nil
}

// AddTemplate is the teach flow: one complete template appended to a parser.
func (s *Service) AddTemplate(ctx context.Context, parserID string, input TemplateInput) (*repo.Parser, error) {
	parser, err := s.Get(ctx, parserID)
	if err != nil {
		return nil, err
	}

	names := make(map[string]bool, len(parser.Templates))
	for _, template := range parser.Templates {
		names[template.Name] = true
	}

	template, err := buildTemplate(input, fieldKeys(parser.Fields), names)
	if err != nil {
		return nil, err
	}
	if !template.Complete {
		return nil, badRequest("incomplete_template",
			"The template does not map: "+strings.Join(missingKeys(template.Segments, fieldKeys(parser.Fields)), ", "))
	}

	parser.Templates = append(parser.Templates, template)
	parser.State = stateOf(parser.Templates)
	parser.UpdatedAt = clock.NowStamp()
	if err := s.parsers.Update(ctx, *parser); err != nil {
		return nil, apperrors.Internal(err)
	}
	return s.Get(ctx, parserID)
}

// UpdateTemplate refuses a template that does not map every declared field, as
// AddTemplate does, naming the missing ones.
func (s *Service) UpdateTemplate(ctx context.Context, parserID, templateID string, input TemplateInput) (*repo.Parser, error) {
	parser, err := s.Get(ctx, parserID)
	if err != nil {
		return nil, err
	}

	index := -1
	for i := range parser.Templates {
		if parser.Templates[i].ID == templateID {
			index = i
			break
		}
	}
	if index < 0 {
		return nil, apperrors.NotFound("template_not_found", "That template does not exist.")
	}

	keys := fieldKeys(parser.Fields)
	names := make(map[string]bool, len(parser.Templates))
	for i, template := range parser.Templates {
		if i != index {
			names[template.Name] = true
		}
	}

	template, err := buildTemplate(input, keys, names)
	if err != nil {
		return nil, err
	}
	if !template.Complete {
		return nil, badRequest("incomplete_template",
			"The template does not map: "+strings.Join(missingKeys(template.Segments, keys), ", "))
	}

	// The row id and its age are what a match points at; an edit keeps both.
	template.ID = templateID
	template.CreatedAt = parser.Templates[index].CreatedAt
	parser.Templates[index] = template

	parser.State = stateOf(parser.Templates)
	parser.UpdatedAt = clock.NowStamp()
	if err := s.parsers.Update(ctx, *parser); err != nil {
		return nil, apperrors.Internal(err)
	}
	return s.Get(ctx, parserID)
}

// DeleteTemplate resolves a tie: the operator keeps the template they trust.
func (s *Service) DeleteTemplate(ctx context.Context, parserID, templateID string) (*repo.Parser, error) {
	parser, err := s.Get(ctx, parserID)
	if err != nil {
		return nil, err
	}

	kept := make([]repo.ParserTemplate, 0, len(parser.Templates))
	found := false
	for _, template := range parser.Templates {
		if template.ID == templateID {
			found = true
			continue
		}
		kept = append(kept, template)
	}
	if !found {
		return nil, apperrors.NotFound("template_not_found", "That template does not exist.")
	}

	parser.Templates = kept
	parser.State = stateOf(kept)
	parser.UpdatedAt = clock.NowStamp()
	if err := s.parsers.Update(ctx, *parser); err != nil {
		return nil, apperrors.Internal(err)
	}
	return s.Get(ctx, parserID)
}

func (s *Service) build(ctx context.Context, existing *repo.Parser, input Input, creating bool) (*repo.Parser, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len(name) > 80 {
		return nil, badRequest("invalid_name", "Give the parser a name under 80 characters.")
	}

	mode := strings.ToUpper(strings.TrimSpace(input.ConditionsMode))
	if mode == "" {
		mode = ModeAll
	}
	if mode != ModeAll && mode != ModeAny {
		return nil, badRequest("invalid_mode", "Conditions combine as ALL or ANY.")
	}

	notifierID := strings.TrimSpace(input.NotifierID)
	if notifierID == "" {
		return nil, badRequest("missing_notifier", "Choose a notifier before saving.")
	}
	notifier, err := s.notifiers.Get(ctx, notifierID)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	if notifier == nil {
		return nil, badRequest("unknown_notifier", "That notifier does not exist.")
	}

	if len(input.MailboxIDs) == 0 {
		return nil, badRequest("missing_mailboxes", "Select at least one mailbox.")
	}
	known, err := s.mailboxIDs(ctx)
	if err != nil {
		return nil, err
	}
	for _, mailboxID := range input.MailboxIDs {
		if !known[mailboxID] {
			return nil, badRequest("unknown_mailbox", "One of the selected mailboxes does not exist.")
		}
	}

	conditions, err := buildConditions(input.Conditions)
	if err != nil {
		return nil, err
	}

	fields, err := buildFields(input.Fields)
	if err != nil {
		return nil, err
	}
	keys := fieldKeys(fields)

	names := make(map[string]bool, len(input.Templates))
	templates := make([]repo.ParserTemplate, 0, len(input.Templates))
	for _, templateInput := range input.Templates {
		template, err := buildTemplate(templateInput, keys, names)
		if err != nil {
			return nil, err
		}
		templates = append(templates, template)
	}

	payload := input.PayloadTemplate
	if strings.TrimSpace(payload) == "" {
		payload = defaultPayload(notifier.Kind)
	}
	if err := validatePayload(payload, keys); err != nil {
		return nil, err
	}

	enabled := true
	if creating {
		if input.Enabled != nil {
			enabled = *input.Enabled
		}
	} else if existing != nil {
		enabled = existing.Enabled
		if input.Enabled != nil {
			enabled = *input.Enabled
		}
	}

	return &repo.Parser{
		Name:            name,
		Enabled:         enabled,
		NotifierID:      notifierID,
		ConditionsMode:  mode,
		State:           stateOf(templates),
		PayloadTemplate: payload,
		MailboxIDs:      dedupe(input.MailboxIDs),
		Fields:          fields,
		Conditions:      conditions,
		Templates:       templates,
	}, nil
}

func (s *Service) mailboxIDs(ctx context.Context) (map[string]bool, error) {
	mailboxes, err := s.mailboxes.List(ctx)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	known := make(map[string]bool, len(mailboxes))
	for _, mailbox := range mailboxes {
		known[mailbox.ID] = true
	}
	return known, nil
}

func buildFields(inputs []FieldInput) ([]repo.ParserField, error) {
	fields := make([]repo.ParserField, 0, len(inputs))
	seen := make(map[string]bool, len(inputs))
	for _, input := range inputs {
		key := strings.TrimSpace(input.Key)
		if !keyPattern.MatchString(key) {
			return nil, badRequest("invalid_field_key",
				fmt.Sprintf("“%s” is not a valid key: use lowercase letters, digits and underscores.", key))
		}
		if seen[key] {
			return nil, badRequest("duplicate_field_key", fmt.Sprintf("“%s” is declared twice.", key))
		}
		seen[key] = true

		fieldType := strings.TrimSpace(input.Type)
		if fieldType == "" {
			fieldType = "string"
		}
		if fieldType != "string" && fieldType != "date" {
			return nil, badRequest("invalid_field_type",
				fmt.Sprintf("Field “%s”: type must be string or date.", key))
		}
		fields = append(fields, repo.ParserField{ID: newID(), Key: key, Type: fieldType})
	}
	return fields, nil
}

func buildConditions(inputs []ConditionInput) ([]repo.ParserCondition, error) {
	if len(inputs) == 0 {
		return nil, badRequest("missing_conditions", "Add at least one condition.")
	}

	conditions := make([]repo.ParserCondition, 0, len(inputs))
	for _, input := range inputs {
		field := strings.ToLower(strings.TrimSpace(input.Field))
		switch field {
		case "from", "to", "cc", "subject":
		default:
			return nil, badRequest("invalid_condition_field", "Conditions can be on from, to, cc or subject.")
		}

		operator := strings.TrimSpace(input.Operator)
		switch operator {
		case "equals", "contains", "startsWith", "endsWith", "matches":
		default:
			return nil, badRequest("invalid_operator", "Unknown condition operator.")
		}

		value := strings.TrimSpace(input.Value)
		if value == "" {
			return nil, badRequest("empty_condition_value", "A condition needs a value.")
		}
		if operator == "matches" {
			if _, err := regexp.Compile(value); err != nil {
				return nil, badRequest("invalid_regex", "That is not a valid regular expression.")
			}
		}

		conditions = append(conditions, repo.ParserCondition{
			ID: newID(), Field: field, Operator: operator, Value: value,
		})
	}
	return conditions, nil
}

func buildTemplate(input TemplateInput, keys []string, names map[string]bool) (repo.ParserTemplate, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len(name) > 80 {
		return repo.ParserTemplate{}, badRequest("invalid_template_name", "Give the template a name under 80 characters.")
	}
	if names[name] {
		return repo.ParserTemplate{}, badRequest("duplicate_template_name",
			fmt.Sprintf("A template called “%s” already exists.", name))
	}
	names[name] = true

	if len(input.Segments) == 0 {
		return repo.ParserTemplate{}, badRequest("empty_template", "A template needs at least one field.")
	}

	declared := make(map[string]bool, len(keys))
	for _, key := range keys {
		declared[key] = true
	}

	mapped := make(map[string]bool, len(keys))
	for _, segment := range input.Segments {
		switch segment.Kind {
		case extract.KindText:
			if strings.TrimSpace(segment.Value) == "" {
				return repo.ParserTemplate{}, badRequest("empty_anchor", "A template contains an empty anchor.")
			}
		case extract.KindSlot:
			if !declared[segment.Field] {
				return repo.ParserTemplate{}, badRequest("unknown_field",
					fmt.Sprintf("The template maps “%s”, which is not a declared field.", segment.Field))
			}
			if mapped[segment.Field] {
				return repo.ParserTemplate{}, badRequest("duplicate_field",
					fmt.Sprintf("The template maps “%s” twice.", segment.Field))
			}
			mapped[segment.Field] = true
		default:
			return repo.ParserTemplate{}, badRequest("invalid_segment", "A template contains an unknown segment.")
		}
	}

	segments, err := json.Marshal(input.Segments)
	if err != nil {
		return repo.ParserTemplate{}, apperrors.Internal(err)
	}

	complete := true
	for _, key := range keys {
		if !mapped[key] {
			complete = false
			break
		}
	}

	id := input.ID
	if id == "" {
		id = newID()
	}

	return repo.ParserTemplate{
		ID:        id,
		Name:      name,
		Segments:  string(segments),
		Complete:  complete,
		CreatedAt: clock.NowStamp(),
	}, nil
}

// stateOf is the parser's health: NO_TEMPLATES has nothing to run, INCOMPLETE has a
// template that no longer maps every field, usually after a field was added. It is
// skipped until fixed.
func stateOf(templates []repo.ParserTemplate) string {
	if len(templates) == 0 {
		return StateNoTemplates
	}
	for _, template := range templates {
		if !template.Complete {
			return StateIncomplete
		}
	}
	return StateOK
}

func validatePayload(payload string, keys []string) error {
	if strings.TrimSpace(payload) == "" {
		return badRequest("empty_payload", "A payload cannot be empty.")
	}
	// The renderer owns the placeholder vocabulary, which keeps "accepted at save" and
	// "renderable at send" the same set.
	if err := deliveryservice.ValidatePayload(payload, keys); err != nil {
		return badRequest("unknown_placeholder", err.Error())
	}
	return nil
}

func defaultPayload(kind string) string {
	if kind == "ntfy" {
		return `{
  "title": "{{parser.name}}",
  "message": "{{message.subject}}",
  "priority": 3,
  "tags": ["email"]
}`
	}
	return `{
  "parser": { "id": "{{parser.id}}", "name": "{{parser.name}}" },
  "message": {
    "id": "{{message.id}}",
    "messageId": "{{message.messageId}}",
    "from": "{{message.from}}",
    "to": "{{message.to}}",
    "cc": "{{message.cc}}",
    "subject": "{{message.subject}}",
    "receivedAt": "{{message.receivedAt}}"
  },
  "data": {{data}}
}`
}

func missingKeys(segmentsJSON string, keys []string) []string {
	var segments []extract.Segment
	_ = json.Unmarshal([]byte(segmentsJSON), &segments)

	mapped := make(map[string]bool, len(segments))
	for _, segment := range segments {
		if segment.Kind == extract.KindSlot {
			mapped[segment.Field] = true
		}
	}

	var missing []string
	for _, key := range keys {
		if !mapped[key] {
			missing = append(missing, key)
		}
	}
	return missing
}

func fieldKeys(fields []repo.ParserField) []string {
	keys := make([]string, len(fields))
	for i, field := range fields {
		keys[i] = field.Key
	}
	return keys
}

func dedupe(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func badRequest(code, message string) *apperrors.Error {
	return apperrors.BadRequest(code, message)
}

func newID() string {
	return uuid.Must(uuid.NewV7()).String()
}
