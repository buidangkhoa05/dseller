//go:build integration

package jobs_test

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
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

	cleanupTimeout = 20 * time.Second
)

// storedJob is the part of a row that the runner changes.
type storedJob struct {
	state      string
	errorText  *string
	startedAt  *time.Time
	finishedAt *time.Time
}

func readJob(t *testing.T, pool *pgxpool.Pool, id int64) storedJob {
	t.Helper()

	const query = "SELECT state, error, started_at, finished_at FROM jobs.job WHERE id = $1"

	var job storedJob
	row := pool.QueryRow(context.Background(), query, id)
	err := row.Scan(&job.state, &job.errorText, &job.startedAt, &job.finishedAt)
	if err != nil {
		t.Fatal(err)
	}

	return job
}

func waitForState(t *testing.T, pool *pgxpool.Pool, id int64, state string) storedJob {
	t.Helper()

	dbtest.WaitFor(t, "a job to be "+state, func() bool { return readJob(t, pool, id).state == state })

	return readJob(t, pool, id)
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
	runner.Start(context.Background())

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		defer cancel()

		_ = runner.Stop(ctx)
	})

	return runner, logs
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

func TestHandlerGetsTheDataUnchanged(t *testing.T) {
	type order struct {
		Name  string
		Price int64
	}

	const orderJob = jobs.Type[order]("test.order")
	sent := order{Name: "Bánh \"mì\"\r\n\t\x00 <&> \u2028", Price: math.MaxInt64}

	pool := newDatabase(t)
	received := make(chan order, 1)
	handlers := jobs.Handlers{}
	jobs.Handle(handlers, orderJob, func(_ context.Context, data order) error {
		received <- data
		return nil
	})

	id := mustAdd(t, pool, orderJob, sent)
	startRunner(t, pool, handlers)
	job := waitForState(t, pool, id, "succeeded")

	if got := <-received; got != sent {
		t.Errorf("got %+v, want %+v", got, sent)
	}

	if job.startedAt == nil || job.finishedAt == nil || job.errorText != nil {
		t.Errorf("got %+v, want both times and no error", job)
	}
}

