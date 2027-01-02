//go:build integration

package main

import (
	"context"
	"crypto/rand"
	"math"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database/dbtest"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/logtest"
)

const (
	// startTimeout ends a test whose server neither starts nor fails.
	startTimeout = 30 * time.Second

	// killDelay is how long Docker waits after the stop signal before it kills.
	killDelay = 10 * time.Second
)

// program is a run of the server in the background.
type program struct {
	stop   context.CancelFunc
	result chan error
	logs   *logtest.Recorder
}

func start(t *testing.T, databaseURL, addr string) *program {
	t.Helper()
	ctx, stop := context.WithTimeout(context.Background(), startTimeout)
	t.Cleanup(stop)

	logger, logs := logtest.New()
	env := map[string]string{
		"API_ADDR":     addr,
		"DATABASE_URL": databaseURL,
		// Nothing listens there: the server must start without storage.
		"S3_ENDPOINT":   "http://127.0.0.1:1",
		"S3_REGION":     "us-east-1",
		"S3_BUCKET":     "unused",
		"S3_ACCESS_KEY": "unused",
		"S3_SECRET_KEY": rand.Text(),
	}

	started := &program{stop: stop, result: make(chan error, 1), logs: logs}

	go func() { started.result <- run(ctx, logger, func(key string) string { return env[key] }) }()

	return started
}

// stopWhenListening returns the error the program ends with.
func (p *program) stopWhenListening(t *testing.T) error {
	t.Helper()

	dbtest.WaitFor(t, "the server to listen", func() bool {
		return len(p.result) > 0 || len(p.logs.Lines(t, "listening")) == 1
	})

	p.stop()

	return <-p.result
}

func databaseURL(pool *pgxpool.Pool) string { return pool.Config().ConnString() }

func countTables(t *testing.T, pool *pgxpool.Pool, name string) int {
	t.Helper()

	const query = `
		SELECT count(*) FROM information_schema.tables
		WHERE table_schema = 'jobs' AND table_name = $1`

	var n int
	if err := pool.QueryRow(context.Background(), query, name).Scan(&n); err != nil {
		t.Fatal(err)
	}

	return n
}

func TestRunCreatesTheJobTableAndStartsAgain(t *testing.T) {
	pool := dbtest.New(t)

	for range 2 {
		server := start(t, databaseURL(pool), "127.0.0.1:0")
		if err := server.stopWhenListening(t); err != nil {
			t.Fatalf("got %v", err)
		}

		if countTables(t, pool, "job") != 1 {
			t.Fatal("the job table is missing")
		}
	}
}

func TestStartedServerLimitsItsMemory(t *testing.T) {
	useMemoryLimit(t, math.MaxInt64)

	if err := start(t, databaseURL(dbtest.New(t)), "127.0.0.1:0").stopWhenListening(t); err != nil {
		t.Fatal(err)
	}

	if got := currentMemoryLimit(); got != plannedLimit {
		t.Errorf("got %d, want %d", got, plannedLimit)
	}
}

func TestTwoServersStartTogether(t *testing.T) {
	pool := dbtest.New(t)
	first := start(t, databaseURL(pool), "127.0.0.1:0")
	second := start(t, databaseURL(pool), "127.0.0.1:0")

	for _, server := range []*program{first, second} {
		if err := server.stopWhenListening(t); err != nil {
			t.Errorf("got %v", err)
		}
	}

	var applied int
	const countApplied = "SELECT count(*) FROM jobs.goose_db_version WHERE version_id = 1"
	if err := pool.QueryRow(context.Background(), countApplied).Scan(&applied); err != nil {
		t.Fatal(err)
	}

	if applied != 1 {
		t.Fatalf("migration 1 recorded %d times, want once", applied)
	}
}

func TestRunReportsStartupFailures(t *testing.T) {
	working := databaseURL(dbtest.New(t))

	tests := map[string]struct{ databaseURL, addr, reason string }{
		"no database URL":      {reason: "DATABASE_URL is not set"},
		"unreachable database": {databaseURL: "postgres://postgres@127.0.0.1:1/x", reason: "reach database"},
		"bad listen address":   {databaseURL: working, addr: "nowhere", reason: "listen"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			err := start(t, test.databaseURL, test.addr).stopWhenListening(t)

			if err == nil || !strings.Contains(err.Error(), test.reason) {
				t.Fatalf("got %v, want an error about %q", err, test.reason)
			}
		})
	}
}

// The port is taken, too, so the error shows that the server migrates before it
// listens.
func TestRunStopsWhenAMigrationFails(t *testing.T) {
	pool := dbtest.New(t)
	if _, err := pool.Exec(context.Background(), "CREATE SCHEMA jobs CREATE TABLE job ()"); err != nil {
		t.Fatal(err)
	}

	err := start(t, databaseURL(pool), takenAddress(t)).stopWhenListening(t)

	if err == nil || !strings.Contains(err.Error(), "migrate jobs") {
		t.Fatalf("got %v, want the error of the migration", err)
	}
}

func TestTakenPortLeavesJobsWaiting(t *testing.T) {
	pool := newJobDatabase(t)
	id := addJob(t, pool)

	err := start(t, databaseURL(pool), takenAddress(t)).stopWhenListening(t)

	if err == nil || !strings.Contains(err.Error(), "listen") {
		t.Fatalf("got %v, want an error about listening", err)
	}

	requireJobState(t, pool, id, "waiting")
}

func TestServerRunsJobs(t *testing.T) {
	pool := newJobDatabase(t)
	id := addJob(t, pool)
	server := start(t, databaseURL(pool), "127.0.0.1:0")

	// It fails, because the server has no handler yet, and waits for the next attempt.
	const query = `
		SELECT EXISTS (SELECT FROM jobs.job
		WHERE id = $1 AND state = 'waiting' AND attempt = 1 AND error IS NOT NULL)`

	dbtest.WaitFor(t, "the job to fail once", func() bool {
		var hasFailed bool
		if err := pool.QueryRow(context.Background(), query, id).Scan(&hasFailed); err != nil {
			t.Fatal(err)
		}

		return hasFailed
	})

	if err := server.stopWhenListening(t); err != nil {
		t.Fatal(err)
	}
}

// takenAddress is in use until the test ends.
func takenAddress(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	return listener.Addr().String()
}

func TestStopDuringAMigrationWithASilentDatabase(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)

	// Creating the same schema in an open transaction makes the migration wait.
	blocker, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = blocker.Rollback(ctx) })

	if _, err := blocker.Exec(ctx, "CREATE SCHEMA jobs"); err != nil {
		t.Fatal(err)
	}

	proxy := dbtest.NewProxy(t, pool)
	server := start(t, proxy.URL, "127.0.0.1:0")
	dbtest.WaitFor(t, "the migration to wait", func() bool { return isSchemaBlocked(t, pool) })

	proxy.SetSilent(true)
	stopped := time.Now()
	server.stop()

	if err := <-server.result; err == nil {
		t.Fatal("want an error")
	}

	if took := time.Since(stopped); took > killDelay/2 {
		t.Fatalf("stopping took %v", took)
	}
}

func isSchemaBlocked(t *testing.T, pool *pgxpool.Pool) bool {
	t.Helper()

	const query = `
		SELECT EXISTS (SELECT FROM pg_stat_activity
		WHERE datname = current_database() AND wait_event_type = 'Lock'
		  AND query LIKE 'CREATE SCHEMA%')`

	var blocked bool
	if err := pool.QueryRow(context.Background(), query).Scan(&blocked); err != nil {
		t.Fatal(err)
	}

	return blocked
}
