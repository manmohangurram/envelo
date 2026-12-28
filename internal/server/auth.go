package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"

	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/repo"
)

const sessionCookie = "envelo_session"

type contextKey int

const userContextKey contextKey = 1

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type passwordChange struct {
	Current string `json:"current"`
	Next    string `json:"next"`
}

func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	var body credentials
	if !decodeJSON(w, r, &body) {
		return
	}
	user, session, err := s.deps.Auth.Setup(r.Context(), body.Username, body.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	s.setSessionCookie(w, r, session)
	writeJSON(w, http.StatusCreated, map[string]any{"user": userView(user)})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body credentials
	if !decodeJSON(w, r, &body) {
		return
	}
	user, session, err := s.deps.Auth.Login(r.Context(), body.Username, body.Password, attemptKey(r, body.Username))
	if err != nil {
		writeError(w, err)
		return
	}
	s.setSessionCookie(w, r, session)
	writeJSON(w, http.StatusOK, map[string]any{"user": userView(user)})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if id := sessionID(r); id != "" {
		if err := s.deps.Auth.Logout(r.Context(), id); err != nil {
			writeError(w, err)
			return
		}
	}
	s.clearSessionCookie(w, r)
	w.WriteHeader(http.StatusNoContent)
}

// handleMe is deliberately public: the SPA calls it before it knows whether to show
// setup, login or the app.
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	setupRequired, err := s.deps.Auth.SetupRequired(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	response := map[string]any{"setupRequired": setupRequired, "user": nil}
	if id := sessionID(r); id != "" {
		if user, err := s.deps.Auth.Authenticate(r.Context(), id); err == nil {
			response["user"] = userView(user)
		}
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	if user == nil {
		writeError(w, apperrors.Unauthorized("no_session", "Sign in to continue."))
		return
	}
	var body passwordChange
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := s.deps.Auth.ChangePassword(r.Context(), user, sessionID(r), body.Current, body.Next); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// requireSession resolves the cookie into a user or answers 401 with the message the
// SPA shows.
func (s *Server) requireSession(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := s.deps.Auth.Authenticate(r.Context(), sessionID(r))
		if err != nil {
			writeError(w, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userContextKey, user)))
	}
}

func (s *Server) setSessionCookie(w http.ResponseWriter, r *http.Request, session *repo.Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    session.ID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPS(r),
		MaxAge:   int(s.deps.Auth.TTL().Seconds()),
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPS(r),
		MaxAge:   -1,
	})
}

// isHTTPS also trusts the header a reverse proxy sets, since the cookie must still be
// Secure behind one.
func isHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func sessionID(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func userFrom(ctx context.Context) *repo.User {
	user, _ := ctx.Value(userContextKey).(*repo.User)
	return user
}

func userView(user *repo.User) map[string]any {
	return map[string]any{"id": user.ID, "username": user.Username}
}

// attemptKey scopes the login limiter to one username from one address.
func attemptKey(r *http.Request, username string) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return strings.ToLower(strings.TrimSpace(username)) + "|" + host
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := decodeBody(w, r, dst); err != nil {
		writeError(w, err)
		return false
	}
	return true
}

// decodeBody is the only body parser a state-changing route uses: a cross-site form
// post cannot produce application/json, so this is half the CSRF defence.
func decodeBody(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	encoder := json.NewDecoder(r.Body)
	if err := encoder.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return badJSON("The request body is empty.")
		}
		return badJSON("The request body is not valid JSON.")
	}
	return nil
}
