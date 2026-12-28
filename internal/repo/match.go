package repo

import "context"

// Match is one parser's verdict on one message: DELIVERED, or a failure with a reason.
// Nothing is dropped.
type Match struct {
	ID            string
	ParserID      string
	MessageID     string
	TemplateID    string
	Status        string
	Document      string // JSON object, exactly as delivered
	Tied          bool
	TiedWith      string // JSON array of template names that also completed
	Diagnostics   string // JSON array of extract.Failure
	Attempts      int
	LastError     string
	NextAttemptAt string
	DeliveredAt   string
	CreatedAt     string
}

// MatchRow carries what a list needs to show without a second query.
type MatchRow struct {
	Match
	ParserName  string
	Subject     string
	From        string
	ReceivedAt  string
	Folder      string
	MailboxID   string
	MailboxName string
}

type MatchFilter struct {
	ParserID string
	Status   string
	Limit    int
	Offset   int
	Cursor   *Cursor
}

// Delivery is the join a delivery attempt needs: the document, the payload template
// that names it, and the notifier it goes to.
type Delivery struct {
	MatchID         string
	Status          string
	Attempts        int
	ParserID        string
	ParserName      string
	PayloadTemplate string
	NotifierID      string
	Document        string
	MessageID       string
	MessageMail     string
	From            string
	To              string
	Cc              string
	Subject         string
	SentAt          string
	ReceivedAt      string
	Mailbox         string
	Folder          string
	UID             uint32
}

type MatchRepo interface {
	// Insert reports false when this parser already has a match for the message.
	Insert(ctx context.Context, match Match) (bool, error)
	List(ctx context.Context, filter MatchFilter) ([]MatchRow, error)
	Count(ctx context.Context, filter MatchFilter) (int, error)
	Get(ctx context.Context, id string) (*MatchRow, error)
	// ListDue returns matches whose backoff has elapsed, oldest first.
	ListDue(ctx context.Context, before string, limit int) ([]Delivery, error)
	GetDelivery(ctx context.Context, id string) (*Delivery, error)
	MarkDelivered(ctx context.Context, id, stamp string) error
	MarkRetry(ctx context.Context, id string, attempts int, nextAttemptAt, lastError string) error
	MarkFailed(ctx context.Context, id string, attempts int, lastError string) error
	// Requeue reopens a failed delivery for one manual attempt, leases the match so the
	// background loop leaves it alone, and resets the retry counter.
	Requeue(ctx context.Context, id, leaseUntil string) error
}
