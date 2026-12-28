package repo

import "context"

type Notifier struct {
	ID        string
	Name      string
	Kind      string // "ntfy" | "webhook"
	URL       string
	Topic     string
	TokenEnc  string
	Enabled   bool
	LastError string
	CreatedAt string
	UpdatedAt string
}

type NotifierRepo interface {
	List(ctx context.Context) ([]Notifier, error)
	Get(ctx context.Context, id string) (*Notifier, error)
	Create(ctx context.Context, notifier Notifier) error
	Update(ctx context.Context, notifier Notifier) error
	Delete(ctx context.Context, id string) error
	UpdateLastError(ctx context.Context, id, errText string) error
}
