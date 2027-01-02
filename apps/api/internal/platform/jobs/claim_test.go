//go:build integration

package jobs_test

import (
	"context"
	"errors"
	"runtime"
	"slices"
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
	// shortLease ends within a test. longLease lasts for many renewals, so that a slow
	// computer does not lose a claim that the test wants to keep.
	shortLease = time.Second
	longLease  = 5 * time.Second

	often = 50 * time.Millisecond

	// never is longer than any test.
	never = time.Hour

	busyJob = jobs.Type[string]("test.busy")
)

// startRunnerWith is startRunner with other times.
func startRunnerWith(
	t *testing.T, pool *pgxpool.Pool, handlers jobs.Handlers, times jobs.Times,
) (*jobs.Runner, *logtest.Recorder) {
	t.Helper()
	logger, logs := logtest.New()
	runner := jobs.NewRunnerWithTimes(logger, pool, handlers, times)
	start(t, runner)

	return runner, logs
}

// lockJob makes every change of the job wait, until the test ends or calls unlock.
func lockJob(t *testing.T, pool *pgxpool.Pool, id int64) (unlock func()) {
	t.Helper()
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	unlock = sync.OnceFunc(func() { _ = tx.Rollback(ctx) })
	t.Cleanup(unlock)

	if _, err := tx.Exec(ctx, "SELECT FROM jobs.job WHERE id = $1 FOR UPDATE", id); err != nil {
		t.Fatal(err)
	}

	return unlock
}

// keepOneWorkerBusy lets one of the two workers run a job until the test ends. Its row is
// deleted, or a slow computer could lose the claim, and the other worker would take it.
func keepOneWorkerBusy(t *testing.T, handlers jobs.Handlers) (occupy func(*pgxpool.Pool)) {
	t.Helper()
	held := newHeldJob()
	jobs.Handle(handlers, busyJob, held.ignoreContext)

	return func(pool *pgxpool.Pool) {
		t.Helper()
		t.Cleanup(func() { held.finish <- nil })
		id := mustAdd(t, pool, busyJob, "data")
		receive(t, held.started)
		mustExec(t, pool, "DELETE FROM jobs.job WHERE id = $1", id)
	}
}

func waitForLine(t *testing.T, logs *logtest.Recorder, message string) map[string]any {
	t.Helper()
	dbtest.WaitFor(t, "the line "+message, func() bool { return len(logs.Lines(t, message)) > 0 })

	return logs.Lines(t, message)[0]
}

func linesOf(t *testing.T, logs *logtest.Recorder, message string, id int64) []map[string]any {
	t.Helper()

	return slices.DeleteFunc(logs.Lines(t, message), func(line map[string]any) bool {
		return line["id"] != float64(id)
	})
}

func waitForLineOf(t *testing.T, logs *logtest.Recorder, message string, id int64) {
	t.Helper()
	dbtest.WaitFor(t, "the line "+message, func() bool { return len(linesOf(t, logs, message, id)) > 0 })
}

func requireEnds(t *testing.T, ctx context.Context) {
	t.Helper()

	select {
	case <-ctx.Done():
	case <-time.After(cleanupTimeout):
		t.Fatal("the handler was not cancelled")
	}
}

func TestClaimLastsSixtySeconds(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	held := newHeldJob()
	startRunnerWith(t, pool, handlersFor(held.ignoreContext), jobs.Times{RenewInterval: never})
	id := mustAdd(t, pool, simpleJob, "data")
	receive(t, held.started)
	job := readJob(t, pool, id)
	held.finish <- nil

	if lasts := job.dueAt.Sub(*job.startedAt); lasts != 60*time.Second {
		t.Fatalf("the claim lasts %v", lasts)
	}
}

func TestLongJobRunsOnceWithTwoServers(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	held := newHeldJob()
	times := jobs.Times{Lease: longLease, RenewInterval: often}
	startRunnerWith(t, pool, handlersFor(held.ignoreContext), times)
	startRunnerWith(t, openAgain(t, pool.Config().ConnString()), handlersFor(held.ignoreContext), times)
	id := mustAdd(t, pool, simpleJob, "data")
	receive(t, held.started)

	dbtest.WaitFor(t, "the first lease to be over", func() bool {
		return databaseTime(t, pool).Sub(*readJob(t, pool, id).startedAt) > longLease+shortLease
	})

	held.finish <- nil
	waitForAttempt(t, pool, id, "succeeded", 1)

	if len(held.started) != 0 {
		t.Error("the job ran twice")
	}
}

