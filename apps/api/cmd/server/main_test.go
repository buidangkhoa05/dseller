//go:build integration

package main

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"
)

// runWith runs the server with the given environment until it fails or the
// timeout cancels it.
func runWith(t *testing.T, timeout time.Duration, env map[string]string) error {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return run(ctx, slog.New(slog.DiscardHandler), func(key string) string { return env[key] })
}

func TestRunStopsCleanlyWhenCancelled(t *testing.T) {
	err := runWith(t, 500*time.Millisecond, map[string]string{
		"API_ADDR":     "127.0.0.1:0",
		"DATABASE_URL": os.Getenv("TEST_DATABASE_URL"),
	})

	if err != nil {
		t.Fatalf("got %v", err)
	}
}

func TestRunReportsStartupFailures(t *testing.T) {
	reachable := os.Getenv("TEST_DATABASE_URL")

	tests := map[string]map[string]string{
		"no database URL":      {},
		"unreachable database": {"DATABASE_URL": "postgres://postgres@127.0.0.1:1/x"},
		"bad listen address":   {"DATABASE_URL": reachable, "API_ADDR": "nowhere"},
	}

	for name, env := range tests {
		t.Run(name, func(t *testing.T) {
			if err := runWith(t, 20*time.Second, env); err == nil {
				t.Fatal("want an error")
			}
		})
	}
}
