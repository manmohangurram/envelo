package server

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mohan9182/envelo/internal/imap"
	"github.com/mohan9182/envelo/internal/repo"
)

const plainMessage = `From: alerts@idfcfirstbank.com
To: me@example.com
Subject: Transaction alert
Date: Sun, 29 Nov 2026 11:14:00 +0530
MIME-Version: 1.0
Content-Type: text/plain; charset="utf-8"

INR 569.00 was spent using your IDFC FIRST Bank Credit Card ending XX2483.
`

func seedOnePoll(t *testing.T, h *harness) string {
	t.Helper()

	res, body := h.do(t, http.MethodPost, "/api/mailboxes", mailboxBody())
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d (%v)", res.StatusCode, body)
	}
	created, _ := body["mailbox"].(map[string]any)
	mailboxID, _ := created["id"].(string)

	h.fake.Envelopes = []imap.Envelope{{
		UID:       5,
		MessageID: "abc@idfc",
		From:      "alerts@idfcfirstbank.com",
		To:        "me@example.com",
		Subject:   "Transaction alert",
		Date:      time.Date(2026, 11, 29, 11, 14, 0, 0, time.UTC),
	}}
	h.fake.Selection = imap.Selected{UIDValidity: 3, NumMessages: 1, UIDNext: 6}
	h.fake.Bodies[5] = []byte(plainMessage)

	res, body = h.do(t, http.MethodPost, "/api/mailboxes/"+mailboxID+"/poll", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("poll status = %d (%v)", res.StatusCode, body)
	}
	if stored, _ := body["stored"].(float64); stored != 1 {
		t.Fatalf("stored = %v, want 1", body["stored"])
	}

	return mailboxID
}

func TestPollStoresEnvelopesThenTheApiListsThem(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	seedOnePoll(t, h)

	res, body := h.do(t, http.MethodGet, "/api/messages", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d (%v)", res.StatusCode, body)
	}
	if total, _ := body["total"].(float64); total != 1 {
		t.Fatalf("total = %v", body["total"])
	}

	messages, _ := body["messages"].([]any)
	if len(messages) != 1 {
		t.Fatalf("messages = %v", body["messages"])
	}
	message, _ := messages[0].(map[string]any)
	if message["subject"] != "Transaction alert" {
		t.Fatalf("subject = %v", message["subject"])
	}
	if _, leaked := message["body"]; leaked {
		t.Fatal("the list returned a body")
	}

	_, body = h.do(t, http.MethodGet, "/api/messages?q=idfc", nil)
	if total, _ := body["total"].(float64); total != 1 {
		t.Fatalf("search total = %v", body["total"])
	}
	_, body = h.do(t, http.MethodGet, "/api/messages?q=nothing-matches", nil)
	if total, _ := body["total"].(float64); total != 0 {
		t.Fatalf("search total = %v", body["total"])
	}
}

func TestBodyIsFetchedLiveAndNormalized(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	seedOnePoll(t, h)

	_, body := h.do(t, http.MethodGet, "/api/messages", nil)
	messages, _ := body["messages"].([]any)
	message, _ := messages[0].(map[string]any)
	id, _ := message["id"].(string)

	res, body := h.do(t, http.MethodGet, "/api/messages/"+id+"/body", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("body status = %d (%v)", res.StatusCode, body)
	}
	text, _ := body["body"].(string)
	if !strings.Contains(text, "INR 569.00 was spent") {
		t.Fatalf("body = %q", text)
	}
	if h.fake.BodyFetches[5] != 1 {
		t.Fatalf("the body was fetched %d times", h.fake.BodyFetches[5])
	}
}

