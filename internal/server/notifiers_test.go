package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNotifierLifecycle(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)

	// An ntfy notifier needs a topic.
	res, body := h.do(t, http.MethodPost, "/api/notifiers", map[string]any{
		"name": "Phone", "kind": "ntfy", "url": "https://ntfy.sh",
	})
	if res.StatusCode != http.StatusBadRequest || body["code"] != "missing_topic" {
		t.Fatalf("missing topic = %d (%v)", res.StatusCode, body)
	}

	res, body = h.do(t, http.MethodPost, "/api/notifiers", map[string]any{
		"name": "Phone", "kind": "ntfy", "url": "https://ntfy.sh", "topic": "envelo-me",
		"token": "tk_secret",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d (%v)", res.StatusCode, body)
	}
	notifier, _ := body["notifier"].(map[string]any)
	id, _ := notifier["id"].(string)
	if notifier["hasToken"] != true {
		t.Fatalf("hasToken = %v", notifier["hasToken"])
	}
	if _, leaked := notifier["token"]; leaked {
		t.Fatal("the token was returned")
	}

	// Listing never carries a token either.
	res, body = h.do(t, http.MethodGet, "/api/notifiers", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d", res.StatusCode)
	}
	if strings.Contains(rawJSON(t, body), "tk_secret") {
		t.Fatal("the list leaked the token")
	}

	// An update that omits the token keeps it.
	res, body = h.do(t, http.MethodPut, "/api/notifiers/"+id, map[string]any{
		"name": "Phone renamed", "kind": "ntfy", "url": "https://ntfy.sh", "topic": "envelo-me",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update status = %d (%v)", res.StatusCode, body)
	}
	notifier, _ = body["notifier"].(map[string]any)
	if notifier["hasToken"] != true {
		t.Fatal("an update without a token dropped it")
	}

	// An empty token clears it.
	_, body = h.do(t, http.MethodPut, "/api/notifiers/"+id, map[string]any{
		"name": "Phone renamed", "kind": "ntfy", "url": "https://ntfy.sh", "topic": "envelo-me",
		"token": "",
	})
	notifier, _ = body["notifier"].(map[string]any)
	if notifier["hasToken"] != false {
		t.Fatal("an empty token did not clear it")
	}

	res, _ = h.do(t, http.MethodDelete, "/api/notifiers/"+id, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status = %d", res.StatusCode)
	}
	res, body = h.do(t, http.MethodGet, "/api/notifiers/"+id, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete = %d (%v)", res.StatusCode, body)
	}
}

func TestNotifierTestReportsTheRealAnswer(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"bad token"}`))
	}))
	defer server.Close()

	id := createNotifierID(t, h, server.URL)

	res, body := h.do(t, http.MethodPost, "/api/notifiers/"+id+"/test", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("test status = %d (%v)", res.StatusCode, body)
	}
	result, _ := body["result"].(map[string]any)
	if result["ok"] != false {
		t.Fatalf("a 401 was reported as a passing test: %v", result)
	}
	if status, _ := result["status"].(float64); status != http.StatusUnauthorized {
		t.Fatalf("status = %v", result["status"])
	}

	// The failure is remembered on the notifier, so the list shows it.
	_, body = h.do(t, http.MethodGet, "/api/notifiers/"+id, nil)
	notifier, _ := body["notifier"].(map[string]any)
	if message, _ := notifier["lastError"].(string); message == "" {
		t.Fatalf("the notifier did not record the failure: %v", notifier)
	}
}

func rawJSON(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encoding: %v", err)
	}
	return string(encoded)
}

func TestSettingsHoldRetentionAndValidateIt(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)

	res, body := h.do(t, http.MethodGet, "/api/settings", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get status = %d (%v)", res.StatusCode, body)
	}
	settings, _ := body["settings"].(map[string]any)
	if settings["retentionDays"] != float64(30) {
		t.Fatalf("default retention = %v", settings["retentionDays"])
	}
	if settings["version"] == "" {
		t.Fatal("the version is missing")
	}

	res, body = h.do(t, http.MethodPut, "/api/settings", map[string]any{"retentionDays": 7})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update status = %d (%v)", res.StatusCode, body)
	}

	_, body = h.do(t, http.MethodGet, "/api/settings", nil)
	settings, _ = body["settings"].(map[string]any)
	if settings["retentionDays"] != float64(7) {
		t.Fatalf("retention = %v", settings["retentionDays"])
	}

	res, body = h.do(t, http.MethodPut, "/api/settings", map[string]any{"retentionDays": 0})
	if res.StatusCode != http.StatusBadRequest || body["code"] != "invalid_retention" {
		t.Fatalf("zero retention = %d (%v)", res.StatusCode, body)
	}
}
