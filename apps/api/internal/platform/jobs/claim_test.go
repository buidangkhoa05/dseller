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

// keepOneWorkerBusy lets one of the two workers run a job until the test ends.
func keepOneWorkerBusy(t *testing.T, handlers jobs.Handlers) (occupy func(*pgxpool.Pool)) {
	t.Helper()
	held := newHeldJob()
	jobs.Handle(handlers, busyJob, held.ignoreContext)

	return func(pool *pgxpool.Pool) {
		t.Helper()
		t.Cleanup(func() { held.finish <- nil })
		mustAdd(t, pool, busyJob, "data")
		<-held.started
	}
}

func waitForLine(t *testing.T, logs *logtest.Recorder, message string) map[string]any {
	t.Helper()
	dbtest.WaitFor(t, "the line "+message, func() bool { return len(logs.Lines(t, message)) > 0 })

	return logs.Lines(t, message)[0]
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
	<-held.started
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
	<-held.started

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
				ClaimLimit:    shortLease,
				ErrorPause:    often,
			})

			id := mustAdd(t, pool, simpleJob, "data")
			handlerCtx := <-held.started

			endFault := test.fail(t, proxy, pool, runnerPool, id)
			waitForLine(t, logs, "renewing a claim failed")
			endFault()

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
			handlerCtx := <-held.started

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
	handlerCtx := <-held.started

	mustExec(t, pool, "DELETE FROM jobs.job")
	requireEnds(t, handlerCtx)

	next := mustAdd(t, pool, simpleJob, "next")
	<-held.started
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
	handlerCtx := <-held.started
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
		Lease: shortLease, RenewInterval: often, RenewLimit: shortLease / 2, ClaimLimit: shortLease, ErrorPause: often,
	}

	_, logs := startRunnerWith(t, openAgain(t, proxy.URL), handlersFor(held.ignoreContext), times)
	id := mustAdd(t, pool, simpleJob, "data")
	handlerCtx := <-held.started

	proxy.SetSilent(true)
	ranElsewhere := make(chan bool, 1)
	startRunnerWith(t, pool, handlersFor(func(context.Context, string) error {
		ranElsewhere <- true
		return nil
	}), times)

	<-ranElsewhere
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
	first := <-held.started
	t.Cleanup(func() { held.finish <- nil; held.finish <- nil })

	dbtest.WaitFor(t, "the other worker to take the job", func() bool {
		mustExec(t, pool, "UPDATE jobs.job SET due_at = now() WHERE id = $1 AND attempt = 1", id)
		return readJob(t, pool, id).attempt == 2
	})

	second := <-held.started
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

// abandon makes a job look as if its server stopped during this attempt.
func abandon(t *testing.T, pool *pgxpool.Pool, id int64, attempt int, overSince string) {
	t.Helper()

	const query = `
		UPDATE jobs.job SET state = 'running', attempt = $2, started_at = now(),
			due_at = now() - $3::interval WHERE id = $1`

	mustExec(t, pool, query, id, attempt, overSince)
}

func TestAbandonedJobIsTakenOver(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)

	ids := map[int]int64{}
	for attempt := 1; attempt <= 3; attempt++ {
		ids[attempt] = mustAdd(t, pool, simpleJob, "data")
		abandon(t, pool, ids[attempt], attempt, "0")
	}

	alive := mustAdd(t, pool, simpleJob, "alive")
	abandon(t, pool, alive, 1, "-1 minute")

	var mu sync.Mutex
	runs := 0
	_, logs := startRunner(t, pool, handlersFor(func(context.Context, string) error {
		mu.Lock()
		defer mu.Unlock()
		runs++

		return nil
	}))

	waitForAttempt(t, pool, ids[1], "succeeded", 2)
	waitForAttempt(t, pool, ids[2], "succeeded", 3)
	over := waitForAttempt(t, pool, ids[3], "failed", 3)

	if *over.errorText != "interrupted" || over.finishedAt == nil {
		t.Errorf("got %+v, want the reason and a finish time", over)
	}

	if job := readJob(t, pool, alive); job.state != "running" || job.attempt != 1 {
		t.Errorf("a job whose claim is valid was taken: %+v", job)
	}

	mu.Lock()
	defer mu.Unlock()

	if runs != 2 {
		t.Errorf("%d handlers ran, want 2", runs)
	}

	requireOverLine(t, logs, ids[3])
}

