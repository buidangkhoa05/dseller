//go:build integration

package database_test

import (
	"context"
	"testing"
	"testing/fstest"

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
		files := migration("CREATE TABLE " + schema + ".item (id int);")
		for range 2 { // running again must be a no-op
			if err := database.Migrate(ctx, pool, schema, files); err != nil {
				t.Fatalf("migrate %s: %v", schema, err)
			}
		}
	}

	var tables int
	err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables
		WHERE table_schema IN ('catalog', 'pricing') AND table_name IN ('item', 'goose_db_version')`).Scan(&tables)
	if err != nil {
		t.Fatal(err)
	}
	if tables != 4 {
		t.Fatalf("got %d tables, want 4", tables)
	}
}

func TestMigrateReportsBadSQL(t *testing.T) {
	err := database.Migrate(context.Background(), dbtest.New(t), "catalog", migration("CREATE TABLEX;"))
	if err == nil {
		t.Fatal("want an error")
	}
}