// fault keeps a renewal from ending, until the returned function is called.
type fault func(t *testing.T, proxy *dbtest.Proxy, direct, runnerPool *pgxpool.Pool, id int64) (end func())

func TestClaimSurvivesAFailedRenewal(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		openPool func(t *testing.T, url string) *pgxpool.Pool
		fail     fault
	}{
		"slow answer": {
			openPool: openAgain,
			fail: func(t *testing.T, _ *dbtest.Proxy, direct, _ *pgxpool.Pool, id int64) func() {
				return lockJob(t, direct, id)
			},
		},
		"database silent": {
			openPool: openAgain,
			fail: func(_ *testing.T, proxy *dbtest.Proxy, _, _ *pgxpool.Pool, _ int64) func() {
				proxy.SetSilent(true)
				return func() { proxy.SetSilent(false) }
			},
		},
		"connections busy": {
			openPool: openSmallPool,
			fail: func(t *testing.T, _ *dbtest.Proxy, _, runnerPool *pgxpool.Pool, _ int64) func() {
				return takeConnections(t, runnerPool, runnerPool.Config().MaxConns)
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := newDatabase(t)
			proxy := dbtest.NewProxy(t, pool)
			runnerPool := test.openPool(t, proxy.URL)
			held := newHeldJob()
			_, logs := startRunnerWith(t, runnerPool, handlersFor(held.respectContext), jobs.Times{
				Lease:         4 * longLease,
				RenewInterval: often,
				RenewLimit:    shortLease,
				ErrorPause:    often,
			})

			id := mustAdd(t, pool, simpleJob, "data")
			handlerCtx := receive(t, held.started)

			endFault := test.fail(t, proxy, pool, runnerPool, id)
			line := waitForLine(t, logs, "renewing a claim failed")
			endFault()

			if line["level"] != "WARN" || line["id"] != float64(id) || line["type"] != string(simpleJob) ||
				line["attempt"] != 1.0 || line["error"] == nil {
				t.Errorf("got %v, want a warning with type, id, attempt and the database error", line)
			}

			before := readJob(t, pool, id).dueAt
			dbtest.WaitFor(t, "a renewal", func() bool { return readJob(t, pool, id).dueAt.After(before) })

			if handlerCtx.Err() != nil {
				t.Error("the handler was cancelled")
			}

			held.finish <- nil
			waitForAttempt(t, pool, id, "succeeded", 1)
		})
	}
}

// openSmallPool returns a pool that a test can use up without using up PostgreSQL.
func openSmallPool(t *testing.T, url string) *pgxpool.Pool {
	t.Helper()

	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}

	config.MaxConns = 3

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close(pool) })

	return pool
}

func takeConnections(t *testing.T, pool *pgxpool.Pool, count int32) (giveBack func()) {
	t.Helper()

	var taken []*pgxpool.Conn
	for range count {
		conn, err := pool.Acquire(context.Background())
		if err != nil {
			t.Fatal(err)
		}

		taken = append(taken, conn)
	}

	giveBack = sync.OnceFunc(func() {
		for _, conn := range taken {
			conn.Release()
		}
	})

	t.Cleanup(giveBack)

	return giveBack
}

// The change of the row is what another server, or a person, does.
func TestLostClaimCancelsTheHandlerAndKeepsTheRow(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		change string
		result error
	}{
		"taken by another server, then success": {"UPDATE jobs.job SET attempt = 2", nil},
		"taken by another server, then failure": {"UPDATE jobs.job SET attempt = 2", errors.New("late")},
		"finished by another server":            {"UPDATE jobs.job SET state = 'failed', error = 'x'", nil},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := newDatabase(t)
			held := newHeldJob()
			times := jobs.Times{RenewInterval: often}
			runner, logs := startRunnerWith(t, pool, handlersFor(held.ignoreContext), times)
			id := mustAdd(t, pool, simpleJob, "data")
			handlerCtx := receive(t, held.started)

			mustExec(t, pool, test.change)
			changed := readJob(t, pool, id)
			requireEnds(t, handlerCtx)
			held.finish <- test.result
			requirePromptStop(t, runner)

			if got := readJob(t, pool, id); got.state != changed.state || got.attempt != changed.attempt ||
				!got.dueAt.Equal(changed.dueAt) {
				t.Errorf("the row changed from %+v to %+v", changed, got)
			}

			requireResultLine(t, logs, id, "lost")
			requireClaimLostLine(t, logs, id)
		})
	}
}

