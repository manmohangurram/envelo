package server

import (
	"net/http"
	"testing"
)

func keyHeaders(key string) map[string]string {
	return map[string]string{"Idempotency-Key": key}
}

func parserCount(t *testing.T, h *harness) int {
	t.Helper()
	_, body := h.do(t, http.MethodGet, "/api/parsers", nil)
	parsers, _ := body["parsers"].([]any)
	return len(parsers)
}

func TestTheSameKeyCreatesOneParser(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	notifierID := seedNotifier(t, h)
	body := parserBody(mailboxID, notifierID)

	res, first := h.doWithHeaders(t, http.MethodPost, "/api/parsers", body, keyHeaders("k-1"))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("first create = %d (%v)", res.StatusCode, first)
	}
	created, _ := first["parser"].(map[string]any)
	firstID, _ := created["id"].(string)

	// The double-click: same key, same body.
	res, second := h.doWithHeaders(t, http.MethodPost, "/api/parsers", body, keyHeaders("k-1"))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("replay = %d (%v)", res.StatusCode, second)
	}
	if res.Header.Get("Idempotent-Replay") != "true" {
		t.Fatal("the replay was not marked as one")
	}
	replayed, _ := second["parser"].(map[string]any)
	if replayed["id"] != firstID {
		t.Fatalf("replay returned a different parser: %v vs %v", replayed["id"], firstID)
	}
	if got := parserCount(t, h); got != 1 {
		t.Fatalf("parsers = %d, want 1", got)
	}
}

func TestWithoutAKeyAClientCanCreateTwice(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	notifierID := seedNotifier(t, h)
	body := parserBody(mailboxID, notifierID)

	for i := 0; i < 2; i++ {
		if res, decoded := h.do(t, http.MethodPost, "/api/parsers", body); res.StatusCode != http.StatusCreated {
			t.Fatalf("create %d = %d (%v)", i, res.StatusCode, decoded)
		}
	}
	if got := parserCount(t, h); got != 2 {
		t.Fatalf("parsers = %d, want 2: the header is opt-in", got)
	}
}

func TestAKeyReusedForADifferentRequestIsRefused(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	notifierID := seedNotifier(t, h)

	first := parserBody(mailboxID, notifierID)
	if res, _ := h.doWithHeaders(t, http.MethodPost, "/api/parsers", first, keyHeaders("k-2")); res.StatusCode != http.StatusCreated {
		t.Fatalf("first create = %d", res.StatusCode)
	}

	second := parserBody(mailboxID, notifierID)
	second["name"] = "A different parser"
	res, body := h.doWithHeaders(t, http.MethodPost, "/api/parsers", second, keyHeaders("k-2"))
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("reused key = %d (%v)", res.StatusCode, body)
	}
	if body["code"] != "idempotency_key_reused" {
		t.Fatalf("code = %v", body["code"])
	}
}

func TestAFailedCreateFreesItsKey(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	notifierID := seedNotifier(t, h)

	broken := parserBody(mailboxID, notifierID)
	broken["name"] = ""
	res, _ := h.doWithHeaders(t, http.MethodPost, "/api/parsers", broken, keyHeaders("k-3"))
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("broken create = %d", res.StatusCode)
	}

	// The corrected request reuses the same key and is not blocked by the typo.
	fixed := parserBody(mailboxID, notifierID)
	res, body := h.doWithHeaders(t, http.MethodPost, "/api/parsers", fixed, keyHeaders("k-3"))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("corrected create = %d (%v)", res.StatusCode, body)
	}
	if got := parserCount(t, h); got != 1 {
		t.Fatalf("parsers = %d, want 1", got)
	}
}

