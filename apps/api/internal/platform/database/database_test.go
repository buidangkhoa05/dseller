//go:build integration

package database_test

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database/dbtest"
)

func migration(sql string) fstest.MapFS {
	return fstest.MapFS{"00001_init.sql": {Data: []byte("-- +goose Up\n" + sql)}}
}

func TestMigrateKeepsEachModuleInItsOwnSchema(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)

	// Both modules use version 1 and the same table name, and must not collide.
	for _, schema := range []string{"catalog", "pricing"} {
		migrateTwice(t, pool, schema)
	}

	const countTables = `
		SELECT count(*) FROM information_schema.tables
		WHERE table_schema IN ('catalog', 'pricing')
		  AND table_name IN ('item', 'goose_db_version')`

	var tables int
	if err := pool.QueryRow(ctx, countTables).Scan(&tables); err != nil {
		t.Fatal(err)
	}

	if tables != 4 {
		t.Fatalf("got %d tables, want 4", tables)
	}
}

// migrateTwice also checks that running the same migrations again does nothing.
func migrateTwice(t *testing.T, pool *pgxpool.Pool, schema string) {
	t.Helper()
	files := migration("CREATE TABLE " + schema + ".item (id int);")

	for range 2 {
		if err := database.Migrate(context.Background(), pool, schema, files); err != nil {
			t.Fatalf("migrate %s: %v", schema, err)
		}
	}
}

func TestMigrateReportsBadSQL(t *testing.T) {
	pool := dbtest.New(t)
	files := migration("CREATE TABLEX;")

	err := database.Migrate(context.Background(), pool, "catalog", files)

	if err == nil {
		t.Fatal("want an error")
	}
}
