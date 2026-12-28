package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/mohan9182/envelo/internal/authservice"
	"github.com/mohan9182/envelo/internal/config"
	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/deliveryservice"
	"github.com/mohan9182/envelo/internal/evaluatorservice"
	"github.com/mohan9182/envelo/internal/imap"
	"github.com/mohan9182/envelo/internal/mailboxservice"
	"github.com/mohan9182/envelo/internal/notifierservice"
	"github.com/mohan9182/envelo/internal/parserservice"
	"github.com/mohan9182/envelo/internal/pollerservice"
	"github.com/mohan9182/envelo/internal/repo"
	sqliterepo "github.com/mohan9182/envelo/internal/repo/sqlite"
	"github.com/mohan9182/envelo/internal/secrets"
	"github.com/mohan9182/envelo/internal/settingsservice"
)

type harness struct {
	base     string
	client   *http.Client
	opener   *imap.FakeOpener
	fake     *imap.FakeClient
	folders  repo.FolderStateRepo
	messages repo.MessageRepo
	matches  repo.MatchRepo
	parsers  *parserservice.Service
	delivery *deliveryservice.Service
	dbs      *db.DBs
}

func newHarness(t *testing.T) *harness {
	t.Helper()

	dbs, err := db.Open(filepath.Join(t.TempDir(), "envelo.db"))
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}
	t.Cleanup(func() { dbs.Close() })

	cfg := &config.Config{
		Addr:        ":0",
		StaticDir:   t.TempDir(),
		SecretKey:   []byte("0123456789012345678901234567890123"),
		SessionTTL:  time.Hour,
		AllowOrigin: "http://localhost:5173",
	}
	authRepo := sqliterepo.NewAuthRepo(dbs)
	auth := authservice.New(authRepo, cfg.SessionTTL)

	cipher, err := secrets.New(cfg.SecretKey)
	if err != nil {
		t.Fatalf("creating cipher: %v", err)
	}
	opener := &imap.FakeOpener{Client: &imap.FakeClient{
		FoldersList: []imap.Folder{{Name: "INBOX", Delimiter: '/'}, {Name: "Bills", Delimiter: '/'}},
		Bodies:      map[uint32][]byte{},
	}}
	fake := opener.Client
	mailboxRepo := sqliterepo.NewMailboxRepo(dbs)
	folderRepo := sqliterepo.NewFolderStateRepo(dbs)
	messageRepo := sqliterepo.NewMessageRepo(dbs)
	parserRepo := sqliterepo.NewParserRepo(dbs)
	matchRepo := sqliterepo.NewMatchRepo(dbs)
	notifierRepo := sqliterepo.NewNotifierRepo(dbs)
	settingsRepo := sqliterepo.NewSettingsRepo(dbs)
	idempotencyRepo := sqliterepo.NewIdempotencyRepo(dbs)

	mailboxes := mailboxservice.New(mailboxRepo, cipher, opener)
	evaluator := evaluatorservice.New(parserRepo, matchRepo)
	delivery := deliveryservice.New(matchRepo, notifierRepo, cipher)
	notifiers := notifierservice.New(notifierRepo, cipher, delivery)
	poller := pollerservice.New(pollerservice.Deps{
		Mailboxes: mailboxRepo,
		Folders:   folderRepo,
		Messages:  messageRepo,
		Connector: mailboxes,
		Evaluator: evaluator.HandleMessage,
	})
	parsers := parserservice.New(parserRepo, mailboxRepo, notifierRepo)
	settings := settingsservice.New(settingsservice.Deps{
		Settings:    settingsRepo,
		Messages:    messageRepo,
		Idempotency: idempotencyRepo,
		Retention:   30,
		Version:     Version,
	})
	srv := httptest.NewServer(New(Deps{
		Cfg:         cfg,
		DB:          dbs,
		Auth:        auth,
		Mailboxes:   mailboxes,
		Parsers:     parsers,
		Notifiers:   notifiers,
		Poller:      poller,
		Evaluator:   evaluator,
		Delivery:    delivery,
		Settings:    settings,
		Messages:    messageRepo,
		Folders:     folderRepo,
		Matches:     matchRepo,
		Idempotency: idempotencyRepo,
	}).Handler())
	t.Cleanup(srv.Close)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("creating cookie jar: %v", err)
	}

	return &harness{
		base:     srv.URL,
		client:   &http.Client{Jar: jar},
		opener:   opener,
		fake:     fake,
		folders:  folderRepo,
		messages: messageRepo,
		matches:  matchRepo,
		parsers:  parsers,
		delivery: delivery,
		dbs:      dbs,
	}
}