func requireOverLine(t *testing.T, logs *logtest.Recorder, id int64) {
	t.Helper()

	for _, line := range logs.Lines(t, "job") {
		if line["id"] != float64(id) {
			continue
		}

		_, hasDuration := line["duration"]
		if line["result"] != "failed" || line["reason"] != "interrupted" || line["attempt"] != 3.0 || hasDuration {
			t.Errorf("got %v, want the result, reason and attempt, without a duration", line)
		}

		return
	}

	t.Errorf("no line about job %d in %s", id, logs.Text())
}

func TestEachAbandonedJobIsTakenByOneServer(t *testing.T) {
	t.Parallel()
	const jobCount = 50
	pool := newDatabase(t)

	for range jobCount {
		abandon(t, pool, mustAdd(t, pool, simpleJob, "data"), 1, "0")
	}

	startRunner(t, pool, handlersFor(succeed))
	startRunner(t, openAgain(t, pool.Config().ConnString()), handlersFor(succeed))
	dbtest.WaitFor(t, "all jobs to finish", func() bool { return countState(t, pool, "succeeded") == jobCount })

	var attempts int
	const highest = "SELECT max(attempt) FROM jobs.job"
	if err := pool.QueryRow(context.Background(), highest).Scan(&attempts); err != nil {
		t.Fatal(err)
	}

	if attempts != 2 {
		t.Errorf("a job has %d attempts, want 2", attempts)
	}
}

func TestInterruptedJobIsTakenOverAfterTheStop(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	held := newHeldJob()
	runner, _ := startRunner(t, pool, handlersFor(held.respectContext))
	id := mustAdd(t, pool, simpleJob, "data")
	<-held.started
	before := readJob(t, pool, id)
	requireCutOff(t, runner)

	if after := readJob(t, pool, id); after.state != "running" || !after.dueAt.Equal(before.dueAt) {
		t.Errorf("the stop changed the row from %+v to %+v", before, after)
	}

	makeDue(t, pool, id)
	startRunner(t, pool, handlersFor(succeed))
	waitForAttempt(t, pool, id, "succeeded", 2)
}

func TestAbandonedJobWaitsForItsTurn(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	held := newHeldJob()
	startRunner(t, pool, handlersFor(held.ignoreContext))
	occupyWorkers(t, pool, held)

	abandoned := mustAdd(t, pool, simpleJob, "abandoned")
	abandon(t, pool, abandoned, 1, "1 minute")
	over := mustAdd(t, pool, simpleJob, "over")
	abandon(t, pool, over, 3, "1 minute")
	older := mustAdd(t, pool, simpleJob, "older")
	mustExec(t, pool, "UPDATE jobs.job SET due_at = now() - interval '2 minutes' WHERE id = $1", older)

	held.finish <- nil
	<-held.started

	requireState(t, pool, over, "failed")
	requireState(t, pool, older, "running")
	requireAttemptNumber(t, pool, abandoned, 1)

	held.finish <- nil
	<-held.started
	requireAttemptNumber(t, pool, abandoned, 2)

	held.finish <- nil
	held.finish <- nil
	waitForState(t, pool, abandoned, "succeeded")
}

// The lock makes both workers wait in the first query of a claim when the stop comes.
func TestNoJobIsTakenWhenTheStopComesBetweenTheQueriesOfAClaim(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := newDatabase(t)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "LOCK TABLE jobs.job"); err != nil {
		t.Fatal(err)
	}

	requestStop := startStoppableRunner(t, pool, succeed)
	dbtest.WaitFor(t, "both claims to wait", func() bool { return countWaitingForLock(t, pool) == workerCount })
	id := mustAdd(t, tx, simpleJob, "data")
	stopped := requestStop(context.Background())

	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	if err := <-stopped; err != nil {
		t.Fatal(err)
	}

	requireState(t, pool, id, "waiting")
}

func TestResultThatArrivesDuringARenewalIsRecorded(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		times jobs.Times
		wait  func(t *testing.T, runner *jobs.Runner) // until the renewal has given up
	}{
		"limit of the stop": {
			times: jobs.Times{RenewInterval: often, RenewLimit: never},
			wait:  func(_ *testing.T, runner *jobs.Runner) { go func() { _ = runner.Stop(ended()) }() },
		},
		"end of the lease": {
			times: jobs.Times{Lease: longLease, RenewInterval: often, RenewLimit: never},
			wait:  func(*testing.T, *jobs.Runner) {},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := newDatabase(t)
			held := newHeldJob()
			returned := make(chan struct{})
			handlers := handlersFor(func(ctx context.Context, data string) error {
				defer close(returned)
				return held.ignoreContext(ctx, data)
			})

			occupy := keepOneWorkerBusy(t, handlers)
			runner, logs := startRunnerWith(t, pool, handlers, test.times)
			occupy(pool)
			id := mustAdd(t, pool, simpleJob, "data")
			<-held.started

			unlock := lockJob(t, pool, id)
			dbtest.WaitFor(t, "the renewal to wait", func() bool { return countWaitingForLock(t, pool) == 1 })
			held.finish <- nil
			<-returned

			test.wait(t, runner)
			waitForLine(t, logs, "job")
			unlock()

			waitForAttempt(t, pool, id, "succeeded", 1)

			if lines := logs.Lines(t, "claim lost"); len(lines) != 0 {
				t.Errorf("got %v, want no line about a lost claim", lines)
			}
		})
	}
}

