//go:build integration

package jobs_test

import (
	"context"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database/dbtest"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/logtest"
)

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
	receive(t, held.started)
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
	receive(t, held.started)

	requireState(t, pool, over, "failed")
	requireState(t, pool, older, "running")
	requireAttemptNumber(t, pool, abandoned, 1)

	held.finish <- nil
	receive(t, held.started)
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

	if err := receive(t, stopped); err != nil {
		t.Fatal(err)
	}

	requireState(t, pool, id, "waiting")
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

	got := []string{receive(t, ran), receive(t, ran), receive(t, ran)}
	slices.Sort(got)

	if want := []string{"later", "running", "waiting"}; !slices.Equal(got, want) || len(ran) != 0 {
		t.Errorf("the jobs %q ran, want %q", got, want)
	}
}