func (h *harness) doRaw(t *testing.T, method, path string, raw []byte, headers map[string]string) (*http.Response, map[string]any) {
	t.Helper()

	req, err := http.NewRequest(method, h.base+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("building request: %v", err)
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}

	res, err := h.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()

	var decoded map[string]any
	if res.StatusCode != http.StatusNoContent {
		_ = json.NewDecoder(res.Body).Decode(&decoded)
	}
	return res, decoded
}

func (h *harness) do(t *testing.T, method, path string, body any) (*http.Response, map[string]any) {
	t.Helper()
	return h.doWithHeaders(t, method, path, body, nil)
}

func (h *harness) doWithHeaders(t *testing.T, method, path string, body any, headers map[string]string) (*http.Response, map[string]any) {
	t.Helper()

	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshalling body: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}

	req, err := http.NewRequest(method, h.base+path, reader)
	if err != nil {
		t.Fatalf("building request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}

	res, err := h.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()

	var decoded map[string]any
	if res.StatusCode != http.StatusNoContent {
		_ = json.NewDecoder(res.Body).Decode(&decoded)
	}
	return res, decoded
}

func TestHealthAndUnknownRoute(t *testing.T) {
	h := newHarness(t)

	res, _ := h.do(t, http.MethodGet, "/api/health", nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d", res.StatusCode)
	}

	res, body := h.do(t, http.MethodGet, "/api/nope", nil)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown route status = %d", res.StatusCode)
	}
	if body["code"] != "not_found" {
		t.Fatalf("unknown route body = %v", body)
	}
}

func TestFirstRunSetupLoginAndPasswordChange(t *testing.T) {
	h := newHarness(t)

	// Before setup the instance says so and has no user.
	res, body := h.do(t, http.MethodGet, "/api/auth/me", nil)
	if res.StatusCode != http.StatusOK || body["setupRequired"] != true {
		t.Fatalf("me before setup = %d %v", res.StatusCode, body)
	}

	res, body = h.do(t, http.MethodPost, "/api/setup", map[string]string{
		"username": "mohan", "password": "correct horse battery",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("setup status = %d (%v)", res.StatusCode, body)
	}

	res, _ = h.do(t, http.MethodPost, "/api/setup", map[string]string{
		"username": "other", "password": "another long password",
	})
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("second setup status = %d", res.StatusCode)
	}

	// The session cookie from setup authenticates.
	res, body = h.do(t, http.MethodGet, "/api/auth/me", nil)
	if res.StatusCode != http.StatusOK || body["setupRequired"] != false || body["user"] == nil {
		t.Fatalf("me after setup = %d %v", res.StatusCode, body)
	}

	// Changing the password requires the current one.
	res, _ = h.do(t, http.MethodPut, "/api/auth/password", map[string]string{
		"current": "wrong password", "next": "another long password",
	})
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("wrong current password status = %d", res.StatusCode)
	}

	res, _ = h.do(t, http.MethodPut, "/api/auth/password", map[string]string{
		"current": "correct horse battery", "next": "another long password",
	})
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("password change status = %d", res.StatusCode)
	}

	res, _ = h.do(t, http.MethodPost, "/api/auth/logout", nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("logout status = %d", res.StatusCode)
	}
	res, body = h.do(t, http.MethodGet, "/api/auth/me", nil)
	if body["user"] != nil {
		t.Fatalf("session survived logout: %v", body)
	}

	// A protected route needs a session.
	res, _ = h.do(t, http.MethodPost, "/api/auth/logout", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("logout without a session = %d", res.StatusCode)
	}

	// The old password is gone; the new one works.
	res, _ = h.do(t, http.MethodPost, "/api/auth/login", map[string]string{
		"username": "mohan", "password": "correct horse battery",
	})
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old password status = %d", res.StatusCode)
	}
	res, _ = h.do(t, http.MethodPost, "/api/auth/login", map[string]string{
		"username": "mohan", "password": "another long password",
	})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("new password status = %d", res.StatusCode)
	}
}

func TestValidationErrorsAreTyped(t *testing.T) {
	h := newHarness(t)

	res, body := h.do(t, http.MethodPost, "/api/setup", map[string]string{
		"username": "mohan", "password": "short",
	})
	if res.StatusCode != http.StatusBadRequest || body["code"] != "weak_password" {
		t.Fatalf("weak password = %d %v", res.StatusCode, body)
	}

	res, body = h.do(t, http.MethodPost, "/api/setup", map[string]string{
		"username": "m o h a n", "password": "correct horse battery",
	})
	if res.StatusCode != http.StatusBadRequest || body["code"] != "invalid_username" {
		t.Fatalf("invalid username = %d %v", res.StatusCode, body)
	}

	req, _ := http.NewRequest(http.MethodPost, h.base+"/api/setup", bytes.NewReader([]byte("{not json")))
	req.Header.Set("Content-Type", "application/json")
	res2, err := h.client.Do(req)
	if err != nil {
		t.Fatalf("invalid json request: %v", err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid json status = %d", res2.StatusCode)
	}
}
