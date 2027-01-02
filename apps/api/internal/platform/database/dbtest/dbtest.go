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
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database"
)

const (
	serverURLVariable = "TEST_DATABASE_URL"

	waitLimit    = 30 * time.Second
	waitInterval = 10 * time.Millisecond
)

// New creates a database on the server in TEST_DATABASE_URL, drops it when the
// test ends, and fails the test if the variable is not set.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()

	serverURL, err := url.Parse(os.Getenv(serverURLVariable))
	if err != nil || serverURL.Host == "" {
		t.Fatalf("%s must be a postgres:// URL", serverURLVariable)
	}

	serverURL.Path = "/" + createDatabase(t, serverURL.String())

	pool, err := database.Open(context.Background(), serverURL.String())
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { database.Close(pool) }) // pool.Close waits for ever for an open transaction

	return pool
}

// createDatabase makes an empty database with a random name and returns it.
func createDatabase(t *testing.T, serverURL string) string {
	t.Helper()
	ctx := context.Background()

	admin, err := pgx.Connect(ctx, serverURL)
	if err != nil {
		t.Fatalf("connect to test server: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close(ctx) })

	name := "test_" + strings.ToLower(rand.Text())
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	t.Cleanup(func() { dropDatabase(t, admin, name) })

	return name
}

func dropDatabase(t *testing.T, admin *pgx.Conn, name string) {
	t.Helper()

	_, err := admin.Exec(context.Background(), "DROP DATABASE "+name+" WITH (FORCE)")
	if err != nil {
		t.Errorf("drop test database: %v", err)
	}
}

// WaitFor checks the condition until it is true, and fails the test if that
// takes too long. The description completes "waited too long for ...".
func WaitFor(t *testing.T, description string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)

	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("waited too long for %s", description)
		}

		time.Sleep(waitInterval)
	}
}
