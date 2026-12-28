package server

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/mohan9182/envelo/internal/imap"
)

func createNotifierID(t *testing.T, h *harness, serverURL string) string {
	t.Helper()

	res, body := h.do(t, http.MethodPost, "/api/notifiers", map[string]any{
		"name": "Ledger", "kind": "webhook", "url": serverURL,
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create notifier status = %d (%v)", res.StatusCode, body)
	}
	notifier, _ := body["notifier"].(map[string]any)
	id, _ := notifier["id"].(string)
	return id
}

// createParserID teaches a complete template in the create call, so the parser is
// immediately able to match.
func createParserID(t *testing.T, h *harness, mailboxID, notifierID string) string {
	t.Helper()

	body := parserBody(mailboxID, notifierID)
	body["templates"] = []map[string]any{{
		"name": "IDFC v1",
		"segments": []map[string]string{
			{"kind": "text", "value": "INR "},
			{"kind": "slot", "field": "amount"},
			{"kind": "text", "value": " was spent using your IDFC FIRST Bank Credit Card ending "},
			{"kind": "slot", "field": "merchant"},
			{"kind": "text", "value": "."},
		},
	}}

	res, decoded := h.do(t, http.MethodPost, "/api/parsers", body)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create parser status = %d (%v)", res.StatusCode, decoded)
	}
	parser, _ := decoded["parser"].(map[string]any)
	if parser["state"] != "OK" {
		t.Fatalf("parser state = %v", parser["state"])
	}
	id, _ := parser["id"].(string)
	return id
}

// seedMatch polls one message through a parser, which is the only honest way to
// produce a match.
func seedMatch(t *testing.T, h *harness) (mailboxID, parserID, matchID string) {
	t.Helper()

	setupAccount(t, h)
	mailboxID = createMailboxID(t, h)
	notifierID := createNotifierID(t, h, "http://127.0.0.1:9/never")
	parserID = createParserID(t, h, mailboxID, notifierID)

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

	res, body := h.do(t, http.MethodPost, "/api/mailboxes/"+mailboxID+"/poll", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("poll status = %d (%v)", res.StatusCode, body)
	}

	res, body = h.do(t, http.MethodGet, "/api/matches?parser="+parserID, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("matches status = %d (%v)", res.StatusCode, body)
	}
	matches, _ := body["matches"].([]any)
	if len(matches) != 1 {
		t.Fatalf("matches = %v", body["matches"])
	}
	match, _ := matches[0].(map[string]any)
	id, _ := match["id"].(string)
	return mailboxID, parserID, id
}

func TestPollingWithAParserProducesAMatch(t *testing.T) {
	h := newHarness(t)
	_, parserID, matchID := seedMatch(t, h)

	res, body := h.do(t, http.MethodGet, "/api/matches", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d (%v)", res.StatusCode, body)
	}
	if total, _ := body["total"].(float64); total != 1 {
		t.Fatalf("total = %v", body["total"])
	}

	res, body = h.do(t, http.MethodGet, "/api/matches/"+matchID, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("detail status = %d (%v)", res.StatusCode, body)
	}
	match, _ := body["match"].(map[string]any)
	if match["parserId"] != parserID {
		t.Fatalf("parserId = %v", match["parserId"])
	}
	if match["status"] != "PENDING_DELIVERY" {
		t.Fatalf("status = %v", match["status"])
	}
	if match["subject"] != "Transaction alert" {
		t.Fatalf("subject = %v", match["subject"])
	}

	document, _ := match["document"].(map[string]any)
	if document["amount"] != "569.00" || document["merchant"] != "XX2483" {
		t.Fatalf("document = %v", match["document"])
	}

	// The filter narrows by status.
	_, body = h.do(t, http.MethodGet, "/api/matches?status=FAILED_DELIVERY", nil)
	if total, _ := body["total"].(float64); total != 0 {
		t.Fatalf("failed total = %v", body["total"])
	}
}

