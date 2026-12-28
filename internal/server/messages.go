package server

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"

	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/mailparse"
	"github.com/mohan9182/envelo/internal/model"
	"github.com/mohan9182/envelo/internal/parserservice"
	"github.com/mohan9182/envelo/internal/repo"
)

func (s *Server) handlePollMailbox(w http.ResponseWriter, r *http.Request) {
	summary, err := s.deps.Poller.Poll(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}

	folders := make([]map[string]any, 0, len(summary.Folders))
	for _, folder := range summary.Folders {
		folders = append(folders, map[string]any{
			"folder": folder.Folder,
			"stored": folder.Stored,
			"reset":  folder.Reset,
			"error":  folder.Error,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"mailboxId": summary.MailboxID,
		"skipped":   summary.Skipped,
		"stored":    summary.Stored,
		"folders":   folders,
	})
}

func (s *Server) handleListMessages(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	params, err := parsePage(query)
	if err != nil {
		writeError(w, err)
		return
	}
	if parserID := strings.TrimSpace(query.Get("parser")); parserID != "" {
		s.listMessagesForParser(w, r, params, parserID)
		return
	}

	filter := repo.MessageFilter{
		MailboxID: query.Get("mailbox"),
		Query:     query.Get("q"),
		Limit:     params.Limit,
		Offset:    params.Offset,
		Cursor:    params.Cursor,
	}
	if params.Cursor != nil {
		filter.Limit = params.Limit + 1
	}

	messages, err := s.deps.Messages.List(r.Context(), filter)
	if err != nil {
		writeError(w, apperrors.Internal(err))
		return
	}
	total, err := s.deps.Messages.Count(r.Context(), filter)
	if err != nil {
		writeError(w, apperrors.Internal(err))
		return
	}
	s.writeMessagePage(w, messages, total, params)
}

func (s *Server) writeMessagePage(w http.ResponseWriter, messages []repo.Message, total int, params pageParams) {
	messages, next, prev := paginate(messages, params, total, func(message repo.Message) (string, string) {
		return message.ReceivedAt, message.ID
	})
	views := make([]model.Message, 0, len(messages))
	for _, message := range messages {
		views = append(views, model.MessageView(message))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"messages":   views,
		"total":      total,
		"limit":      params.Limit,
		"offset":     params.Offset,
		"nextCursor": next,
		"prevCursor": prev,
	})
}

// listMessagesForParser serves the teach picker: only stored envelopes in the
// parser's mailboxes that pass its conditions, paged like the unfiltered list.
func (s *Server) listMessagesForParser(w http.ResponseWriter, r *http.Request, params pageParams, parserID string) {
	ctx := r.Context()
	parser, err := s.deps.Parsers.Get(ctx, parserID)
	if err != nil {
		writeError(w, err)
		return
	}

	mailboxFilter := strings.TrimSpace(r.URL.Query().Get("mailbox"))
	query := r.URL.Query().Get("q")

	var matching []repo.Message
	for _, mailboxID := range parser.MailboxIDs {
		if mailboxFilter != "" && mailboxFilter != mailboxID {
			continue
		}
		stored, err := s.allMessages(ctx, repo.MessageFilter{MailboxID: mailboxID, Query: query})
		if err != nil {
			writeError(w, apperrors.Internal(err))
			return
		}
		for _, message := range stored {
			if parserservice.Matches(*parser, message) {
				matching = append(matching, message)
			}
		}
	}
	sort.SliceStable(matching, func(i, j int) bool {
		if matching[i].ReceivedAt != matching[j].ReceivedAt {
			return matching[i].ReceivedAt > matching[j].ReceivedAt
		}
		return matching[i].ID > matching[j].ID
	})

	s.writeMessagePage(w, windowMessages(matching, params), len(matching), params)
}

func (s *Server) allMessages(ctx context.Context, filter repo.MessageFilter) ([]repo.Message, error) {
	const pageSize = maxPageSize + 1
	filter.Limit = pageSize
	filter.Offset = 0
	filter.Cursor = nil

	var all []repo.Message
	for {
		page, err := s.deps.Messages.List(ctx, filter)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		if len(page) < pageSize {
			return all, nil
		}
		last := page[len(page)-1]
		filter.Cursor = &repo.Cursor{Key: last.ReceivedAt, ID: last.ID, Direction: repo.CursorNext}
	}
}

// windowMessages applies a cursor or offset window to rows already filtered in
// display order (received_at DESC, id DESC); paginate then derives the tokens.
func windowMessages(rows []repo.Message, params pageParams) []repo.Message {
	if params.Cursor == nil {
		if params.Offset >= len(rows) {
			return []repo.Message{}
		}
		rows = rows[params.Offset:]
		if len(rows) > params.Limit {
			rows = rows[:params.Limit]
		}
		return rows
	}

	key, id := params.Cursor.Key, params.Cursor.ID
	if params.Cursor.Direction == repo.CursorPrev {
		cut := 0
		for cut < len(rows) && newerThan(rows[cut], key, id) {
			cut++
		}
		return rows[:cut]
	}
	cut := 0
	for cut < len(rows) && !olderThan(rows[cut], key, id) {
		cut++
	}
	return rows[cut:]
}

func newerThan(message repo.Message, key, id string) bool {
	if message.ReceivedAt != key {
		return message.ReceivedAt > key
	}
	return message.ID > id
}

func olderThan(message repo.Message, key, id string) bool {
	if message.ReceivedAt != key {
		return message.ReceivedAt < key
	}
	return message.ID < id
}

func (s *Server) handleGetMessage(w http.ResponseWriter, r *http.Request) {
	message, err := s.deps.Messages.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, apperrors.Internal(err))
		return
	}
	if message == nil {
		writeError(w, apperrors.NotFound("message_not_found", "That message does not exist."))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": model.MessageView(*message)})
}

// handleMessageBody fetches the body live, refusing a message whose epoch no longer
// matches the folder because its UID would now point at another message.
func (s *Server) handleMessageBody(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	message, err := s.deps.Messages.Get(ctx, r.PathValue("id"))
	if err != nil {
		writeError(w, apperrors.Internal(err))
		return
	}
	if message == nil {
		writeError(w, apperrors.NotFound("message_not_found", "That message does not exist."))
		return
	}

	_, client, err := s.connectMessage(ctx, *message)
	if err != nil {
		writeError(w, err)
		return
	}
	defer client.Close()

	raw, err := client.Body(ctx, message.UID)
	if err != nil {
		writeError(w, apperrors.BadRequest("imap_body_failed", "Could not fetch the message: "+err.Error()))
		return
	}

	text, err := mailparse.Text(raw)
	if err != nil {
		writeError(w, apperrors.BadRequest("unreadable_body", "That message has no readable text part."))
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"body": text})
}

func intDefault(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

const (
	defaultPageSize = 50
	maxPageSize     = 200
)