func TestEachJobRunsOnceWithTwoRunners(t *testing.T) {
	const jobCount = 100
	countJob := jobs.Type[int]("test.count")
	pool := newDatabase(t)

	for number := range jobCount {
		mustAdd(t, pool, countJob, number)
	}

	var mu sync.Mutex
	runs := map[int]int{}
	handlers := jobs.Handlers{}
	jobs.Handle(handlers, countJob, func(_ context.Context, number int) error {
		mu.Lock()
		defer mu.Unlock()
		runs[number]++

		return nil
	})

	startRunner(t, pool, handlers)
	startRunner(t, openAgain(t, pool.Config().ConnString()), handlers)

	dbtest.WaitFor(t, "all jobs to finish", func() bool { return countState(t, pool, "succeeded") == jobCount })

	mu.Lock()
	defer mu.Unlock()

	for number := range jobCount {
		if runs[number] != 1 {
			t.Errorf("job %d ran %d times", number, runs[number])
		}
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

func TestJobInAnOpenTransactionWaitsForTheCommit(t *testing.T) {
	ctx := context.Background()
	pool := newDatabase(t)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	first := mustAdd(t, tx, simpleJob, "open transaction")
	second := mustAdd(t, pool, simpleJob, "committed")
	startRunner(t, pool, handlersFor(succeed))

	waitForState(t, pool, second, "succeeded")

	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	job := waitForState(t, pool, first, "succeeded")
	if job.startedAt.Before(*readJob(t, pool, second).finishedAt) {
		t.Fatal("the job started before the commit")
	}
}

func TestLockedJobDoesNotBlockTheNextOne(t *testing.T) {
	ctx := context.Background()
	pool := newDatabase(t)
	locked := mustAdd(t, pool, simpleJob, "locked")
	next := mustAdd(t, pool, simpleJob, "next")

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "SELECT FROM jobs.job WHERE id = $1 FOR UPDATE", locked); err != nil {
		t.Fatal(err)
	}

	startRunner(t, pool, handlersFor(succeed))

	waitForState(t, pool, next, "succeeded")
	requireState(t, pool, locked, "waiting")
}

func TestHandlersAddedAfterwardsAreIgnored(t *testing.T) {
	pool := newDatabase(t)
	handlers := jobs.Handlers{}
	logger, _ := logtest.New()
	runner := jobs.NewRunner(logger, pool, handlers)
	jobs.Handle(handlers, simpleJob, succeed)

	id := mustAdd(t, pool, simpleJob, "data")
	runner.Start(context.Background())
	waitForState(t, pool, id, "failed")

	if err := runner.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRunnerContinuesAfterItsConnectionsEnded(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	startRunner(t, openAgain(t, pool.Config().ConnString()), handlersFor(succeed))
	waitForState(t, pool, mustAdd(t, pool, simpleJob, "before"), "succeeded")

	endOtherConnections(t, pool)

	waitForState(t, pool, mustAdd(t, pool, simpleJob, "after"), "succeeded")
}

func endOtherConnections(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	const end = `
		SELECT pg_terminate_backend(pid) FROM pg_stat_activity
		WHERE datname = current_database() AND pid <> pg_backend_pid()`

	if _, err := pool.Exec(context.Background(), end); err != nil {
		t.Fatal(err)
	}
}

// Takes the real 5 seconds of a claim, and the 5 seconds of the pause after it.
func TestRunnerContinuesAfterTheDatabaseFellSilent(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	proxy := dbtest.NewProxy(t, pool)
	_, logs := startRunner(t, openAgain(t, proxy.URL), handlersFor(succeed))
	waitForState(t, pool, mustAdd(t, pool, simpleJob, "before"), "succeeded")

	proxy.SetSilent(true)
	dbtest.WaitFor(t, "a claim to give up", func() bool { return len(logs.Lines(t, "taking a job failed")) > 0 })

	// Added only now: a claim sent just before the silence could take it and lose the answer.
	id := mustAdd(t, pool, simpleJob, "after")
	proxy.SetSilent(false)

	waitForState(t, pool, id, "succeeded")
}

func TestStopEndsAtOnceWithoutARunningJob(t *testing.T) {
	pool := newDatabase(t)
	runner, _ := startRunner(t, pool, handlersFor(succeed))
	waitForState(t, pool, mustAdd(t, pool, simpleJob, "data"), "succeeded")

	requirePromptStop(t, runner)
}

func TestStopEndsThePauseAfterAnError(t *testing.T) {
	pool := newDatabase(t)
	if _, err := pool.Exec(context.Background(), "DROP TABLE jobs.job"); err != nil {
		t.Fatal(err)
	}

	runner, logs := startRunner(t, pool, handlersFor(succeed))
	dbtest.WaitFor(t, "the error", func() bool { return len(logs.Lines(t, "taking a job failed")) > 0 })

	requirePromptStop(t, runner)
}

func requirePromptStop(t *testing.T, runner *jobs.Runner) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()

	start := time.Now()
	if err := runner.Stop(ctx); err != nil {
		t.Fatal(err)
	}

	if took := time.Since(start); took > promptly {
		t.Fatalf("stopping took %v", took)
	}
}

func TestNoJobIsTakenAfterTheStopRequest(t *testing.T) {
	pool := newDatabase(t)
	id := mustAdd(t, pool, simpleJob, "data")
	logger, _ := logtest.New()
	runner := jobs.NewRunner(logger, pool, handlersFor(succeed))

	runner.Start(ended())
	requirePromptStop(t, runner)

	requireState(t, pool, id, "waiting")
}

// Both workers wait for a connection when the stop comes, so neither has sent a claim.
func TestNoJobIsTakenOnceAConnectionArrivesAfterTheStop(t *testing.T) {
	pool := newDatabase(t)
	waiting := make(chan struct{}, workerCount)
	proceed := make(chan struct{})
	slowPool := openSlowPool(t, pool, waiting, proceed)

	logger, logs := logtest.New()
	runner := jobs.NewRunner(logger, slowPool, handlersFor(succeed))
	ctx, signal := context.WithCancel(context.Background())
	t.Cleanup(signal)
	runner.Start(ctx)

	for range workerCount {
		<-waiting
	}

	signal()
	id := mustAdd(t, pool, simpleJob, "after the stop")
	close(proceed)
	requirePromptStop(t, runner)

	requireState(t, pool, id, "waiting")

	if text := logs.Text(); text != "" {
		t.Errorf("got log %s, want none", text)
	}
}

// openSlowPool returns a pool that reports each request for a connection, and holds it
// back until proceed is closed.
func openSlowPool(
	t *testing.T, pool *pgxpool.Pool, waiting chan<- struct{}, proceed <-chan struct{},
) *pgxpool.Pool {
	t.Helper()

	config := pool.Config()
	config.PrepareConn = func(context.Context, *pgx.Conn) (bool, error) {
		select {
		case waiting <- struct{}{}:
		default:
		}

		<-proceed

		return true, nil
	}

	slowPool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close(slowPool) })

	return slowPool
}

func TestStopRecordsTheRealResult(t *testing.T) {
	tests := map[string]struct {
		result error
		state  string
	}{
		"succeeded": {nil, "succeeded"},
		"failed":    {errors.New("no such file"), "failed"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			pool := newDatabase(t)
			held := newHeldJob()
			requestStop := startStoppableRunner(t, pool, held.respectContext)

			// With both workers busy, none can have sent a claim when the stop comes.
			running, handlers := occupyWorkers(t, pool, held)
			stopped := requestStop(context.Background())
			waiting := mustAdd(t, pool, simpleJob, "waiting")

			for _, handlerCtx := range handlers {
				if handlerCtx.Err() != nil {
					t.Error("the stop request cancelled a running job")
				}

				held.finish <- test.result
			}

			if err := <-stopped; err != nil {
				t.Fatal(err)
			}

			for _, id := range running {
				requireState(t, pool, id, test.state)
			}

			requireState(t, pool, waiting, "waiting")
		})
	}
}