func TestRetryRefusesAMatchThatHasNotFailed(t *testing.T) {
	h := newHarness(t)
	_, _, matchID := seedMatch(t, h)

	res, body := h.do(t, http.MethodPost, "/api/matches/"+matchID+"/retry", nil)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("retry status = %d (%v)", res.StatusCode, body)
	}
	if body["code"] != "match_not_retryable" {
		t.Fatalf("code = %v", body["code"])
	}

	res, body = h.do(t, http.MethodPost, "/api/matches/missing/retry", nil)
	if res.StatusCode != http.StatusNotFound || body["code"] != "match_not_found" {
		t.Fatalf("missing retry = %d (%v)", res.StatusCode, body)
	}
}

func TestAFailedDeliveryIsVisibleInTheMatchList(t *testing.T) {
	h := newHarness(t)
	_, parserID, _ := seedMatch(t, h)

	// The notifier points at a closed port, so the first attempt fails.
	h.delivery.DeliverDue(context.Background(), 10)

	_, body := h.do(t, http.MethodGet, "/api/matches?parser="+parserID, nil)
	matches, _ := body["matches"].([]any)
	if len(matches) != 1 {
		t.Fatalf("matches = %v", body["matches"])
	}
	match, _ := matches[0].(map[string]any)
	if match["status"] != "RETRYING" {
		t.Fatalf("status = %v", match["status"])
	}
	if failure, _ := match["lastError"].(string); failure == "" {
		t.Fatal("the failure reason is not on the match")
	}
	if attempts, _ := match["attempts"].(float64); attempts != 1 {
		t.Fatalf("attempts = %v", match["attempts"])
	}
}

func TestPreviewRunsTheEngineAndWritesNothing(t *testing.T) {
	h := newHarness(t)
	mailboxID, parserID, _ := seedMatch(t, h)

	// The message id is what the match belongs to.
	_, body := h.do(t, http.MethodGet, "/api/messages?mailbox="+mailboxID, nil)
	messages, _ := body["messages"].([]any)
	message, _ := messages[0].(map[string]any)
	messageID, _ := message["id"].(string)

	res, body := h.do(t, http.MethodPost, "/api/parsers/"+parserID+"/preview", map[string]string{
		"messageId": messageID,
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("preview status = %d (%v)", res.StatusCode, body)
	}
	if body["conditionsPassed"] != true {
		t.Fatalf("conditions = %v", body["conditionsPassed"])
	}
	document, _ := body["document"].(map[string]any)
	if document["amount"] != "569.00" {
		t.Fatalf("document = %v", body["document"])
	}
	payload, _ := body["payload"].(map[string]any)
	data, _ := payload["data"].(map[string]any)
	if data["amount"] != "569.00" {
		t.Fatalf("payload = %v", body["payload"])
	}

	// Nothing was written: still one match, not two.
	_, body = h.do(t, http.MethodGet, "/api/matches?parser="+parserID, nil)
	if total, _ := body["total"].(float64); total != 1 {
		t.Fatalf("matches after preview = %v", body["total"])
	}
}

func TestPreviewNeedsAMessage(t *testing.T) {
	h := newHarness(t)
	_, parserID, _ := seedMatch(t, h)

	res, body := h.do(t, http.MethodPost, "/api/parsers/"+parserID+"/preview", map[string]string{})
	if res.StatusCode != http.StatusBadRequest || body["code"] != "missing_message" {
		t.Fatalf("preview without a message = %d (%v)", res.StatusCode, body)
	}

	res, body = h.do(t, http.MethodPost, "/api/parsers/"+parserID+"/preview",
		map[string]string{"messageId": "nope"})
	if res.StatusCode != http.StatusNotFound || body["code"] != "message_not_found" {
		t.Fatalf("preview with an unknown message = %d (%v)", res.StatusCode, body)
	}
}
