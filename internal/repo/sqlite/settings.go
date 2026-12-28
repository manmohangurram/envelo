package sqlite

import (
	"context"
	"fmt"

	"github.com/mohan9182/envelo/internal/db"
)

type SettingsRepo struct {
	dbs *db.DBs
}

func NewSettingsRepo(dbs *db.DBs) *SettingsRepo {
	return &SettingsRepo{dbs: dbs}
}

func (r *SettingsRepo) All(ctx context.Context) (map[string]string, error) {
	rows, err := r.dbs.Read.QueryContext(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return nil, fmt.Errorf("reading settings: %w", err)
	}
	defer rows.Close()

	settings := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("reading settings: %w", err)
		}
		settings[key] = value
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading settings: %w", err)
	}
	return settings, nil
}

func (r *SettingsRepo) Set(ctx context.Context, key, value string) error {
	if _, err := r.dbs.Write.ExecContext(ctx, `INSERT INTO settings (key, value)
		VALUES (?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`, key, value); err != nil {
		return fmt.Errorf("saving setting %s: %w", key, err)
	}
	return nil
}
