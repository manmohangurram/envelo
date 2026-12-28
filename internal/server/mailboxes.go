package server

import (
	"context"
	"net/http"

	"github.com/mohan9182/envelo/internal/mailboxservice"
	"github.com/mohan9182/envelo/internal/model"
)

func (s *Server) handleListMailboxes(w http.ResponseWriter, r *http.Request) {
	mailboxes, err := s.deps.Mailboxes.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	views := make([]model.Mailbox, 0, len(mailboxes))
	for _, mailbox := range mailboxes {
		views = append(views, model.MailboxView(mailbox))
	}
	writeJSON(w, http.StatusOK, map[string]any{"mailboxes": views})
}

func (s *Server) handleCreateMailbox(w http.ResponseWriter, r *http.Request) {
	s.idempotent(w, r, func(ctx context.Context) (int, any, error) {
		var body model.MailboxInput
		if err := decodeBody(w, r, &body); err != nil {
			return 0, nil, err
		}

		mailbox, err := s.deps.Mailboxes.Create(ctx, mailboxesInput(body))
		if err != nil {
			return 0, nil, err
		}
		return http.StatusCreated, map[string]any{"mailbox": model.MailboxView(*mailbox)}, nil
	})
}

func (s *Server) handleGetMailbox(w http.ResponseWriter, r *http.Request) {
	mailbox, err := s.deps.Mailboxes.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mailbox": model.MailboxView(*mailbox)})
}

func (s *Server) handleUpdateMailbox(w http.ResponseWriter, r *http.Request) {
	var body model.MailboxInput
	if !decodeJSON(w, r, &body) {
		return
	}

	mailbox, err := s.deps.Mailboxes.Update(r.Context(), r.PathValue("id"), mailboxesInput(body))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mailbox": model.MailboxView(*mailbox)})
}

func (s *Server) handleDeleteMailbox(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Mailboxes.Delete(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleTestMailbox(w http.ResponseWriter, r *http.Request) {
	folders, err := s.deps.Mailboxes.Test(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"folders": model.FolderViews(folders)})
}

func mailboxesInput(body model.MailboxInput) mailboxservice.Input {
	return mailboxservice.Input{
		Label:           body.Label,
		Host:            body.Host,
		Port:            body.Port,
		TLS:             body.TLS,
		Username:        body.Username,
		Password:        body.Password,
		Folders:         body.Folders,
		PollIntervalSec: body.PollIntervalSec,
		Enabled:         body.Enabled,
	}
}
