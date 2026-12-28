package server

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/mohan9182/envelo/internal/clock"
	"github.com/mohan9182/envelo/internal/repo"
	sqliterepo "github.com/mohan9182/envelo/internal/repo/sqlite"
)

// seedNotifier writes a notifier straight to the database: the notifier routes
// arrive in a later phase, but a parser requires one.
func seedNotifier(t *testing.T, h *harness) string {
	t.Helper()

	now := clock.NowStamp()
	notifier := repo.Notifier{
		ID: "n1", Name: "Ledger webhook", Kind: "webhook",
		URL: "https://api.example.com/inbox", Enabled: true,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := sqliterepo.NewNotifierRepo(h.dbs).Create(context.Background(), notifier); err != nil {
		t.Fatalf("seeding notifier: %v", err)
	}
	return notifier.ID
}

func createMailboxID(t *testing.T, h *harness) string {
	t.Helper()
	res, body := h.do(t, http.MethodPost, "/api/mailboxes", mailboxBody())
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create mailbox status = %d (%v)", res.StatusCode, body)
	}
	mailbox, _ := body["mailbox"].(map[string]any)
	id, _ := mailbox["id"].(string)
	return id
}

func parserBody(mailboxID, notifierID string) map[string]any {
	return map[string]any{
		"name":           "IDFC card spend",
		"notifierId":     notifierID,
		"mailboxIds":     []string{mailboxID},
		"conditionsMode": "ALL",
		"fields":         []map[string]string{{"key": "amount"}, {"key": "merchant"}},
		"conditions": []map[string]string{
			{"field": "from", "operator": "endsWith", "value": "@idfcfirstbank.com"},
		},
	}
}

func TestParserLifecycle(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	notifierID := seedNotifier(t, h)

	// Create: no templates yet, so the state says so.
	res, body := h.do(t, http.MethodPost, "/api/parsers", parserBody(mailboxID, notifierID))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d (%v)", res.StatusCode, body)
	}
	parser, _ := body["parser"].(map[string]any)
	id, _ := parser["id"].(string)
	if parser["state"] != "NO_TEMPLATES" {
		t.Fatalf("state = %v", parser["state"])
	}
	if payload, _ := parser["payloadTemplate"].(string); payload == "" {
		t.Fatal("the default payload is empty")
	}

	// Teach one complete template.
	template := map[string]any{
		"name": "IDFC v1",
		"segments": []map[string]string{
			{"kind": "text", "value": "INR "},
			{"kind": "slot", "field": "amount"},
			{"kind": "text", "value": " at "},
			{"kind": "slot", "field": "merchant"},
			{"kind": "text", "value": "."},
		},
	}
	res, body = h.do(t, http.MethodPost, "/api/parsers/"+id+"/templates", template)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("template status = %d (%v)", res.StatusCode, body)
	}
	parser, _ = body["parser"].(map[string]any)
	if parser["state"] != "OK" {
		t.Fatalf("state after teaching = %v", parser["state"])
	}
	templates, _ := parser["templates"].([]any)
	if len(templates) != 1 {
		t.Fatalf("templates = %v", parser["templates"])
	}

	// A template that does not map every field is refused, naming the field.
	partial := map[string]any{
		"name": "IDFC partial",
		"segments": []map[string]string{
			{"kind": "text", "value": "INR "},
			{"kind": "slot", "field": "amount"},
		},
	}
	res, body = h.do(t, http.MethodPost, "/api/parsers/"+id+"/templates", partial)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("a partial template was accepted: %d (%v)", res.StatusCode, body)
	}
	if body["code"] != "incomplete_template" {
		t.Fatalf("code = %v", body["code"])
	}
	if message, _ := body["message"].(string); !strings.Contains(message, "merchant") {
		t.Fatalf("message does not name the field: %q", message)
	}

	_, body = h.do(t, http.MethodGet, "/api/parsers/"+id, nil)
	parser, _ = body["parser"].(map[string]any)
	if parser["state"] != "OK" {
		t.Fatalf("state after a refused template = %v", parser["state"])
	}

	_, body = h.do(t, http.MethodGet, "/api/parsers", nil)
	list, _ := body["parsers"].([]any)
	if len(list) != 1 {
		t.Fatalf("parsers = %v", body["parsers"])
	}

	res, body = h.do(t, http.MethodGet, "/api/parsers/"+id, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get status = %d", res.StatusCode)
	}

	update := parserBody(mailboxID, notifierID)
	update["name"] = "IDFC card spend (v2)"
	res, body = h.do(t, http.MethodPut, "/api/parsers/"+id, update)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update status = %d (%v)", res.StatusCode, body)
	}
	parser, _ = body["parser"].(map[string]any)
	if parser["name"] != "IDFC card spend (v2)" {
		t.Fatalf("name = %v", parser["name"])
	}

	res, _ = h.do(t, http.MethodDelete, "/api/parsers/"+id, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status = %d", res.StatusCode)
	}
	res, body = h.do(t, http.MethodGet, "/api/parsers/"+id, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete = %d (%v)", res.StatusCode, body)
	}
}

func TestParserValidationCodeThroughTheApi(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	notifierID := seedNotifier(t, h)

	body := parserBody(mailboxID, notifierID)
	body["conditions"] = []map[string]string{}

	res, payload := h.do(t, http.MethodPost, "/api/parsers", body)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d (%v)", res.StatusCode, payload)
	}
	if payload["code"] != "missing_conditions" {
		t.Fatalf("code = %v", payload["code"])
	}
}
