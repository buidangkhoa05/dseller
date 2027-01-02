//go:build integration

package jobs_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/logtest"
)

const (
	firstWait  = 30 * time.Second
	secondWait = 5 * time.Minute
)

// failures returns a handler that gives these results one after the other.
func failures(results ...error) func(context.Context, string) error {
	next := make(chan error, len(results))
	for _, result := range results {
		next <- result
	}

	return func(context.Context, string) error { return <-next }
}

func TestJobThatFailsOnceSucceedsAtTheSecondAttempt(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	_, logs := startRunner(t, pool, handlersFor(failures(errors.New("no answer"), nil)))
	id := mustAdd(t, pool, simpleJob, "data")

	job := waitForRetry(t, pool, id, 1)
	if job.errorText == nil || *job.errorText != "no answer" || job.finishedAt != nil {
		t.Errorf("between the attempts: got %+v, want the error and no finish time", job)
	}

	makeDue(t, pool, id)

	job = waitForAttempt(t, pool, id, "succeeded", 2)
	if job.errorText != nil || job.finishedAt == nil {
		t.Errorf("at the end: got %+v, want a finish time and no error", job)
	}

	requireAttempts(t, logs, id, "retry", "succeeded")
}

// requireAttempts checks the results in the log, one for each attempt.
func requireAttempts(t *testing.T, logs *logtest.Recorder, id int64, results ...string) {
	t.Helper()

	var got []string
	for _, line := range logs.Lines(t, "job") {
		if line["id"] == float64(id) {
			got = append(got, fmt.Sprint(line["attempt"], " ", line["result"]))
		}
	}

	slices.Sort(got) // two runs of a job can overlap

	var want []string
	for i, result := range results {
		want = append(want, fmt.Sprint(i+1, " ", result))
	}

	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the log has %q, want %q", got, want)
	}
}

func TestJobThatAlwaysFailsIsTriedThreeTimes(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	handlers := handlersFor(failures(errors.New("first"), errors.New("second"), errors.New("third")))
	runner, logs := startRunner(t, pool, handlers)
	id := mustAdd(t, pool, simpleJob, "data")

	for attempt := 1; attempt < 3; attempt++ {
		waitForRetry(t, pool, id, attempt)
		makeDue(t, pool, id)
	}

	job := waitForAttempt(t, pool, id, "failed", 3)
	if *job.errorText != "third" || job.finishedAt == nil {
		t.Errorf("got %+v, want the last error and a finish time", job)
	}

	requireAttempts(t, logs, id, "retry", "retry", "failed")
	requirePromptStop(t, runner)
	requireNeverTaken(t, pool, id)
}

// requireNeverTaken starts a new runner and lets it finish a later job.
func requireNeverTaken(t *testing.T, pool *pgxpool.Pool, id int64) {
	t.Helper()
	makeDue(t, pool, id)
	before := readJob(t, pool, id)

	const laterJob = jobs.Type[string]("test.later")
	handlers := handlersFor(succeed)
	jobs.Handle(handlers, laterJob, succeed)
	startRunner(t, pool, handlers)
	waitForState(t, pool, mustAdd(t, pool, laterJob, "data"), "succeeded")

	if after := readJob(t, pool, id); after.state != before.state || after.attempt != before.attempt {
		t.Errorf("the job changed from %+v to %+v", before, after)
	}
}

// This can only happen if someone resets a job by hand, or lowers the number of attempts.
func TestWaitingJobWithoutAttemptsLeftIsNeverTaken(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	id := mustAdd(t, pool, simpleJob, "data")
	mustExec(t, pool, "UPDATE jobs.job SET attempt = 3")

	requireNeverTaken(t, pool, id)
}

func databaseTime(t *testing.T, pool *pgxpool.Pool) time.Time {
	t.Helper()

	var now time.Time
	if err := pool.QueryRow(context.Background(), "SELECT now()").Scan(&now); err != nil {
		t.Fatal(err)
	}

	return now
}

