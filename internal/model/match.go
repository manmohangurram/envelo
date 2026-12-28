package model

import (
	"encoding/json"
	"strings"

	"github.com/mohan9182/envelo/internal/extract"
	"github.com/mohan9182/envelo/internal/repo"
)

// Match is one parser's verdict on one message on the wire. The document passes
// through exactly as stored, so what the notifier received can still be inspected.
type Match struct {
	ID            string            `json:"id"`
	ParserID      string            `json:"parserId"`
	ParserName    string            `json:"parserName"`
	MessageID     string            `json:"messageId"`
	TemplateID    string            `json:"templateId,omitempty"`
	Status        string            `json:"status"`
	Document      json.RawMessage   `json:"document,omitempty"`
	Tied          bool              `json:"tied"`
	TiedWith      []string          `json:"tiedWith"`
	Diagnostics   []extract.Failure `json:"diagnostics"`
	Attempts      int               `json:"attempts"`
	LastError     string            `json:"lastError,omitempty"`
	NextAttemptAt string            `json:"nextAttemptAt,omitempty"`
	DeliveredAt   string            `json:"deliveredAt,omitempty"`
	CreatedAt     string            `json:"createdAt"`
	MailboxID     string            `json:"mailboxId"`
	MailboxName   string            `json:"mailboxName"`
	Folder        string            `json:"folder"`
	Subject       string            `json:"subject"`
	From          string            `json:"from"`
	ReceivedAt    string            `json:"receivedAt"`
}

func MatchView(row repo.MatchRow) Match {
	return Match{
		ID:            row.ID,
		ParserID:      row.ParserID,
		ParserName:    row.ParserName,
		MessageID:     row.MessageID,
		TemplateID:    row.TemplateID,
		Status:        row.Status,
		Document:      documentOf(row.Document),
		Tied:          row.Tied,
		TiedWith:      stringsOf(row.TiedWith),
		Diagnostics:   diagnosticsOf(row.Diagnostics),
		Attempts:      row.Attempts,
		LastError:     row.LastError,
		NextAttemptAt: row.NextAttemptAt,
		DeliveredAt:   row.DeliveredAt,
		CreatedAt:     row.CreatedAt,
		MailboxID:     row.MailboxID,
		MailboxName:   row.MailboxName,
		Folder:        row.Folder,
		Subject:       row.Subject,
		From:          row.From,
		ReceivedAt:    row.ReceivedAt,
	}
}

func documentOf(raw string) json.RawMessage {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || !json.Valid([]byte(trimmed)) {
		return nil
	}
	return json.RawMessage(trimmed)
}

func stringsOf(raw string) []string {
	values := []string{}
	if strings.TrimSpace(raw) == "" {
		return values
	}
	if err := json.Unmarshal([]byte(raw), &values); err != nil || values == nil {
		return []string{}
	}
	return values
}

func diagnosticsOf(raw string) []extract.Failure {
	failures := []extract.Failure{}
	if strings.TrimSpace(raw) == "" {
		return failures
	}
	if err := json.Unmarshal([]byte(raw), &failures); err != nil || failures == nil {
		return []extract.Failure{}
	}
	return failures
}