// occupyWorkers gives each worker a job, and returns the jobs and the contexts of their
// handlers once all of them run.
func occupyWorkers(t *testing.T, pool *pgxpool.Pool, held *heldJob) ([]int64, []context.Context) {
	t.Helper()

	var ids []int64
	var handlers []context.Context
	for range workerCount {
		ids = append(ids, mustAdd(t, pool, simpleJob, "data"))
		handlers = append(handlers, <-held.started)
	}

	return ids, handlers
}

// startStoppableRunner returns a function that sends the stop signal and then calls
// Stop in the background. The handler runs for simpleJob.
func startStoppableRunner(
	t *testing.T, pool *pgxpool.Pool, handle func(context.Context, string) error,
) func(stopCtx context.Context) <-chan error {
	t.Helper()
	logger, _ := logtest.New()
	runner := jobs.NewRunner(logger, pool, handlersFor(handle))
	signalCtx, signal := context.WithCancel(context.Background())
	t.Cleanup(signal)
	runner.Start(signalCtx)

	return func(stopCtx context.Context) <-chan error {
		signal()
		stopped := make(chan error, 1)
		go func() { stopped <- runner.Stop(stopCtx) }()

		return stopped
	}
}

func TestStopAtItsLimitLeavesTheJobRunning(t *testing.T) {
	held := newHeldJob()
	tests := map[string]func(context.Context, string) error{
		"handler ignores its context":  held.ignoreContext,
		"handler respects its context": held.respectContext,
	}

	for name, handle := range tests {
		t.Run(name, func(t *testing.T) {
			pool := newDatabase(t)
			runner, logs := startRunner(t, pool, handlersFor(handle))
			id := mustAdd(t, pool, simpleJob, "data")
			handlerCtx := <-held.started

			if err := runner.Stop(ended()); err == nil {
				t.Error("want an error")
			}

			if handlerCtx.Err() == nil {
				t.Error("the handler's context has not ended")
			}

			requireState(t, pool, id, "running")
			requireResultLine(t, logs, id, "interrupted")
		})
	}

	held.finish <- nil
}

func requireResultLine(t *testing.T, logs *logtest.Recorder, id int64, result string) map[string]any {
	t.Helper()

	for _, line := range logs.Lines(t, "job") {
		if line["id"] != float64(id) {
			continue
		}

		if line["type"] != string(simpleJob) || line["result"] != result || line["duration"] == nil {
			t.Fatalf("got %v, want type, duration and result %s", line, result)
		}

		return line
	}

	t.Fatalf("no line about job %d in %s", id, logs.Text())

	return nil
}

func TestResultIsSavedWhenTheLimitComesMeanwhile(t *testing.T) {
	ctx := context.Background()
	pool := newDatabase(t)
	held := newHeldJob()
	runner, _ := startRunner(t, pool, handlersFor(held.ignoreContext))
	id := mustAdd(t, pool, simpleJob, "data")
	handlerCtx := <-held.started

	// The lock makes the recording wait, so that the limit comes in the middle of it.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tx.Exec(ctx, "SELECT FROM jobs.job WHERE id = $1 FOR UPDATE", id); err != nil {
		t.Fatal(err)
	}

	held.finish <- nil
	dbtest.WaitFor(t, "the recording to wait", func() bool { return countWaitingForLock(t, pool) == 1 })

	stopped := make(chan error, 1)
	go func() { stopped <- runner.Stop(ended()) }()
	<-handlerCtx.Done()

	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	// Stop may report an error: the other worker can be asking for work at this moment.
	<-stopped
	requireState(t, pool, id, "succeeded")
}

func countWaitingForLock(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()

	const query = `
		SELECT count(*) FROM pg_stat_activity
		WHERE datname = current_database() AND wait_event_type = 'Lock'`

	var n int
	if err := pool.QueryRow(context.Background(), query).Scan(&n); err != nil {
		t.Fatal(err)
	}

	return n
}

// PostgreSQL may have saved a claim whose answer never came, so the job could be lost.
func TestClaimCutOffAtTheLimitIsAnError(t *testing.T) {
	pool := newDatabase(t)
	tx, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()

	// The lock makes every claim wait.
	if _, err := tx.Exec(context.Background(), "LOCK TABLE jobs.job"); err != nil {
		t.Fatal(err)
	}

	runner, _ := startRunner(t, pool, handlersFor(succeed))
	dbtest.WaitFor(t, "a claim to wait", func() bool { return countWaitingForLock(t, pool) > 0 })

	if err := runner.Stop(ended()); err == nil {
		t.Fatal("want an error")
	}
}