func TestParserFilterReturnsOnlyMessagesThatPassItsConditions(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	notifierID := seedNotifier(t, h)

	h.fake.Envelopes = []imap.Envelope{
		{
			UID: 5, MessageID: "a@idfc", From: "alerts@idfcfirstbank.com",
			To: "me@example.com", Subject: "First spend",
			Date: time.Date(2026, 11, 29, 11, 0, 0, 0, time.UTC),
		},
		{
			UID: 6, MessageID: "b@idfc", From: "alerts@idfcfirstbank.com",
			To: "me@example.com", Subject: "Second spend",
			Date: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC),
		},
		{
			UID: 7, MessageID: "c@hdfc", From: "alerts@hdfcbank.com",
			To: "me@example.com", Subject: "HDFC alert",
			Date: time.Date(2026, 11, 29, 13, 0, 0, 0, time.UTC),
		},
	}
	h.fake.Selection = imap.Selected{UIDValidity: 3, NumMessages: 3, UIDNext: 8}
	res, body := h.do(t, http.MethodPost, "/api/mailboxes/"+mailboxID+"/poll", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("poll status = %d (%v)", res.StatusCode, body)
	}

	res, body = h.do(t, http.MethodPost, "/api/parsers", parserBody(mailboxID, notifierID))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create parser status = %d (%v)", res.StatusCode, body)
	}
	parser, _ := body["parser"].(map[string]any)
	parserID, _ := parser["id"].(string)

	_, body = h.do(t, http.MethodGet, "/api/messages?parser="+parserID, nil)
	if total, _ := body["total"].(float64); total != 2 {
		t.Fatalf("total = %v, want 2 (%v)", total, body)
	}
	messages, _ := body["messages"].([]any)
	if len(messages) != 2 {
		t.Fatalf("messages = %v", body["messages"])
	}
	first, _ := messages[0].(map[string]any)
	second, _ := messages[1].(map[string]any)
	if first["subject"] != "Second spend" || second["subject"] != "First spend" {
		t.Fatalf("order = %v, %v", first["subject"], second["subject"])
	}

	_, body = h.do(t, http.MethodGet, "/api/messages?parser="+parserID+"&limit=1", nil)
	if total, _ := body["total"].(float64); total != 2 {
		t.Fatalf("page total = %v, want 2", total)
	}
	next, _ := body["nextCursor"].(string)
	if next == "" {
		t.Fatalf("nextCursor missing: %v", body)
	}

	_, body = h.do(t, http.MethodGet, "/api/messages?parser="+parserID+"&limit=1&cursor="+next, nil)
	messages, _ = body["messages"].([]any)
	if len(messages) != 1 {
		t.Fatalf("second page = %v", body["messages"])
	}
	page, _ := messages[0].(map[string]any)
	if page["subject"] != "First spend" {
		t.Fatalf("second page subject = %v", page["subject"])
	}
	prev, _ := body["prevCursor"].(string)
	if prev == "" {
		t.Fatalf("prevCursor missing: %v", body)
	}
	_, body = h.do(t, http.MethodGet, "/api/messages?parser="+parserID+"&limit=1&cursor="+prev, nil)
	messages, _ = body["messages"].([]any)
	if len(messages) != 1 {
		t.Fatalf("back page = %v", body["messages"])
	}
	page, _ = messages[0].(map[string]any)
	if page["subject"] != "Second spend" {
		t.Fatalf("back page subject = %v", page["subject"])
	}

	res, body = h.do(t, http.MethodGet, "/api/messages?parser=missing", nil)
	if res.StatusCode != http.StatusNotFound || body["code"] != "parser_not_found" {
		t.Fatalf("unknown parser = %d (%v)", res.StatusCode, body)
	}
}

func TestBodyIsRefusedWhenTheEpochChanged(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := seedOnePoll(t, h)

	_, body := h.do(t, http.MethodGet, "/api/messages", nil)
	messages, _ := body["messages"].([]any)
	message, _ := messages[0].(map[string]any)
	id, _ := message["id"].(string)

	// The folder was rebuilt: the stored UID no longer points at this message.
	if err := h.folders.Upsert(context.Background(), repo.FolderState{
		MailboxID:         mailboxID,
		Folder:            "INBOX",
		CursorUID:         99,
		CursorUIDValidity: 4,
	}); err != nil {
		t.Fatalf("changing folder state: %v", err)
	}

	res, body := h.do(t, http.MethodGet, "/api/messages/"+id+"/body", nil)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d (%v)", res.StatusCode, body)
	}
	if body["code"] != "mailbox_epoch_changed" {
		t.Fatalf("code = %v", body["code"])
	}
	if h.fake.BodyFetches[5] != 0 {
		t.Fatal("a body was fetched from a stale epoch")
	}
}
