package repo

import "context"

// SettingsRepo stores instance settings as key/value text; the service owns the types.
type SettingsRepo interface {
	All(ctx context.Context) (map[string]string, error)
	Set(ctx context.Context, key, value string) error
}
