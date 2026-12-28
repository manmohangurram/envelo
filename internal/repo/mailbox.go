package repo

import "context"

// Mailbox is one IMAP account. PasswordEnc holds an enc:v1: value; the plain
// password never reaches this type except through the service that encrypts it.
type Mailbox struct {
	ID              string
	Label           string
	Host            string
	Port            int
	TLS             string
	Username        string
	PasswordEnc     string
	Folders         []string
	PollIntervalSec int
	Enabled         bool
	LastPolledAt    string
	LastError       string
	CreatedAt       string
	UpdatedAt       string
}

type MailboxRepo interface {
	List(ctx context.Context) ([]Mailbox, error)
	Get(ctx context.Context, id string) (*Mailbox, error)
	Create(ctx context.Context, mailbox Mailbox) error
	Update(ctx context.Context, mailbox Mailbox) error
	Delete(ctx context.Context, id string) error
	// UpdatePollSummary refreshes the two columns the mailbox card shows; the
	// per-folder cursors live in FolderStateRepo.
	UpdatePollSummary(ctx context.Context, id, polledAt, errText string) error
}
