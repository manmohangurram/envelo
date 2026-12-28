// Package server owns the HTTP surface: routing, sessions, JSON shapes, and the
// access log. Handlers adapt requests to one service call; no business rule lives
// here.
package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/mohan9182/envelo/internal/authservice"
	"github.com/mohan9182/envelo/internal/clock"
	"github.com/mohan9182/envelo/internal/config"
	"github.com/mohan9182/envelo/internal/db"
	"github.com/mohan9182/envelo/internal/deliveryservice"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/evaluatorservice"
	"github.com/mohan9182/envelo/internal/mailboxservice"
	"github.com/mohan9182/envelo/internal/notifierservice"
	"github.com/mohan9182/envelo/internal/parserservice"
	"github.com/mohan9182/envelo/internal/pollerservice"
	"github.com/mohan9182/envelo/internal/repo"
	"github.com/mohan9182/envelo/internal/settingsservice"
	"github.com/mohan9182/envelo/internal/version"
)

var Version = version.String()

type Deps struct {
	Cfg         *config.Config
	DB          *db.DBs
	Auth        *authservice.Service
	Mailboxes   *mailboxservice.Service
	Parsers     *parserservice.Service
	Notifiers   *notifierservice.Service
	Poller      *pollerservice.Service
	Evaluator   *evaluatorservice.Service
	Delivery    *deliveryservice.Service
	Settings    *settingsservice.Service
	Messages    repo.MessageRepo
	Folders     repo.FolderStateRepo
	Matches     repo.MatchRepo
	Idempotency repo.IdempotencyRepo
}

// Server owns the HTTP surface; the route list is in Handler.
type Server struct {
	deps Deps
}

func New(deps Deps) *Server {
	return &Server{deps: deps}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)

	// Public: the SPA asks /me before it knows whether to show setup, login or app.
	mux.HandleFunc("GET /api/auth/me", s.handleMe)
	mux.HandleFunc("POST /api/setup", s.handleSetup)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)

	mux.HandleFunc("POST /api/auth/logout", s.requireSession(s.handleLogout))
	mux.HandleFunc("PUT /api/auth/password", s.requireSession(s.handleChangePassword))

	mux.HandleFunc("GET /api/mailboxes", s.requireSession(s.handleListMailboxes))
	mux.HandleFunc("POST /api/mailboxes", s.requireSession(s.handleCreateMailbox))
	mux.HandleFunc("GET /api/mailboxes/{id}", s.requireSession(s.handleGetMailbox))
	mux.HandleFunc("PUT /api/mailboxes/{id}", s.requireSession(s.handleUpdateMailbox))
	mux.HandleFunc("DELETE /api/mailboxes/{id}", s.requireSession(s.handleDeleteMailbox))
	mux.HandleFunc("POST /api/mailboxes/{id}/test", s.requireSession(s.handleTestMailbox))
	mux.HandleFunc("POST /api/mailboxes/{id}/poll", s.requireSession(s.handlePollMailbox))

	mux.HandleFunc("GET /api/messages", s.requireSession(s.handleListMessages))
	mux.HandleFunc("GET /api/messages/{id}", s.requireSession(s.handleGetMessage))
	mux.HandleFunc("GET /api/messages/{id}/body", s.requireSession(s.handleMessageBody))

	mux.HandleFunc("GET /api/notifiers", s.requireSession(s.handleListNotifiers))
	mux.HandleFunc("POST /api/notifiers", s.requireSession(s.handleCreateNotifier))
	mux.HandleFunc("GET /api/notifiers/{id}", s.requireSession(s.handleGetNotifier))
	mux.HandleFunc("PUT /api/notifiers/{id}", s.requireSession(s.handleUpdateNotifier))
	mux.HandleFunc("DELETE /api/notifiers/{id}", s.requireSession(s.handleDeleteNotifier))
	mux.HandleFunc("POST /api/notifiers/{id}/test", s.requireSession(s.handleTestNotifier))

	mux.HandleFunc("GET /api/matches", s.requireSession(s.handleListMatches))
	mux.HandleFunc("GET /api/matches/{id}", s.requireSession(s.handleGetMatch))
	mux.HandleFunc("POST /api/matches/{id}/retry", s.requireSession(s.handleRetryMatch))

	mux.HandleFunc("GET /api/settings", s.requireSession(s.handleGetSettings))
	mux.HandleFunc("PUT /api/settings", s.requireSession(s.handleUpdateSettings))

	mux.HandleFunc("GET /api/parsers", s.requireSession(s.handleListParsers))
	mux.HandleFunc("POST /api/parsers", s.requireSession(s.handleCreateParser))
	mux.HandleFunc("GET /api/parsers/{id}", s.requireSession(s.handleGetParser))
	mux.HandleFunc("PUT /api/parsers/{id}", s.requireSession(s.handleUpdateParser))
	mux.HandleFunc("DELETE /api/parsers/{id}", s.requireSession(s.handleDeleteParser))
	mux.HandleFunc("POST /api/parsers/{id}/templates", s.requireSession(s.handleAddTemplate))
	mux.HandleFunc("PUT /api/parsers/{id}/templates/{tid}", s.requireSession(s.handleUpdateTemplate))
	mux.HandleFunc("DELETE /api/parsers/{id}/templates/{tid}", s.requireSession(s.handleDeleteTemplate))
	mux.HandleFunc("POST /api/parsers/{id}/preview", s.requireSession(s.handlePreview))

	mux.HandleFunc("/api/", s.handleNotFound)
	mux.Handle("/", s.spaHandler())
	return s.withRecover(s.withCORS(s.withTiming(mux)))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"version":  Version,
		"platform": runtime.GOOS + "/" + runtime.GOARCH,
		"time":     clock.Stamp(clock.Now()),
	})
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, apperrors.NotFound("not_found", "No such endpoint: "+r.Method+" "+r.URL.Path))
}