// loseClaim lets the lease of a job end without another server taking it.
func loseClaim(t *testing.T, pool *pgxpool.Pool, id int64, logs *logtest.Recorder) {
	t.Helper()
	unlock := lockJob(t, pool, id)
	waitForLine(t, logs, "claim lost")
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
			<-held.started

			loseClaim(t, pool, id, logs)
			held.finish <- nil
			<-held.started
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
	_, logs := startRunnerWith(t, pool, handlers, jobs.Times{Lease: shortLease, RenewInterval: often})
	occupy(pool)
	id := mustAdd(t, pool, simpleJob, "data")
	<-reading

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
	<-held.started
	t.Cleanup(func() { held.finish <- nil })

	lockJob(t, pool, id)
	dbtest.WaitFor(t, "the renewal to wait", func() bool { return countWaitingForLock(t, pool) == 1 })
	requireCutOff(t, runner)

	requireResultLine(t, logs, id, "interrupted")
}

// PostgreSQL saves each claim, but the server never learns of it.
func TestClaimsWithLostAnswersUseUpTheAttempts(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	proxy := dbtest.NewProxy(t, pool)
	proxy.LoseAnswersTo("attempt + 1")
	id := mustAdd(t, pool, simpleJob, "data")

	ran := make(chan struct{}, 1)
	_, logs := startRunnerWith(t, openAgain(t, execURL(proxy)), handlersFor(func(context.Context, string) error {
		ran <- struct{}{}
		return nil
	}), jobs.Times{Lease: shortLease, ClaimLimit: shortLease, ErrorPause: often, IdlePause: often})

	job := waitForAttempt(t, pool, id, "failed", 3)
	if *job.errorText != "interrupted" || len(ran) != 0 {
		t.Errorf("got %+v and %d runs, want an interrupted job that never ran", job, len(ran))
	}

	dbtest.WaitFor(t, "the log", func() bool { return len(logs.Lines(t, "job")) > 0 })
	requireOverLine(t, logs, id)
}

// execURL makes pgx send each query at once, without preparing it first.
func execURL(proxy *dbtest.Proxy) string { return proxy.URL + "&default_query_exec_mode=exec" }

func TestJobsOfTheFirstVersionRun(t *testing.T) {
	t.Parallel()
	pool, ids := newFirstVersion(t)
	if err := jobs.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}

	ran := make(chan string, len(ids))
	startRunner(t, pool, handlersFor(func(_ context.Context, data string) error {
		ran <- data
		return nil
	}))

	waitForAttempt(t, pool, ids["waiting"], "succeeded", 1)
	waitForAttempt(t, pool, ids["running"], "succeeded", 2)
	waitForState(t, pool, mustAdd(t, pool, simpleJob, "later"), "succeeded")

	got := []string{<-ran, <-ran, <-ran}
	slices.Sort(got)

	if want := []string{"later", "running", "waiting"}; !slices.Equal(got, want) || len(ran) != 0 {
		t.Errorf("the jobs %q ran, want %q", got, want)
	}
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
	handlerCtx := <-held.started
	t.Cleanup(func() { held.finish <- nil })

	// The transaction gets a new connection, because the test holds all idle ones.
	giveBack := takeConnections(t, runnerPool, 5)
	proxy.SilenceOpenConnections()
	tx, err := runnerPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	giveBack()
	inTransaction := mustAdd(t, tx, dueJob, "data")
	waitForState(t, pool, mustAdd(t, pool, dueJob, "data"), "succeeded")

	if handlerCtx.Err() != nil {
		t.Error("the running job was cancelled")
	}

	requireAttemptNumber(t, pool, running, 1)

	if err := tx.Commit(ctx); err != nil {
		t.Errorf("the transaction was cut off: %v", err)
	}

	waitForState(t, pool, inTransaction, "succeeded")
}