func requireClaimLostLine(t *testing.T, logs *logtest.Recorder, id int64) {
	t.Helper()
	lines := logs.Lines(t, "claim lost")

	if len(lines) != 1 || lines[0]["level"] != "ERROR" || lines[0]["id"] != float64(id) ||
		lines[0]["type"] != string(simpleJob) || lines[0]["attempt"] == nil {
		t.Errorf("got %v, want one error line with type, id and attempt", lines)
	}
}

func TestDeletedJobIsCancelled(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	held := newHeldJob()
	startRunnerWith(t, pool, handlersFor(held.respectContext), jobs.Times{RenewInterval: often})
	mustAdd(t, pool, simpleJob, "data")
	handlerCtx := receive(t, held.started)

	mustExec(t, pool, "DELETE FROM jobs.job")
	requireEnds(t, handlerCtx)

	next := mustAdd(t, pool, simpleJob, "next")
	receive(t, held.started)
	held.finish <- nil
	waitForState(t, pool, next, "succeeded")
}

// The renewal could hang for an hour, so only the end of the lease can cancel the handler.
func TestHandlerIsCancelledWhenTheLeaseEndsDuringARenewal(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	held := newHeldJob()
	runner, _ := startRunnerWith(t, pool, handlersFor(held.respectContext), jobs.Times{
		Lease: shortLease, RenewInterval: often, RenewLimit: never,
	})

	id := mustAdd(t, pool, simpleJob, "data")
	handlerCtx := receive(t, held.started)
	cancelled := make(chan time.Time, 1)
	context.AfterFunc(handlerCtx, func() { cancelled <- time.Now() })

	unlock := lockJob(t, pool, id)
	claimEnd := readJob(t, pool, id).dueAt
	requireEnds(t, handlerCtx)
	unlock()

	// Both clocks are this computer's. The second is for a slow one.
	if late := (<-cancelled).Sub(claimEnd); late > time.Second {
		t.Errorf("cancelled %v after the claim ended", late)
	}

	_ = runner.Stop(ended()) // the job may be running again
}

func TestServerWithoutDatabaseLosesItsJobAndContinues(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	proxy := dbtest.NewProxy(t, pool)
	held := newHeldJob()
	times := jobs.Times{
		Lease: shortLease, RenewInterval: often, RenewLimit: shortLease / 2, ErrorPause: often,
	}

	_, logs := startRunnerWith(t, openAgain(t, proxy.URL), handlersFor(held.ignoreContext), times)
	id := mustAdd(t, pool, simpleJob, "data")
	handlerCtx := receive(t, held.started)

	proxy.SetSilent(true)
	ranElsewhere := make(chan bool, 1)
	startRunnerWith(t, pool, handlersFor(func(context.Context, string) error {
		ranElsewhere <- true
		return nil
	}), times)

	receive(t, ranElsewhere)
	waitForAttempt(t, pool, id, "succeeded", 2)
	requireEnds(t, handlerCtx)
	proxy.SetSilent(false)

	// The late failure must not replace the success.
	held.finish <- errors.New("late")
	dbtest.WaitFor(t, "the end of the lost run", func() bool { return len(logs.Lines(t, "job")) > 0 })
	requireResultLine(t, logs, id, "lost")
	requireState(t, pool, id, "succeeded")
}

