package repo

// CursorDirection is which way a keyset page walks from its edge row in the
// list's own ordering: Next is forward, Prev is backward.
type CursorDirection string

const (
	CursorNext CursorDirection = "next"
	CursorPrev CursorDirection = "prev"
)

// Cursor is a stateless page position on a list's (sort key, id) ordering.
// Lists always return display order.
type Cursor struct {
	Key       string
	ID        string
	Direction CursorDirection
}
