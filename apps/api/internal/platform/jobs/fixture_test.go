//go:build integration

package jobs_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database/dbtest"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/logtest"
)

const (
	// simpleJob is a job whose data does not matter to the test.
	simpleJob = jobs.Type[string]("test.simple")

	// workerCount is the number of jobs that one runner runs at the same time.
	workerCount = 2

	// promptly is how soon something without a wait must end on a slow computer. It is
	// shorter than every wait and limit of the runner that it must not hit.
	promptly = 3 * time.Second

	receiveTimeout = 30 * time.Second
	cleanupTimeout = 20 * time.Second
)

// storedJob is the part of a row that the runner changes.
type storedJob struct {
	state      string
	errorText  *string
	startedAt  *time.Time
	finishedAt *time.Time
	attempt    int
	dueAt      time.Time
}

func readJob(t *testing.T, pool *pgxpool.Pool, id int64) storedJob {
	t.Helper()

	const query = `
		SELECT state, error, started_at, finished_at, attempt, due_at
		FROM jobs.job WHERE id = $1`

	var job storedJob
	row := pool.QueryRow(context.Background(), query, id)
	columns := []any{&job.state, &job.errorText, &job.startedAt, &job.finishedAt, &job.attempt, &job.dueAt}
	if err := row.Scan(columns...); err != nil {
		t.Fatal(err)
	}

	return job
}

func waitForState(t *testing.T, pool *pgxpool.Pool, id int64, state string) storedJob {
	t.Helper()

	dbtest.WaitFor(t, "a job to be "+state, func() bool { return readJob(t, pool, id).state == state })

	return readJob(t, pool, id)
}

// waitForRetry waits until this attempt has failed and the job waits for the next one.
func waitForRetry(t *testing.T, pool *pgxpool.Pool, id int64, attempt int) storedJob {
	t.Helper()

	return waitForAttempt(t, pool, id, "waiting", attempt)
}

func waitForAttempt(t *testing.T, pool *pgxpool.Pool, id int64, state string, attempt int) storedJob {
	t.Helper()

	dbtest.WaitFor(t, fmt.Sprintf("a job to be %s at attempt %d", state, attempt), func() bool {
		job := readJob(t, pool, id)
		return job.state == state && job.attempt == attempt
	})

	return readJob(t, pool, id)
}

// makeDue ends the wait of a job, or the claim of a running one.
func makeDue(t *testing.T, pool *pgxpool.Pool, id int64) {
	t.Helper()
	mustExec(t, pool, "UPDATE jobs.job SET due_at = now() WHERE id = $1", id)
}

func mustExec(t *testing.T, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()

	if _, err := pool.Exec(context.Background(), query, args...); err != nil {
		t.Fatal(err)
	}
}

func requireState(t *testing.T, pool *pgxpool.Pool, id int64, state string) {
	t.Helper()

	if got := readJob(t, pool, id).state; got != state {
		t.Fatalf("the job is %s, want %s", got, state)
	}
}

func mustAdd[D any](t *testing.T, db jobs.Queryer, jobType jobs.Type[D], data D) int64 {
	t.Helper()

	id, err := jobs.Add(context.Background(), db, jobType, data)
	if err != nil {
		t.Fatal(err)
	}

	return id
}

// startRunner runs jobs until the test ends, or until it stops the runner itself.
func startRunner(t *testing.T, pool *pgxpool.Pool, handlers jobs.Handlers) (*jobs.Runner, *logtest.Recorder) {
	t.Helper()
	logger, logs := logtest.New()
	runner := jobs.NewRunner(logger, pool, handlers)
	start(t, runner)

	return runner, logs
}

func start(t *testing.T, runner *jobs.Runner) {
	t.Helper()
	runner.Start(context.Background())

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		defer cancel()

		_ = runner.Stop(ctx)
	})
}

// ended returns a context whose time is already up.
func ended() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

func handlersFor(handle func(context.Context, string) error) jobs.Handlers {
	handlers := jobs.Handlers{}
	jobs.Handle(handlers, simpleJob, handle)

	return handlers
}

func succeed(context.Context, string) error { return nil }

// heldJob is a handler that reports its context when it starts, and then waits.
type heldJob struct {
	started chan context.Context
	finish  chan error
}

func newHeldJob() *heldJob {
	return &heldJob{started: make(chan context.Context, 1), finish: make(chan error, 1)}
}

// ignoreContext returns only when the test says so.
func (h *heldJob) ignoreContext(ctx context.Context, _ string) error {
	h.started <- ctx
	return <-h.finish
}

func (h *heldJob) respectContext(ctx context.Context, _ string) error {
	h.started <- ctx

	select {
	case err := <-h.finish:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// receive fails the test if nothing arrives.
func receive[T any](t *testing.T, channel <-chan T) T {
	t.Helper()

	select {
	case value := <-channel:
		return value
	case <-time.After(receiveTimeout):
		t.Fatal("waited too long for the other side")
		panic("unreachable")
	}
}

func openAgain(t *testing.T, url string) *pgxpool.Pool {
	t.Helper()

	pool, err := database.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close(pool) })

	return pool
}

func countState(t *testing.T, pool *pgxpool.Pool, state string) int {
	t.Helper()

	var n int
	const query = "SELECT count(*) FROM jobs.job WHERE state = $1"
	if err := pool.QueryRow(context.Background(), query, state).Scan(&n); err != nil {
		t.Fatal(err)
	}

	return n
}