func TestAnOversizedKeyIsRefused(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	notifierID := seedNotifier(t, h)

	long := make([]byte, 129)
	for i := range long {
		long[i] = 'k'
	}
	res, body := h.doWithHeaders(t, http.MethodPost, "/api/parsers",
		parserBody(mailboxID, notifierID), keyHeaders(string(long)))
	if res.StatusCode != http.StatusBadRequest || body["code"] != "invalid_idempotency_key" {
		t.Fatalf("long key = %d (%v)", res.StatusCode, body)
	}
}

// TestAFormPostIsRefused locks the other half of the CSRF defence: the only body
// a state-changing route accepts is JSON, which a cross-site form cannot send.
func TestAFormPostIsRefused(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)

	raw := []byte("label=Home&host=imap.test&port=993")
	res, body := h.doRaw(t, http.MethodPost, "/api/mailboxes", raw, map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	})
	if res.StatusCode != http.StatusBadRequest || body["code"] != "invalid_json" {
		t.Fatalf("form post = %d (%v)", res.StatusCode, body)
	}

	// Nothing was created by it.
	_, listed := h.do(t, http.MethodGet, "/api/mailboxes", nil)
	if mailboxes, _ := listed["mailboxes"].([]any); len(mailboxes) != 0 {
		t.Fatalf("a form post created %d mailboxes", len(mailboxes))
	}
}

func TestListsEchoTheWindowTheyUsed(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)

	_, body := h.do(t, http.MethodGet, "/api/messages?limit=0&offset=-5", nil)
	if body["limit"] != float64(defaultPageSize) || body["offset"] != float64(0) {
		t.Fatalf("window = %v / %v", body["limit"], body["offset"])
	}

	_, body = h.do(t, http.MethodGet, "/api/matches?limit=999", nil)
	if body["limit"] != float64(maxPageSize) {
		t.Fatalf("clamped limit = %v", body["limit"])
	}
}

func TestTeachingATemplateTwiceWithOneKeyTeachesItOnce(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	notifierID := seedNotifier(t, h)

	res, body := h.do(t, http.MethodPost, "/api/parsers", parserBody(mailboxID, notifierID))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create parser = %d (%v)", res.StatusCode, body)
	}
	parser, _ := body["parser"].(map[string]any)
	parserID, _ := parser["id"].(string)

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

	path := "/api/parsers/" + parserID + "/templates"
	res, body = h.doWithHeaders(t, http.MethodPost, path, template, keyHeaders("teach-1"))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("teach = %d (%v)", res.StatusCode, body)
	}
	res, body = h.doWithHeaders(t, http.MethodPost, path, template, keyHeaders("teach-1"))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("replayed teach = %d (%v)", res.StatusCode, body)
	}

	_, body = h.do(t, http.MethodGet, "/api/parsers/"+parserID, nil)
	parser, _ = body["parser"].(map[string]any)
	if templates, _ := parser["templates"].([]any); len(templates) != 1 {
		t.Fatalf("templates = %d, a double-click taught it twice", len(templates))
	}
}

func TestEveryResponseCarriesARequestId(t *testing.T) {
	h := newHarness(t)

	res, _ := h.do(t, http.MethodGet, "/api/health", nil)
	if res.Header.Get("X-Request-Id") == "" {
		t.Fatal("no request id was returned")
	}

	// A proxy's id is kept, so the log line matches the proxy's.
	res, _ = h.doWithHeaders(t, http.MethodGet, "/api/health", nil,
		map[string]string{"X-Request-Id": "proxy-abc-123"})
	if res.Header.Get("X-Request-Id") != "proxy-abc-123" {
		t.Fatalf("the incoming id was not kept: %q", res.Header.Get("X-Request-Id"))
	}

	// A header that could break a log line is replaced.
	res, _ = h.doWithHeaders(t, http.MethodGet, "/api/health", nil,
		map[string]string{"X-Request-Id": "bad id\twith space"})
	if id := res.Header.Get("X-Request-Id"); id == "bad id\twith space" || id == "" {
		t.Fatalf("an unsafe id was kept: %q", id)
	}
}
