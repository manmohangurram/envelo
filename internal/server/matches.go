package server

import (
	"net/http"

	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/model"
	"github.com/mohan9182/envelo/internal/repo"
)

func (s *Server) handleListMatches(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	params, err := parsePage(query)
	if err != nil {
		writeError(w, err)
		return
	}
	filter := repo.MatchFilter{
		ParserID: query.Get("parser"),
		Status:   query.Get("status"),
		Limit:    params.Limit,
		Offset:   params.Offset,
		Cursor:   params.Cursor,
	}
	if params.Cursor != nil {
		filter.Limit = params.Limit + 1
	}

	rows, err := s.deps.Matches.List(r.Context(), filter)
	if err != nil {
		writeError(w, apperrors.Internal(err))
		return
	}
	total, err := s.deps.Matches.Count(r.Context(), filter)
	if err != nil {
		writeError(w, apperrors.Internal(err))
		return
	}

	rows, next, prev := paginate(rows, params, total, func(row repo.MatchRow) (string, string) {
		return row.CreatedAt, row.ID
	})
	views := make([]model.Match, 0, len(rows))
	for _, row := range rows {
		views = append(views, model.MatchView(row))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"matches":    views,
		"total":      total,
		"limit":      params.Limit,
		"offset":     params.Offset,
		"nextCursor": next,
		"prevCursor": prev,
	})
}

func (s *Server) handleGetMatch(w http.ResponseWriter, r *http.Request) {
	row, err := s.deps.Matches.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, apperrors.Internal(err))
		return
	}
	if row == nil {
		writeError(w, apperrors.NotFound("match_not_found", "That match does not exist."))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"match": model.MatchView(*row)})
}

// handleRetryMatch sends a failed delivery again, now, so the answer is real.
func (s *Server) handleRetryMatch(w http.ResponseWriter, r *http.Request) {
	outcome, err := s.deps.Delivery.Retry(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"delivery": outcome})
}
