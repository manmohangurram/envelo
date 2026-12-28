package repo

import "context"

// IdempotencyRecord is one client-chosen key and the answer it produced. A
// Status of 0 means the first request has not finished yet.
type IdempotencyRecord struct {
	Key         string
	Method      string
	Path        string
	RequestHash string
	Status      int
	Response    string
	CreatedAt   string
}

type IdempotencyRepo interface {
	// Claim reserves the key. It reports false when the key is already reserved,
	// which is how two concurrent retries resolve to one creation.
	Claim(ctx context.Context, record IdempotencyRecord) (bool, error)
	Get(ctx context.Context, key string) (*IdempotencyRecord, error)
	Finish(ctx context.Context, key string, status int, response string) error
	// Release frees a key whose request created nothing, so the client can
	// correct the request and reuse it.
	Release(ctx context.Context, key string) error
	DeleteBefore(ctx context.Context, before string) (int, error)
}