// spaHandler serves the built frontend, falls back to index.html for client-side
// routes, and explains itself when there is no build.
func (s *Server) spaHandler() http.Handler {
	dir := s.deps.Cfg.StaticDir
	index := filepath.Join(dir, "index.html")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(index); err != nil {
			writeError(w, apperrors.NotFound("no_ui", "The frontend is not built. Run npm run build in frontend/."))
			return
		}
		path := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			http.ServeFile(w, r, path)
			return
		}
		http.ServeFile(w, r, index)
	})
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	origin := s.deps.Cfg.AllowOrigin
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Vary always, or a cache can serve one origin's answer to another.
		w.Header().Add("Vary", "Origin")
		if origin != "" && r.Header.Get("Origin") == origin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic serving request", "path", r.URL.Path, "panic", rec)
				writeError(w, apperrors.Internal(errors.New("panic")))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// slowRequest is the threshold that turns the access line into a warning.
const slowRequest = 2 * time.Second

// requestIDHeader is accepted from a proxy and always echoed, so a log line and a
// browser tab can be matched.
const requestIDHeader = "X-Request-Id"

// withTiming logs one line per API request and puts the correlation id on both the
// line and the response.
func (s *Server) withTiming(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := incomingRequestID(r)
		recorder := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
			requestID:      requestID,
		}
		recorder.Header().Set(requestIDHeader, requestID)

		start := time.Now()
		next.ServeHTTP(recorder, r)
		elapsed := time.Since(start)

		if !strings.HasPrefix(r.URL.Path, "/api/") {
			return
		}

		fields := []any{
			"method", r.Method, "path", r.URL.Path, "status", recorder.status,
			"ms", elapsed.Milliseconds(), "request", requestID,
		}
		if elapsed >= slowRequest {
			slog.Warn("slow request", fields...)
			return
		}
		slog.Info("request", fields...)
	})
}

func incomingRequestID(r *http.Request) string {
	given := strings.TrimSpace(r.Header.Get(requestIDHeader))
	if given != "" && len(given) <= 64 && isPrintable(given) {
		return given
	}

	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(raw[:])
}

func isPrintable(value string) bool {
	for _, char := range value {
		if char < 0x21 || char > 0x7e {
			return false
		}
	}
	return true
}

type statusRecorder struct {
	http.ResponseWriter
	status    int
	requestID string
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// requestIDOf lets writeError join its line to the access line.
func requestIDOf(w http.ResponseWriter) string {
	if recorder, ok := w.(*statusRecorder); ok {
		return recorder.requestID
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	encoded, err := json.Marshal(v)
	if err != nil {
		slog.Error("encoding response", "err", err)
		writeRaw(w, http.StatusInternalServerError,
			[]byte(`{"code":"internal","message":"Something went wrong on the server."}`))
		return
	}
	writeRaw(w, status, encoded)
}

func writeRaw(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		slog.Error("writing response", "err", err)
	}
}

func writeError(w http.ResponseWriter, err error) {
	typed := apperrors.From(err)
	if typed.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "code", typed.Code, "request", requestIDOf(w), "err", err)
	}
	writeJSON(w, typed.Status, typed)
}

func badJSON(message string) *apperrors.Error {
	return apperrors.BadRequest("invalid_json", message)
}
