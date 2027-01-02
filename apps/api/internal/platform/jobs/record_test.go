//go:build integration

package jobs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database/dbtest"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/logtest"
)

// outage is a way for the database to be away.
type outage struct {
	begin func(t *testing.T, proxy *dbtest.Proxy, admin *pgx.Conn, database string)
	end   func(t *testing.T, proxy *dbtest.Proxy, admin *pgx.Conn, database string)
}

var outages = map[string]outage{
	"silent": {
		begin: func(_ *testing.T, proxy *dbtest.Proxy, _ *pgx.Conn, _ string) { proxy.SetSilent(true) },
		end:   func(_ *testing.T, proxy *dbtest.Proxy, _ *pgx.Conn, _ string) { proxy.SetSilent(false) },
	},
	"closed connections": {begin: cutOff, end: allowConnections},
}

// connectElsewhere opens a connection that stays when the test database is cut off.
func connectElsewhere(t *testing.T, pool *pgxpool.Pool) *pgx.Conn {
	t.Helper()
	config := pool.Config().ConnConfig.Copy()
	config.Database = "postgres"

	admin, err := pgx.ConnectConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })

	return admin
}

// cutOff waits until the connections have ended. Otherwise the result could still be saved.
func cutOff(t *testing.T, _ *dbtest.Proxy, admin *pgx.Conn, database string) {
	t.Helper()
	setConnections(t, admin, database, "false")

	const endConnections = "SELECT pg_terminate_backend(pid, 5000) FROM pg_stat_activity WHERE datname = $1"
	if _, err := admin.Exec(context.Background(), endConnections, database); err != nil {
		t.Fatal(err)
	}
}

func allowConnections(t *testing.T, _ *dbtest.Proxy, admin *pgx.Conn, database string) {
	t.Helper()
	setConnections(t, admin, database, "true")
}

func setConnections(t *testing.T, admin *pgx.Conn, database, allowed string) {
	t.Helper()

	query := "ALTER DATABASE " + database + " ALLOW_CONNECTIONS " + allowed
	if _, err := admin.Exec(context.Background(), query); err != nil {
		t.Fatal(err)
	}
}

// loseDatabaseAtTheEnd starts a runner whose job succeeds at this attempt just after the
// database has gone. The returned function ends the outage.
func loseDatabaseAtTheEnd(
	t *testing.T, pool *pgxpool.Pool, away outage, attempt int, times jobs.Times,
) (id int64, logs *logtest.Recorder, comeBack func()) {
	t.Helper()
	proxy := dbtest.NewProxy(t, pool)
	admin := connectElsewhere(t, pool)
	database := pool.Config().ConnConfig.Database

	id = mustAdd(t, pool, simpleJob, "data")
	mustExec(t, pool, "UPDATE jobs.job SET attempt = $1", attempt-1)

	started := make(chan struct{}, 3)
	finish := make(chan struct{}) // closed, so that a second run ends at once
	_, logs = startRunnerWith(t, openAgain(t, proxy.URL), handlersFor(func(context.Context, string) error {
		started <- struct{}{}
		<-finish

		return nil
	}), times)

	receive(t, started)
	away.begin(t, proxy, admin, database)
	close(finish)

	return id, logs, func() {
		t.Helper()
		away.end(t, proxy, admin, database)
		pool.Reset() // its connections may have been ended, too
	}
}

func TestResultIsRecordedWhenTheDatabaseIsBack(t *testing.T) {
	t.Parallel()

	for name, away := range outages {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := newDatabase(t)
			id, logs, comeBack := loseDatabaseAtTheEnd(t, pool, away, 3, jobs.Times{
				RecordLimit: shortLease, RecordPause: often, ClaimLimit: shortLease, ErrorPause: often,
			})

			line := waitForLine(t, logs, "recording a result failed")
			if line["level"] != "WARN" || line["id"] != float64(id) || line["type"] != string(simpleJob) ||
				line["attempt"] != 3.0 || line["error"] == nil {
				t.Errorf("got %v, want a warning with type, id, attempt and the database error", line)
			}

			comeBack()
			waitForAttempt(t, pool, id, "succeeded", 3)

			if lines := logs.Lines(t, "result not recorded"); len(lines) != 0 {
				t.Errorf("got %v, want no line about a lost result", lines)
			}
		})
	}
}

func TestJobIsTakenAgainWhenItsResultWasLost(t *testing.T) {
	t.Parallel()

	ends := map[string]struct {
		attempt, lastAttempt int
		state                string
	}{
		"taken again":  {1, 2, "succeeded"},
		"last attempt": {3, 3, "failed"},
	}

	for name, away := range outages {
		for endName, end := range ends {
			t.Run(name+"/"+endName, func(t *testing.T) {
				t.Parallel()
				pool := newDatabase(t)
				id, logs, comeBack := loseDatabaseAtTheEnd(t, pool, away, end.attempt, jobs.Times{
					Lease: longLease, RenewInterval: often, RecordLimit: shortLease / 4, RecordPause: often,
					ClaimLimit: shortLease, ErrorPause: often,
				})

				line := waitForLine(t, logs, "result not recorded")
				if line["level"] != "ERROR" || line["id"] != float64(id) || line["error"] == nil {
					t.Errorf("got %v, want an error line with the job and the database error", line)
				}

				comeBack()
				job := waitForAttempt(t, pool, id, end.state, end.lastAttempt)

				if end.state == "failed" && *job.errorText != "interrupted" {
					t.Errorf("got error %q", *job.errorText)
				}
			})
		}
	}
}