// The handler that ignores its context keeps one worker, and the other takes the job.
func TestRunsOverlapWhenTheHandlerIgnoresALostClaim(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	held := &heldJob{started: make(chan context.Context, 2), finish: make(chan error, 2)}
	runner, logs := startRunnerWith(t, pool, handlersFor(held.ignoreContext), jobs.Times{
		RenewInterval: shortLease, IdlePause: often,
	})

	id := mustAdd(t, pool, simpleJob, "data")
	first := receive(t, held.started)
	t.Cleanup(func() { held.finish <- nil; held.finish <- nil })

	dbtest.WaitFor(t, "the other worker to take the job", func() bool {
		mustExec(t, pool, "UPDATE jobs.job SET due_at = now() WHERE id = $1 AND attempt = 1", id)
		return readJob(t, pool, id).attempt == 2
	})

	second := receive(t, held.started)
	requireEnds(t, first)

	if second.Err() != nil {
		t.Error("the new run was cancelled, too")
	}

	requireCutOff(t, runner)
	requireState(t, pool, id, "running")
	requireAttempts(t, logs, id, "lost", "interrupted")
}

// requireCutOff stops the runner without any time for its jobs.
func requireCutOff(t *testing.T, runner *jobs.Runner) {
	t.Helper()
	start := time.Now()

	if err := runner.Stop(ended()); err == nil {
		t.Error("want an error")
	}

	if took := time.Since(start); took > promptly {
		t.Errorf("stopping took %v", took)
	}
}

func TestResultThatArrivesDuringARenewalIsRecorded(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		times  jobs.Times
		wait   func(t *testing.T, runner *jobs.Runner) // until the renewal has given up
		rounds int
	}{
		// The worker sees the result and the limit together, and Go picks one at random. So one
		// round often misses a result that gets lost.
		"limit of the stop": {
			times:  jobs.Times{RenewInterval: often, RenewLimit: never},
			wait:   func(_ *testing.T, runner *jobs.Runner) { go func() { _ = runner.Stop(ended()) }() },
			rounds: 8,
		},
		"end of the lease": {
			times:  jobs.Times{Lease: longLease, RenewInterval: often, RenewLimit: never},
			wait:   func(*testing.T, *jobs.Runner) {},
			rounds: 1,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := newDatabase(t)

			for range test.rounds {
				requireResultDuringARenewal(t, pool, test.times, test.wait)
			}
		})
	}
}

func requireResultDuringARenewal(
	t *testing.T, pool *pgxpool.Pool, times jobs.Times, wait func(*testing.T, *jobs.Runner),
) {
	t.Helper()
	held := newHeldJob()
	returned := make(chan struct{})
	handlers := handlersFor(func(ctx context.Context, data string) error {
		defer close(returned)
		return held.ignoreContext(ctx, data)
	})

	occupy := keepOneWorkerBusy(t, handlers)
	runner, logs := startRunnerWith(t, pool, handlers, times)
	occupy(pool)
	id := mustAdd(t, pool, simpleJob, "data")
	receive(t, held.started)

	unlock := lockJob(t, pool, id)
	dbtest.WaitFor(t, "the renewal to wait", func() bool { return countWaitingForLock(t, pool) == 1 })
	held.finish <- nil
	receive(t, returned)

	wait(t, runner)
	waitForLineOf(t, logs, "job", id)
	unlock()

	waitForAttempt(t, pool, id, "succeeded", 1)

	if lines := linesOf(t, logs, "claim lost", id); len(lines) != 0 {
		t.Errorf("got %v, want no line about a lost claim", lines)
	}
}

// loseClaim lets the lease of a job end without another server taking it.
func loseClaim(t *testing.T, pool *pgxpool.Pool, id int64, logs *logtest.Recorder) {
	t.Helper()
	unlock := lockJob(t, pool, id)
	waitForLineOf(t, logs, "claim lost", id)
	unlock()
}

// Nobody else takes the job before the handler ends, so only the note about the time keeps
// the result out of the table.
func TestResultAfterTheCancellationDoesNotCount(t *testing.T) {
	t.Parallel()

	tests := map[string]func(){
		"panic":           func() { panic("boom") },
		"ended goroutine": runtime.Goexit,
		"return":          func() {},
	}

	for name, end := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := newDatabase(t)
			held := newHeldJob()
			handlers := handlersFor(func(ctx context.Context, data string) error {
				_ = held.ignoreContext(ctx, data)
				if ctx.Err() != nil {
					end()
				}

				return nil
			})

			occupy := keepOneWorkerBusy(t, handlers)
			_, logs := startRunnerWith(t, pool, handlers, jobs.Times{Lease: shortLease, RenewInterval: often})
			occupy(pool)
			id := mustAdd(t, pool, simpleJob, "data")
			receive(t, held.started)

			loseClaim(t, pool, id, logs)
			held.finish <- nil
			receive(t, held.started)
			requireAttemptNumber(t, pool, id, 2)
			held.finish <- nil

			waitForAttempt(t, pool, id, "succeeded", 2)
			requireAttempts(t, logs, id, "lost", "succeeded")
		})
	}
}

