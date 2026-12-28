package server

import (
	"context"
	"net/http"

	"github.com/mohan9182/envelo/internal/model"
	"github.com/mohan9182/envelo/internal/notifierservice"
)

func (s *Server) handleListNotifiers(w http.ResponseWriter, r *http.Request) {
	notifiers, err := s.deps.Notifiers.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	views := make([]model.Notifier, 0, len(notifiers))
	for _, notifier := range notifiers {
		views = append(views, model.NotifierView(notifier))
	}
	writeJSON(w, http.StatusOK, map[string]any{"notifiers": views})
}

func (s *Server) handleCreateNotifier(w http.ResponseWriter, r *http.Request) {
	s.idempotent(w, r, func(ctx context.Context) (int, any, error) {
		var body model.NotifierInput
		if err := decodeBody(w, r, &body); err != nil {
			return 0, nil, err
		}

		notifier, err := s.deps.Notifiers.Create(ctx, notifierInput(body))
		if err != nil {
			return 0, nil, err
		}
		return http.StatusCreated, map[string]any{"notifier": model.NotifierView(*notifier)}, nil
	})
}

func (s *Server) handleGetNotifier(w http.ResponseWriter, r *http.Request) {
	notifier, err := s.deps.Notifiers.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notifier": model.NotifierView(*notifier)})
}

func (s *Server) handleUpdateNotifier(w http.ResponseWriter, r *http.Request) {
	var body model.NotifierInput
	if !decodeJSON(w, r, &body) {
		return
	}

	notifier, err := s.deps.Notifiers.Update(r.Context(), r.PathValue("id"), notifierInput(body))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notifier": model.NotifierView(*notifier)})
}

func (s *Server) handleDeleteNotifier(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Notifiers.Delete(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleTestNotifier reports the far side's real answer, including a failure.
func (s *Server) handleTestNotifier(w http.ResponseWriter, r *http.Request) {
	result, err := s.deps.Notifiers.Test(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": result})
}

func notifierInput(body model.NotifierInput) notifierservice.Input {
	return notifierservice.Input{
		Name:    body.Name,
		Kind:    body.Kind,
		URL:     body.URL,
		Topic:   body.Topic,
		Token:   body.Token,
		Enabled: body.Enabled,
	}
}
