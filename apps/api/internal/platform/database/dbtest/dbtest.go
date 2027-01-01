//go:build integration

// Package dbtest gives each integration test its own empty database.
package dbtest

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database"
)

// New creates a database on the server in TEST_DATABASE_URL, drops it when the
// test ends, and fails the test if the variable is not set.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	serverURL, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil || serverURL.Host == "" {
		t.Fatal("TEST_DATABASE_URL must be a postgres:// URL")
	}

	admin, err := pgx.Connect(ctx, serverURL.String())
	if err != nil {
		t.Fatalf("connect to test server: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close(ctx) })

	name := "test_" + strings.ToLower(rand.Text())
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("drop test database: %v", err)
		}
	})

	serverURL.Path = "/" + name
	pool, err := database.Open(ctx, serverURL.String())
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(pool.Close)

	return pool
}
