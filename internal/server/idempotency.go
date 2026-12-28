package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/mohan9182/envelo/internal/clock"
	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/repo"
)

// maxIdempotencyKey is generous: clients send UUIDs.
const maxIdempotencyKey = 128

// createFunc returns the status and body a replay hands back verbatim.
type createFunc func(ctx context.Context) (int, any, error)

// idempotent runs a create once per Idempotency-Key. The contract is opt-in, so a
// client that never sends a key is never surprised; with one, a double-click or a
// retried request creates one row.
func (s *Server) idempotent(w http.ResponseWriter, r *http.Request, create createFunc) {
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if key == "" {
		runCreate(w, r, create)
		return
	}
	if len(key) > maxIdempotencyKey {
		writeError(w, apperrors.BadRequest("invalid_idempotency_key",
			"An Idempotency-Key is at most 128 characters."))
		return
	}

	// The body is read once here: it is hashed, then handed back to the handler.
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, badJSON("The request body could not be read."))
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))

	hash := requestHash(r, raw)
	claimed, err := s.deps.Idempotency.Claim(r.Context(), repo.IdempotencyRecord{
		Key:         key,
		Method:      r.Method,
		Path:        r.URL.Path,
		RequestHash: hash,
		CreatedAt:   clock.NowStamp(),
	})
	if err != nil {
		writeError(w, apperrors.Internal(err))
		return
	}
	if !claimed {
		s.replay(w, r, key, hash)
		return
	}

	status, body, err := create(r.Context())
	if err != nil {
		// Nothing was created, so the key stays free for a corrected request.
		if releaseErr := s.deps.Idempotency.Release(r.Context(), key); releaseErr != nil {
			slog.Error("releasing idempotency key", "key", key, "err", releaseErr)
		}
		writeError(w, err)
		return
	}

	encoded, err := json.Marshal(body)
	if err != nil {
		writeError(w, apperrors.Internal(err))
		return
	}
	if err := s.deps.Idempotency.Finish(r.Context(), key, status, string(encoded)); err != nil {
		// The row exists but cannot be replayed: a retry would get "in progress" and the
		// operator would have to look at the list.
		slog.Error("storing idempotent response", "key", key, "err", err)
	}
	writeRaw(w, status, encoded)
}

func (s *Server) replay(w http.ResponseWriter, r *http.Request, key, hash string) {
	existing, err := s.deps.Idempotency.Get(r.Context(), key)
	if err != nil {
		writeError(w, apperrors.Internal(err))
		return
	}

	switch {
	case existing == nil:
		writeError(w, apperrors.Conflict("idempotency_conflict", "That key is in use. Retry."))
	case existing.RequestHash != hash:
		writeError(w, apperrors.New(http.StatusUnprocessableEntity, "idempotency_key_reused",
			"That Idempotency-Key was already used for a different request."))
	case existing.Status == 0:
		writeError(w, apperrors.Conflict("idempotency_in_progress",
			"The first request with that key is still running."))
	default:
		w.Header().Set("Idempotent-Replay", "true")
		writeRaw(w, existing.Status, []byte(existing.Response))
	}
}

func runCreate(w http.ResponseWriter, r *http.Request, create createFunc) {
	status, body, err := create(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, status, body)
}

// requestHash ties a key to one intent: the same key with a different body must fail
// loudly rather than replay the wrong answer.
func requestHash(r *http.Request, body []byte) string {
	digest := sha256.New()
	digest.Write([]byte(r.Method))
	digest.Write([]byte{'\n'})
	digest.Write([]byte(r.URL.Path))
	digest.Write([]byte{'\n'})
	digest.Write(body)
	return hex.EncodeToString(digest.Sum(nil))
}
