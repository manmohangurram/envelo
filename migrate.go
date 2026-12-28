// Package migrate embeds the SQLite schema so the binary is self-contained.
// The single baseline lives in internal/db/migrations; later changes are added
// as numbered *.up.sql files and applied in order by internal/db.
package migrate

import "embed"

//go:embed internal/db/migrations/*.up.sql
var MigrationsFS embed.FS
