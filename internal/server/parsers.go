package server

import (
	"context"
	"net/http"

	"github.com/mohan9182/envelo/internal/model"
	"github.com/mohan9182/envelo/internal/parserservice"
	"github.com/mohan9182/envelo/internal/repo"
)

func (s *Server) handleListParsers(w http.ResponseWriter, r *http.Request) {
	params, err := parsePage(r.URL.Query())
	if err != nil {
		writeError(w, err)
		return
	}
	filter := repo.ParserFilter{Limit: params.Limit, Offset: params.Offset, Cursor: params.Cursor}
	if params.Cursor != nil {
		filter.Limit = params.Limit + 1
	}

	parsers, err := s.deps.Parsers.List(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}
	total, err := s.deps.Parsers.Count(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}

	parsers, next, prev := paginate(parsers, params, total, func(parser repo.Parser) (string, string) {
		return parser.Name, parser.ID
	})
	views := make([]model.Parser, 0, len(parsers))
	for _, parser := range parsers {
		views = append(views, model.ParserView(parser))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"parsers":    views,
		"total":      total,
		"limit":      params.Limit,
		"offset":     params.Offset,
		"nextCursor": next,
		"prevCursor": prev,
	})
}

func (s *Server) handleCreateParser(w http.ResponseWriter, r *http.Request) {
	s.idempotent(w, r, func(ctx context.Context) (int, any, error) {
		var body model.ParserInput
		if err := decodeBody(w, r, &body); err != nil {
			return 0, nil, err
		}

		parser, err := s.deps.Parsers.Create(ctx, parserInput(body))
		if err != nil {
			return 0, nil, err
		}
		s.requestBackfill(parser)
		return http.StatusCreated, map[string]any{"parser": model.ParserView(*parser)}, nil
	})
}

func (s *Server) handleGetParser(w http.ResponseWriter, r *http.Request) {
	parser, err := s.deps.Parsers.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"parser": model.ParserView(*parser)})
}

func (s *Server) handleUpdateParser(w http.ResponseWriter, r *http.Request) {
	var body model.ParserInput
	if !decodeJSON(w, r, &body) {
		return
	}

	parser, err := s.deps.Parsers.Update(r.Context(), r.PathValue("id"), parserInput(body))
	if err != nil {
		writeError(w, err)
		return
	}
	s.requestBackfill(parser)
	writeJSON(w, http.StatusOK, map[string]any{"parser": model.ParserView(*parser)})
}

func (s *Server) handleDeleteParser(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Parsers.Delete(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleAddTemplate is the teach flow: one complete template appended. It takes an
// Idempotency-Key because a double-click would teach the same template twice and tie
// on every match.
func (s *Server) handleAddTemplate(w http.ResponseWriter, r *http.Request) {
	s.idempotent(w, r, func(ctx context.Context) (int, any, error) {
		var body model.ParserTemplateInput
		if err := decodeBody(w, r, &body); err != nil {
			return 0, nil, err
		}

		parser, err := s.deps.Parsers.AddTemplate(ctx, r.PathValue("id"), parserservice.TemplateInput{
			ID:       body.ID,
			Name:     body.Name,
			Segments: body.Segments,
		})
		if err != nil {
			return 0, nil, err
		}
		s.requestBackfill(parser)
		return http.StatusCreated, map[string]any{"parser": model.ParserView(*parser)}, nil
	})
}

func (s *Server) handleUpdateTemplate(w http.ResponseWriter, r *http.Request) {
	var body model.ParserTemplateInput
	if !decodeJSON(w, r, &body) {
		return
	}

	parser, err := s.deps.Parsers.UpdateTemplate(r.Context(), r.PathValue("id"), r.PathValue("tid"),
		parserservice.TemplateInput{Name: body.Name, Segments: body.Segments})
	if err != nil {
		writeError(w, err)
		return
	}
	s.requestBackfill(parser)
	writeJSON(w, http.StatusOK, map[string]any{"parser": model.ParserView(*parser)})
}

func (s *Server) handleDeleteTemplate(w http.ResponseWriter, r *http.Request) {
	parser, err := s.deps.Parsers.DeleteTemplate(r.Context(), r.PathValue("id"), r.PathValue("tid"))
	if err != nil {
		writeError(w, err)
		return
	}
	s.requestBackfill(parser)
	writeJSON(w, http.StatusOK, map[string]any{"parser": model.ParserView(*parser)})
}

// requestBackfill re-runs the stored envelopes after a parser change, so a parser
// taught today still sees the mail that arrived before it.
func (s *Server) requestBackfill(parser *repo.Parser) {
	if parser == nil || s.deps.Poller == nil {
		return
	}
	if !parser.Enabled || parser.State != parserservice.StateOK {
		return
	}
	s.deps.Poller.RequestBackfill(parser.MailboxIDs)
}

func parserInput(body model.ParserInput) parserservice.Input {
	fields := make([]parserservice.FieldInput, 0, len(body.Fields))
	for _, field := range body.Fields {
		fields = append(fields, parserservice.FieldInput{Key: field.Key, Type: field.Type})
	}

	conditions := make([]parserservice.ConditionInput, 0, len(body.Conditions))
	for _, condition := range body.Conditions {
		conditions = append(conditions, parserservice.ConditionInput{
			Field: condition.Field, Operator: condition.Operator, Value: condition.Value,
		})
	}

	templates := make([]parserservice.TemplateInput, 0, len(body.Templates))
	for _, template := range body.Templates {
		templates = append(templates, parserservice.TemplateInput{
			ID: template.ID, Name: template.Name, Segments: template.Segments,
		})
	}

	return parserservice.Input{
		Name:            body.Name,
		Enabled:         body.Enabled,
		NotifierID:      body.NotifierID,
		ConditionsMode:  body.ConditionsMode,
		MailboxIDs:      body.MailboxIDs,
		Fields:          fields,
		Conditions:      conditions,
		Templates:       templates,
		PayloadTemplate: body.PayloadTemplate,
	}
}
