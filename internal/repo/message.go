package repo

import "context"

// Message is a stored envelope. There is no body column, by design.
type Message struct {
	ID          string
	MailboxID   string
	Folder      string
	UIDValidity uint32
	UID         uint32
	MessageID   string
	From        string
	To          string
	Cc          string
	Subject     string
	SentAt      string
	ReceivedAt  string
	StoredAt    string
	// EvaluatedAt is empty until the evaluator has run over this envelope.
	EvaluatedAt string
}

type MessageFilter struct {
	MailboxID string
	Query     string
	Limit     int
	Offset    int
	Cursor    *Cursor
}

type MessageRepo interface {
	// Insert reports false when the same (mailbox, folder, epoch, uid) is already
	// stored, so a re-poll is idempotent.
	Insert(ctx context.Context, message Message) (bool, error)
	List(ctx context.Context, filter MessageFilter) ([]Message, error)
	Count(ctx context.Context, filter MessageFilter) (int, error)
	Get(ctx context.Context, id string) (*Message, error)
	DeleteBefore(ctx context.Context, storedBefore string) (int, error)
	// PendingForEval returns stored envelopes in one folder and epoch the evaluator
	// has not seen yet, oldest first; it makes a crash between storing and evaluating
	// recoverable.
	PendingForEval(ctx context.Context, mailboxID, folder string, uidValidity uint32, limit int) ([]Message, error)
	MarkEvaluated(ctx context.Context, id, stamp string) error
	// ResetEvaluated makes stored envelopes pending again, so a parser saved after
	// the mail arrived still gets to evaluate it.
	ResetEvaluated(ctx context.Context, mailboxIDs []string) (int, error)
}