// PostgreSQL saves the result, but the server does not learn of it.
func TestSavedResultWithALostAnswerStays(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	proxy := dbtest.NewProxy(t, pool)
	proxy.LoseAnswersTo("finished_at = CASE")
	_, logs := startRunnerWith(t, openAgain(t, execURL(proxy)), handlersFor(succeed), jobs.Times{
		RecordLimit: shortLease, RecordPause: often,
	})

	id := mustAdd(t, pool, simpleJob, "data")
	waitForLine(t, logs, "recording a result failed")
	proxy.LoseAnswersTo("")
	line := waitForLine(t, logs, "result not recorded")

	if line["maybe_recorded"] != true || line["id"] != float64(id) {
		t.Errorf("got %v, want a line that says that it may be recorded", line)
	}

	requireState(t, pool, id, "succeeded")
}

func TestSavedResultWithALostAnswerDoesNotDisturbTheNextRun(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	proxy := dbtest.NewProxy(t, pool)
	proxy.LoseAnswersTo("finished_at = CASE")
	held := newHeldJob()
	held.finish <- errors.New("no answer")
	_, logs := startRunnerWith(t, openAgain(t, execURL(proxy)), handlersFor(held.ignoreContext), jobs.Times{
		RecordLimit: 2 * shortLease, RecordPause: often, IdlePause: often,
	})

	id := mustAdd(t, pool, simpleJob, "data")
	receive(t, held.started)
	waitForRetry(t, pool, id, 1)
	proxy.LoseAnswersTo("")
	makeDue(t, pool, id)
	receive(t, held.started)

	waitForLine(t, logs, "result not recorded")
	waitForAttempt(t, pool, id, "running", 2)
	held.finish <- nil
	waitForAttempt(t, pool, id, "succeeded", 2)
}

func TestStopEndsTheTriesToRecord(t *testing.T) {
	tests := map[string]struct {
		times   jobs.Times
		waitFor func(t *testing.T, pool *pgxpool.Pool, logs *logtest.Recorder)
	}{
		"between two tries": {
			times: jobs.Times{RecordLimit: shortLease / 4, RecordPause: never},
			waitFor: func(t *testing.T, _ *pgxpool.Pool, logs *logtest.Recorder) {
				waitForLine(t, logs, "recording a result failed")
			},
		},
		"during the first try": {
			times: jobs.Times{RecordLimit: shortLease, RecordPause: often},
			waitFor: func(t *testing.T, pool *pgxpool.Pool, _ *logtest.Recorder) {
				dbtest.WaitFor(t, "the recording to wait", func() bool { return countWaitingForLock(t, pool) == 1 })
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := newDatabase(t)
			held := newHeldJob()
			runner, logs := startRunnerWith(t, pool, handlersFor(held.ignoreContext), test.times)
			id := mustAdd(t, pool, simpleJob, "data")
			receive(t, held.started)

			lockJob(t, pool, id)
			held.finish <- nil
			test.waitFor(t, pool, logs)
			requireCutOff(t, runner)

			requireState(t, pool, id, "running")
			waitForLine(t, logs, "result not recorded")

			if tries := logs.Lines(t, "recording a result failed"); len(tries) != 1 {
				t.Errorf("got %d tries, want 1", len(tries))
			}
		})
	}
}

func TestTriesThatEndWithTheLeaseAreNotCutOff(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	held := newHeldJob()
	runner, logs := startRunnerWith(t, pool, handlersFor(held.ignoreContext), jobs.Times{
		Lease: longLease, RenewInterval: never, RecordLimit: shortLease / 4, RecordPause: often,
	})

	id := mustAdd(t, pool, simpleJob, "data")
	receive(t, held.started)
	lockJob(t, pool, id)
	held.finish <- nil

	waitForLine(t, logs, "result not recorded")
	requirePromptStop(t, runner)
}

// Both workers are busy and renew nothing, so only the recording can notice the dead
// connections. Trying them one by one would take longer than the lease.
func TestResultIsRecordedInSpiteOfDeadConnections(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	proxy := dbtest.NewProxy(t, pool)
	runnerPool := openAgain(t, proxy.URL)
	held := newHeldJob()
	handlers := handlersFor(held.ignoreContext)
	occupy := keepOneWorkerBusy(t, handlers)
	startRunnerWith(t, runnerPool, handlers, jobs.Times{
		Lease: longLease, RenewInterval: never, RecordLimit: longLease / 4, RecordPause: often,
	})

	occupy(pool)
	id := mustAdd(t, pool, simpleJob, "data")
	receive(t, held.started)

	giveBack := takeConnections(t, runnerPool, 5)
	proxy.SilenceOpenConnections()
	giveBack()
	held.finish <- nil

	waitForAttempt(t, pool, id, "succeeded", 1)
}

func TestResultOfADeletedJobIsLost(t *testing.T) {
	pool := newDatabase(t)
	runner, logs := startRunner(t, pool, handlersFor(func(ctx context.Context, _ string) error {
		_, err := pool.Exec(ctx, "DELETE FROM jobs.job")
		return err
	}))

	id := mustAdd(t, pool, simpleJob, "data")
	line := waitForLine(t, logs, "result not recorded")

	if line["id"] != float64(id) || line["error"] != nil || line["maybe_recorded"] != nil {
		t.Errorf("got %v, want the job, but no error, because the database made none", line)
	}

	requirePromptStop(t, runner)
}
