//go:build integration

package jobs_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database/dbtest"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
)

const (
	maxDataBytes = 65_536

	// secret stands for seller data, which no error or log line may show.
	secret = "Bánh tráng trộn 25.000đ"
)

// newDatabase returns an empty database with the job table.
func newDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := dbtest.New(t)

	if err := jobs.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}

	return pool
}

func countJobs(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()

	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM jobs.job").Scan(&n); err != nil {
		t.Fatal(err)
	}

	return n
}

// secretError is a type whose JSON cannot be made and whose error shows the data.
type secretError struct{}

func (secretError) MarshalJSON() ([]byte, error) { return nil, errors.New(secret) }

// add hides the type of the data, so that one table can hold several.
func add[D any](jobType jobs.Type[D], data D) func(*pgxpool.Pool) error {
	return func(pool *pgxpool.Pool) error {
		_, err := jobs.Add(context.Background(), pool, jobType, data)
		return err
	}
}

func TestAddRefusesBadJobs(t *testing.T) {
	pool := newDatabase(t)
	quotes := len(`""`)

	tests := map[string]func(*pgxpool.Pool) error{
		"empty type":                  add(jobs.Type[string](""), secret),
		"one byte too much":           add(jobs.Type[string]("t"), strings.Repeat("a", maxDataBytes-quotes+1)),
		"not possible in JSON":        add(jobs.Type[func()]("t"), func() {}),
		"error that shows the data":   add(jobs.Type[secretError]("t"), secretError{}),
		"too much after replacements": add(jobs.Type[json.RawMessage]("t"), quoted(strings.Repeat("\xffa", maxDataBytes/3))),
	}

	for name, addJob := range tests {
		t.Run(name, func(t *testing.T) {
			err := addJob(pool)
			if err == nil {
				t.Fatal("want an error")
			}

			if strings.Contains(err.Error(), secret) {
				t.Fatalf("the error shows the data: %v", err)
			}
		})
	}

	if n := countJobs(t, pool); n != 0 {
		t.Fatalf("%d jobs were added", n)
	}
}

// quoted makes a JSON string without checking the text, as a type's own MarshalJSON can.
func quoted(text string) json.RawMessage { return json.RawMessage(`"` + text + `"`) }

func TestAddAcceptsTheLargestData(t *testing.T) {
	pool := newDatabase(t)
	largest := strings.Repeat("a", maxDataBytes-len(`""`))

	if err := add(jobs.Type[string]("t"), largest)(pool); err != nil {
		t.Fatal(err)
	}

	if n := countJobs(t, pool); n != 1 {
		t.Fatalf("got %d jobs, want 1", n)
	}
}

func TestAddReplacesInvalidUTF8(t *testing.T) {
	tests := map[string]func(*pgxpool.Pool) error{
		"string":   add(jobs.Type[string]("t"), "a\xffb"),
		"raw JSON": add(jobs.Type[json.RawMessage]("t"), quoted("a\xffb")),
	}

	for name, addJob := range tests {
		t.Run(name, func(t *testing.T) {
			pool := newDatabase(t)
			if err := addJob(pool); err != nil {
				t.Fatal(err)
			}

			var text string
			err := pool.QueryRow(context.Background(), "SELECT data #>> '{}' FROM jobs.job").Scan(&text)
			if err != nil {
				t.Fatal(err)
			}

			if text != "a\uFFFDb" {
				t.Fatalf("stored %q", text)
			}
		})
	}
}

func TestAddBelongsToTheCallersTransaction(t *testing.T) {
	ctx := context.Background()
	pool := newDatabase(t)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := jobs.Add(ctx, tx, jobs.Type[string]("t"), "data"); err != nil {
		t.Fatal(err)
	}

	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	if n := countJobs(t, pool); n != 0 {
		t.Fatal("the job outlived the transaction")
	}
}
