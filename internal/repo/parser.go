package repo

import "context"

// Parser is the unit that turns matching mail into a document. Fields fix the
// document's keys; conditions decide which mail is offered; templates extract.
type Parser struct {
	ID              string
	Name            string
	Enabled         bool
	NotifierID      string
	ConditionsMode  string // "ALL" | "ANY"
	State           string // "OK" | "INCOMPLETE" | "NO_TEMPLATES"
	PayloadTemplate string
	MailboxIDs      []string
	Fields          []ParserField
	Conditions      []ParserCondition
	Templates       []ParserTemplate
	CreatedAt       string
	UpdatedAt       string
}

type ParserField struct {
	ID       string
	Key      string
	Type     string
	Position int
}

type ParserCondition struct {
	ID       string
	Field    string
	Operator string
	Value    string
	Position int
}

type ParserTemplate struct {
	ID            string
	Name          string
	Segments      string // JSON array of extract.Segment
	Complete      bool
	LastMatchedAt string
	MatchCount    int
	CreatedAt     string
}

type ParserFilter struct {
	Limit  int
	Offset int
	Cursor *Cursor
}

type ParserRepo interface {
	List(ctx context.Context, filter ParserFilter) ([]Parser, error)
	Count(ctx context.Context, filter ParserFilter) (int, error)
	Get(ctx context.Context, id string) (*Parser, error)
	Create(ctx context.Context, parser Parser) error
	Update(ctx context.Context, parser Parser) error
	Delete(ctx context.Context, id string) error
}
