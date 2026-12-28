package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/mohan9182/envelo/internal/deliveryservice"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/extract"
	"github.com/mohan9182/envelo/internal/imap"
	"github.com/mohan9182/envelo/internal/repo"
)

type previewInput struct {
	MessageID string `json:"messageId"`
	// Draft is the template being taught: not saved, so it is evaluated first
	// and marked as such in the answer.
	Draft *struct {
		Name     string            `json:"name"`
		Segments []extract.Segment `json:"segments"`
	} `json:"draft,omitempty"`
}

// handlePreview runs the real engine over one stored message and writes nothing; it is
// what makes the teach screen honest.
// draftOf turns the taught-but-unsaved template into one the engine can run. Its
// fixed id is what lets the answer say whether the draft produced the document.
func draftOf(input previewInput) *extract.Template {
	if input.Draft == nil || len(input.Draft.Segments) == 0 {
		return nil
	}
	name := input.Draft.Name
	if strings.TrimSpace(name) == "" {
		name = "draft"
	}
	return &extract.Template{ID: "draft", Name: name, Segments: input.Draft.Segments}
}

func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var body previewInput
	if !decodeJSON(w, r, &body) {
		return
	}
	if strings.TrimSpace(body.MessageID) == "" {
		writeError(w, apperrors.BadRequest("missing_message", "Choose a message to preview against."))
		return
	}

	parser, err := s.deps.Parsers.Get(ctx, r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	message, err := s.deps.Messages.Get(ctx, body.MessageID)
	if err != nil {
		writeError(w, apperrors.Internal(err))
		return
	}
	if message == nil {
		writeError(w, apperrors.NotFound("message_not_found", "That message does not exist."))
		return
	}

	mailbox, err := s.deps.Mailboxes.Get(ctx, message.MailboxID)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := s.checkEpoch(ctx, *message); err != nil {
		writeError(w, err)
		return
	}

	// The body is opened on demand: a preview whose conditions already fail needs no
	// IMAP connection at all.
	var client imap.Client
	defer func() {
		if client != nil {
			client.Close()
		}
	}()

	fetch := func(ctx context.Context) ([]byte, error) {
		if client == nil {
			opened, err := s.openMessage(ctx, *message)
			if err != nil {
				return nil, err
			}
			client = opened
		}
		return client.Body(ctx, message.UID)
	}

	preview, err := s.deps.Evaluator.Preview(ctx, parser, *message, draftOf(body), fetch)
	if err != nil {
		writeError(w, err)
		return
	}

	response := map[string]any{
		"conditionsPassed": preview.ConditionsPassed,
		"failures":         preview.Failures,
		"tiedWith":         preview.TiedWith,
		"templateId":       preview.TemplateID,
		"templateName":     preview.TemplateName,
		"document":         preview.Document,
		"draft":            preview.Draft,
	}
	if preview.Document != nil {
		if rendered, err := deliveryservice.Render(parser.PayloadTemplate, deliveryservice.Context{
			ParserID:    parser.ID,
			ParserName:  parser.Name,
			MessageID:   message.ID,
			MessageMail: message.MessageID,
			From:        message.From,
			To:          message.To,
			Cc:          message.Cc,
			Subject:     message.Subject,
			SentAt:      message.SentAt,
			ReceivedAt:  message.ReceivedAt,
			Mailbox:     mailbox.Label,
			Folder:      message.Folder,
			UID:         message.UID,
			Data:        preview.Document,
		}); err == nil {
			response["payload"] = json.RawMessage(rendered)
		} else {
			response["payloadError"] = err.Error()
		}
	}
	writeJSON(w, http.StatusOK, response)
}

// connectMessage opens the mailbox and selects the message's folder, refusing a
// message from an older UID epoch because its UID now points elsewhere. The caller
// owns the client.
func (s *Server) connectMessage(ctx context.Context, message repo.Message) (*repo.Mailbox, imap.Client, error) {
	mailbox, err := s.deps.Mailboxes.Get(ctx, message.MailboxID)
	if err != nil {
		return nil, nil, err
	}
	client, err := s.openMessage(ctx, message)
	if err != nil {
		return nil, nil, err
	}
	return mailbox, client, nil
}

func (s *Server) openMessage(ctx context.Context, message repo.Message) (imap.Client, error) {
	if err := s.checkEpoch(ctx, message); err != nil {
		return nil, err
	}

	mailbox, err := s.deps.Mailboxes.Get(ctx, message.MailboxID)
	if err != nil {
		return nil, err
	}
	client, err := s.deps.Mailboxes.Connect(ctx, mailbox)
	if err != nil {
		return nil, err
	}
	if _, err := client.Select(ctx, message.Folder); err != nil {
		client.Close()
		return nil, apperrors.BadRequest("imap_select_failed", "Could not open the folder: "+err.Error())
	}
	return client, nil
}

// checkEpoch is why a stale message never gets a body: its UID would now point at a
// different message.
func (s *Server) checkEpoch(ctx context.Context, message repo.Message) error {
	state, err := s.deps.Folders.Get(ctx, message.MailboxID, message.Folder)
	if err != nil {
		return apperrors.Internal(err)
	}
	if state == nil || state.CursorUIDValidity != message.UIDValidity {
		return apperrors.Conflict("mailbox_epoch_changed",
			"That message belongs to an older UID epoch, so its UID no longer points at it.")
	}
	return nil
}
