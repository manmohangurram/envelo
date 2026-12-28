package server

import (
	"net/http"
	"strings"
	"testing"
)

func setupAccount(t *testing.T, h *harness) {
	t.Helper()
	res, body := h.do(t, http.MethodPost, "/api/setup", map[string]string{
		"username": "mohan", "password": "correct horse battery",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("setup status = %d (%v)", res.StatusCode, body)
	}
}

func mailboxBody() map[string]any {
	return map[string]any{
		"label":           "HDFC primary",
		"host":            "imap.hdfcbank.com",
		"port":            993,
		"tls":             "implicit",
		"username":        "me@example.com",
		"password":        "app-password-2483",
		"folders":         []string{"INBOX"},
		"pollIntervalSec": 300,
	}
}

func TestMailboxRoutesRequireASession(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)

	if res, _ := h.do(t, http.MethodPost, "/api/auth/logout", nil); res.StatusCode != http.StatusNoContent {
		t.Fatalf("logout status = %d", res.StatusCode)
	}

	if res, _ := h.do(t, http.MethodGet, "/api/mailboxes", nil); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("list without a session = %d", res.StatusCode)
	}
	if res, _ := h.do(t, http.MethodPost, "/api/mailboxes", mailboxBody()); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("create without a session = %d", res.StatusCode)
	}
}

func TestMailboxLifecycle(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)

	res, body := h.do(t, http.MethodPost, "/api/mailboxes", mailboxBody())
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d (%v)", res.StatusCode, body)
	}
	created, _ := body["mailbox"].(map[string]any)
	if created == nil {
		t.Fatalf("create body = %v", body)
	}
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("no id in %v", created)
	}
	if _, leaked := created["password"]; leaked {
		t.Fatal("the response contains a password")
	}
	if _, leaked := created["passwordEnc"]; leaked {
		t.Fatal("the response contains the ciphertext")
	}

	res, body = h.do(t, http.MethodGet, "/api/mailboxes", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d", res.StatusCode)
	}
	list, _ := body["mailboxes"].([]any)
	if len(list) != 1 {
		t.Fatalf("mailboxes = %v", body["mailboxes"])
	}

	res, body = h.do(t, http.MethodGet, "/api/mailboxes/"+id, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get status = %d", res.StatusCode)
	}

	// Test the connection: the fake opener lists two folders.
	res, body = h.do(t, http.MethodPost, "/api/mailboxes/"+id+"/test", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("test status = %d (%v)", res.StatusCode, body)
	}
	folders, _ := body["folders"].([]any)
	if len(folders) != 2 {
		t.Fatalf("folders = %v", body["folders"])
	}

	// Update the label and leave the password blank.
	update := mailboxBody()
	update["label"] = "HDFC main"
	update["password"] = ""
	res, body = h.do(t, http.MethodPut, "/api/mailboxes/"+id, update)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update status = %d (%v)", res.StatusCode, body)
	}
	updated, _ := body["mailbox"].(map[string]any)
	if updated["label"] != "HDFC main" {
		t.Fatalf("label = %v", updated["label"])
	}

	res, _ = h.do(t, http.MethodDelete, "/api/mailboxes/"+id, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status = %d", res.StatusCode)
	}
	res, body = h.do(t, http.MethodGet, "/api/mailboxes/"+id, nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete = %d (%v)", res.StatusCode, body)
	}
}

func TestMailboxValidationCodes(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)

	body := mailboxBody()
	body["host"] = ""
	res, payload := h.do(t, http.MethodPost, "/api/mailboxes", body)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if payload["code"] != "invalid_host" {
		t.Fatalf("code = %v", payload["code"])
	}

	body = mailboxBody()
	body["port"] = 70000
	_, payload = h.do(t, http.MethodPost, "/api/mailboxes", body)
	if payload["code"] != "invalid_port" {
		t.Fatalf("code = %v", payload["code"])
	}

	body = mailboxBody()
	body["password"] = ""
	_, payload = h.do(t, http.MethodPost, "/api/mailboxes", body)
	if payload["code"] != "missing_password" {
		t.Fatalf("code = %v", payload["code"])
	}
}

func TestTestConnectionFailureIsReadable(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)

	res, body := h.do(t, http.MethodPost, "/api/mailboxes", mailboxBody())
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d", res.StatusCode)
	}
	created, _ := body["mailbox"].(map[string]any)
	id, _ := created["id"].(string)

	h.do(t, http.MethodPost, "/api/mailboxes/"+id+"/test", nil)

	// A dial failure is reported as a connection problem, naming the host.
	h.opener.Error = errFakeIMAPDown
	res, payload := h.do(t, http.MethodPost, "/api/mailboxes/"+id+"/test", nil)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("dial failure status = %d", res.StatusCode)
	}
	if payload["code"] != "imap_connect_failed" {
		t.Fatalf("dial failure code = %v", payload["code"])
	}
	message, _ := payload["message"].(string)
	if !strings.Contains(message, "imap.hdfcbank.com") {
		t.Fatalf("message = %q", message)
	}

	// A server that connects but cannot list folders gets its own code.
	h.opener.Error = nil
	h.opener.Client.Error = errFakeIMAPDown
	res, payload = h.do(t, http.MethodPost, "/api/mailboxes/"+id+"/test", nil)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("folder failure status = %d", res.StatusCode)
	}
	if payload["code"] != "imap_test_failed" {
		t.Fatalf("folder failure code = %v", payload["code"])
	}
}

type staticError string

func (e staticError) Error() string { return string(e) }

const errFakeIMAPDown = staticError("connection refused")