// The handler returns in time, but its error takes longer to read than the claim lasts.
func TestResultInTimeCountsAfterTheClaimWasLost(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	reading := make(chan struct{})
	read := make(chan struct{})
	handlers := handlersFor(func(context.Context, string) error {
		return errorFunc(func() string {
			close(reading)
			<-read

			return "real error"
		})
	})

	occupy := keepOneWorkerBusy(t, handlers)
	_, logs := startRunnerWith(t, pool, handlers, jobs.Times{Lease: longLease, RenewInterval: often})
	occupy(pool)
	id := mustAdd(t, pool, simpleJob, "data")
	receive(t, reading) // within the lease, also on a slow computer

	loseClaim(t, pool, id, logs)
	close(read)

	if job := waitForRetry(t, pool, id, 1); *job.errorText != "real error" {
		t.Errorf("got error %q", *job.errorText)
	}

	requireAttempts(t, logs, id, "retry")
}

func TestStopDoesNotWaitForARenewal(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	held := newHeldJob()
	runner, logs := startRunnerWith(t, pool, handlersFor(held.ignoreContext), jobs.Times{
		RenewInterval: often, RenewLimit: never,
	})

	id := mustAdd(t, pool, simpleJob, "data")
	receive(t, held.started)
	t.Cleanup(func() { held.finish <- nil })

	lockJob(t, pool, id)
	dbtest.WaitFor(t, "the renewal to wait", func() bool { return countWaitingForLock(t, pool) == 1 })
	requireCutOff(t, runner)

	requireResultLine(t, logs, id, "interrupted")
}

// Without new connections, every query would use up its whole time on a dead one, and there
// are more of them than tries.
func TestDeadConnectionsCostNoClaim(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := newDatabase(t)
	proxy := dbtest.NewProxy(t, pool)
	runnerPool := openAgain(t, proxy.URL)
	held := newHeldJob()
	handlers := handlersFor(held.ignoreContext)
	const dueJob = jobs.Type[string]("test.due")
	jobs.Handle(handlers, dueJob, succeed)

	const interval = time.Second
	startRunnerWith(t, runnerPool, handlers, jobs.Times{
		Lease: 5 * interval, RenewInterval: interval, RenewLimit: interval, ClaimLimit: interval,
	})

	running := mustAdd(t, pool, simpleJob, "data")
	handlerCtx := receive(t, held.started)
	attempt := readJob(t, pool, running).attempt
	t.Cleanup(func() { held.finish <- nil })

	// The test holds the dead connections until the transaction has a live one.
	giveBack := takeConnections(t, runnerPool, 5)
	proxy.SilenceOpenConnections()
	tx := beginOnLiveConnection(t, runnerPool)
	defer func() { _ = tx.Rollback(ctx) }()

	giveBack()
	inTransaction := mustAdd(t, tx, dueJob, "data")
	waitForState(t, pool, mustAdd(t, pool, dueJob, "data"), "succeeded")

	if handlerCtx.Err() != nil {
		t.Error("the running job was cancelled")
	}

	requireAttemptNumber(t, pool, running, attempt)

	if err := tx.Commit(ctx); err != nil {
		t.Errorf("the transaction was cut off: %v", err)
	}

	waitForState(t, pool, inTransaction, "succeeded")
}

// beginOnLiveConnection tries again when it gets a dead connection of a worker.
func beginOnLiveConnection(t *testing.T, pool *pgxpool.Pool) pgx.Tx {
	t.Helper()

	var tx pgx.Tx
	dbtest.WaitFor(t, "a live connection", func() bool {
		ctx, cancel := context.WithTimeout(context.Background(), shortLease)
		defer cancel()

		var err error
		tx, err = pool.Begin(ctx)

		return err == nil
	})

	return tx
}
