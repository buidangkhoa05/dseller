// Package jobs runs work in the background: jobs are rows in PostgreSQL, and every
// server takes those that have been due longest.
package jobs

import (
	"context"
	"embed"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database"
)

const schema = "jobs"

//go:embed migrations/*.sql
var migrations embed.FS

// Migrate creates or updates the job table.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	return database.Migrate(ctx, pool, schema, migrations)
}