func TestWaitsGrowAndOtherJobsRunMeanwhile(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	held := newHeldJob()
	handlers := handlersFor(held.ignoreContext)
	const otherJob = jobs.Type[string]("test.other")
	jobs.Handle(handlers, otherJob, succeed)
	startRunner(t, pool, handlers)
	id := mustAdd(t, pool, simpleJob, "data")

	for i, wait := range []time.Duration{firstWait, secondWait} {
		receive(t, held.started)
		before := databaseTime(t, pool)
		held.finish <- errors.New("no answer")
		job := waitForRetry(t, pool, id, i+1)
		after := databaseTime(t, pool)

		failedAt := job.dueAt.Add(-wait)
		if failedAt.Before(before) || failedAt.After(after) {
			t.Errorf("after attempt %d the job is due at %v, want %v after the failure", i+1, job.dueAt, wait)
		}

		waitForState(t, pool, mustAdd(t, pool, otherJob, "meanwhile"), "succeeded")
		requireAttemptNumber(t, pool, id, i+1)
		makeDue(t, pool, id)
	}

	receive(t, held.started)
	held.finish <- nil
}

func requireAttemptNumber(t *testing.T, pool *pgxpool.Pool, id int64, want int) {
	t.Helper()

	if got := readJob(t, pool, id).attempt; got != want {
		t.Errorf("got attempt %d, want %d", got, want)
	}
}

// Each of the two workers takes one job and keeps it, so these are the first two in order.
func TestNewJobsDoNotHoldBackARetry(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)

	for range 20 {
		mustAdd(t, pool, simpleJob, "new")
	}

	retry := mustAdd(t, pool, simpleJob, "retry")
	const failBefore = "UPDATE jobs.job SET attempt = 1, due_at = now() - interval '1 minute' WHERE id = $1"
	mustExec(t, pool, failBefore, retry)

	started := make(chan string, workerCount)
	finish := make(chan struct{})
	startRunner(t, pool, handlersFor(func(_ context.Context, data string) error {
		select {
		case started <- data:
		default:
		}

		<-finish

		return nil
	}))
	t.Cleanup(func() { close(finish) })

	if first, second := receive(t, started), receive(t, started); first != "retry" && second != "retry" {
		t.Error("two newer jobs ran first")
	}
}

func TestPermanentErrorIsNotTriedAgain(t *testing.T) {
	t.Parallel()

	broken := jobs.Permanent(errors.New("broken file"))

	tests := map[string]struct {
		result error
		want   string
	}{
		"marked":  {broken, "broken file"},
		"wrapped": {fmt.Errorf("read: %w", broken), "read: broken file"},
		"joined":  {errors.Join(errors.New("first"), broken), "first\nbroken file"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := newDatabase(t)
			_, logs := startRunner(t, pool, handlersFor(failures(test.result)))
			id := mustAdd(t, pool, simpleJob, "data")

			job := waitForAttempt(t, pool, id, "failed", 1)
			if *job.errorText != test.want || job.finishedAt == nil {
				t.Errorf("got error %q and finish time %v", *job.errorText, job.finishedAt)
			}

			requireAttempts(t, logs, id, "failed")
		})
	}
}

func TestPermanentErrorAtTheSecondAttemptIsFinal(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	results := failures(errors.New("no answer"), jobs.Permanent(errors.New("broken file")))
	startRunner(t, pool, handlersFor(results))
	id := mustAdd(t, pool, simpleJob, "data")

	waitForRetry(t, pool, id, 1)
	makeDue(t, pool, id)
	waitForAttempt(t, pool, id, "failed", 2)
}

func TestPermanentKeepsTheError(t *testing.T) {
	if jobs.Permanent(nil) != nil {
		t.Error("no error became an error")
	}

	cause := errors.New("broken file")
	if marked := jobs.Permanent(cause); !errors.Is(marked, cause) || marked.Error() != cause.Error() {
		t.Errorf("got %v, want the same text and cause", marked)
	}
}
