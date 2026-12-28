package server

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"

	apperrors "github.com/mohan9182/envelo/internal/errors"
	"github.com/mohan9182/envelo/internal/repo"
)

type pageParams struct {
	Limit  int
	Offset int
	Cursor *repo.Cursor
}

type cursorToken struct {
	Key string `json:"k"`
	ID  string `json:"i"`
	Dir string `json:"d"`
}

// parsePage resolves the window from query. A cursor wins over offset; an
// unreadable cursor is a client error, never a silent fallback.
func parsePage(query url.Values) (pageParams, error) {
	limit := intDefault(query.Get("limit"), defaultPageSize)
	if limit < 1 {
		limit = defaultPageSize
	}
	if limit > maxPageSize {
		limit = maxPageSize
	}

	if raw := query.Get("cursor"); raw != "" {
		cursor, err := decodeCursor(raw)
		if err != nil {
			return pageParams{}, apperrors.BadRequest("invalid_cursor", "That page cursor is not valid.")
		}
		return pageParams{Limit: limit, Cursor: cursor}, nil
	}

	offset := intDefault(query.Get("offset"), 0)
	if offset < 0 {
		offset = 0
	}
	return pageParams{Limit: limit, Offset: offset}, nil
}

func encodeCursor(key, id string, direction repo.CursorDirection) string {
	raw, _ := json.Marshal(cursorToken{Key: key, ID: id, Dir: string(direction)})
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeCursor(raw string) (*repo.Cursor, error) {
	if len(raw) > 512 {
		return nil, errors.New("cursor too long")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, err
	}
	var token cursorToken
	if err := json.Unmarshal(decoded, &token); err != nil {
		return nil, err
	}
	direction := repo.CursorDirection(token.Dir)
	if token.Key == "" || token.ID == "" ||
		(direction != repo.CursorNext && direction != repo.CursorPrev) {
		return nil, errors.New("invalid cursor fields")
	}
	return &repo.Cursor{Key: token.Key, ID: token.ID, Direction: direction}, nil
}

// paginate trims the limit+1 cursor fetch and derives the next/prev tokens.
// rows arrive in display order (newest first); offset mode already fits the limit.
func paginate[T any](
	rows []T,
	params pageParams,
	total int,
	keys func(T) (string, string),
) ([]T, *string, *string) {
	var next, prev *string
	cursorOf := func(row T, direction repo.CursorDirection) *string {
		key, id := keys(row)
		token := encodeCursor(key, id, direction)
		return &token
	}

	if params.Cursor == nil {
		if params.Offset+len(rows) < total && len(rows) > 0 {
			next = cursorOf(rows[len(rows)-1], repo.CursorNext)
		}
		if params.Offset > 0 && len(rows) > 0 {
			prev = cursorOf(rows[0], repo.CursorPrev)
		}
		return rows, next, prev
	}

	hasMore := len(rows) > params.Limit
	if params.Cursor.Direction == repo.CursorPrev {
		if hasMore {
			rows = rows[len(rows)-params.Limit:]
		}
	} else if hasMore {
		rows = rows[:params.Limit]
	}
	if len(rows) == 0 {
		return rows, nil, nil
	}

	switch params.Cursor.Direction {
	case repo.CursorPrev:
		next = cursorOf(rows[len(rows)-1], repo.CursorNext)
		if hasMore {
			prev = cursorOf(rows[0], repo.CursorPrev)
		}
	default:
		prev = cursorOf(rows[0], repo.CursorPrev)
		if hasMore {
			next = cursorOf(rows[len(rows)-1], repo.CursorNext)
		}
	}
	return rows, next, prev
}
