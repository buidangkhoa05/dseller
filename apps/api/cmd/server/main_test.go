//go:build integration

package main

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestRunStopsCleanlyWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	err := run(ctx, slog.New(slog.DiscardHandler), env(map[string]string{
		"API_ADDR":     "127.0.0.1:0",
		"DATABASE_URL": os.Getenv("TEST_DATABASE_URL"),
	}))

	if err != nil {
		t.Fatalf("got %v", err)
	}
}

func TestRunReportsStartupFailures(t *testing.T) {
	tests := map[string]map[string]string{
		"no database URL":      {},
		"unreachable database": {"DATABASE_URL": "postgres://postgres@127.0.0.1:1/x"},
		"bad listen address":   {"DATABASE_URL": os.Getenv("TEST_DATABASE_URL"), "API_ADDR": "nowhere"},
	}
	for name, values := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()

			if err := run(ctx, slog.New(slog.DiscardHandler), env(values)); err == nil {
				t.Fatal("want an error")
			}
		})
	}
}
