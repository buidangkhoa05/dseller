//go:build integration

package jobs_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database/dbtest"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/logtest"
)

const (
	maxErrorLength = 2000
	unreadable     = "error text could not be read"
)

// errorFunc is an error whose text comes from a function, which can misbehave.
type errorFunc func() string

func (f errorFunc) Error() string { return f() }

// explosive panics whenever it is read, also as the value of its own panic.
type explosive struct{}

func (e explosive) Error() string { panic(e) }

// hostile is an error that misbehaves when its cause is looked for.
type hostile struct{ as, unwrap func() }

func (hostile) Error() string { return "hostile" }

func (h hostile) As(any) bool {
	if h.as != nil {
		h.as()
	}

	return false
}

func (h hostile) Unwrap() error {
	if h.unwrap != nil {
		h.unwrap()
	}

	return nil
}

type explosiveData struct{}

func (*explosiveData) UnmarshalJSON([]byte) error { panic("cannot read this") }

func TestFailedJobsAreTriedAgainAndTheNextOneRuns(t *testing.T) {
	tests := map[string]struct {
		handle func(context.Context, string) error
		want   string
	}{
		"error": {
			handle: func(context.Context, string) error { return errors.New("no such file") },
			want:   "no such file",
		},
		"panic": {
			handle: func(context.Context, string) error { panic("boom") },
			want:   "panic: boom",
		},
		"panic with nil": {
			handle: func(context.Context, string) error { panic(nil) },
			want:   "panic: " + new(runtime.PanicNilError).Error(),
		},
		"ended goroutine": {
			handle: func(context.Context, string) error { runtime.Goexit(); return nil },
			want:   "the handler ended its goroutine",
		},
		"error text that panics": {
			handle: func(context.Context, string) error { return explosive{} },
			want:   unreadable,
		},
		"panic text that panics": {
			handle: func(context.Context, string) error { panic(explosive{}) },
			want:   "panic: " + unreadable,
		},
		"error text that ends the goroutine": {
			handle: func(context.Context, string) error {
				return errorFunc(func() string { runtime.Goexit(); return "" })
			},
			want: unreadable,
		},
		"panic text that ends the goroutine": {
			handle: func(context.Context, string) error {
				panic(errorFunc(func() string { runtime.Goexit(); return "" }))
			},
			want: "panic: " + unreadable,
		},
		"text that PostgreSQL refuses": {
			handle: func(context.Context, string) error { return errors.New("a\x00b\xffc") },
			want:   "a\uFFFDb\uFFFDc",
		},
		"error whose Unwrap panics": {
			handle: func(context.Context, string) error { return hostile{unwrap: func() { panic("no") }} },
			want:   "hostile",
		},
		"error whose As panics": {
			handle: func(context.Context, string) error { return hostile{as: func() { panic("no") }} },
			want:   "hostile",
		},
		"error whose As ends the goroutine": {
			handle: func(context.Context, string) error { return hostile{as: runtime.Goexit} },
			want:   "hostile",
		},
		"panic with a permanent error": {
			handle: func(context.Context, string) error { panic(jobs.Permanent(errors.New("broken"))) },
			want:   "panic: broken",
		},
		"long text": {
			handle: func(context.Context, string) error { return errors.New(strings.Repeat("ế", maxErrorLength+1)) },
			want:   strings.Repeat("ế", maxErrorLength),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			pool := newDatabase(t)
			addJob := func() int64 { return mustAdd(t, pool, simpleJob, "data") }

			requireFailure(t, pool, handlersFor(test.handle), addJob, test.want)
		})
	}
}

// requireFailure adds one failing job for each of the two workers, and then a job that
// runs only if a worker is left.
func requireFailure(
	t *testing.T, pool *pgxpool.Pool, handlers jobs.Handlers, addJob func() int64, want string,
) {
	t.Helper()

	const nextJob = jobs.Type[string]("test.next")
	jobs.Handle(handlers, nextJob, succeed)

	failing := []int64{addJob(), addJob()}
	next := mustAdd(t, pool, nextJob, "data")
	startRunner(t, pool, handlers)

	for _, id := range failing {
		job := waitForRetry(t, pool, id, 1)
		if job.errorText == nil || job.finishedAt != nil {
			t.Fatalf("got %+v, want an error text and no finish time", job)
		}

		if *job.errorText != want {
			t.Errorf("got error %q, want %q", *job.errorText, want)
		}
	}

	waitForState(t, pool, next, "succeeded")
}

func TestJobsThatCannotReachTheirHandlerAreTriedAgain(t *testing.T) {
	t.Run("no handler", func(t *testing.T) {
		pool := newDatabase(t)
		addJob := func() int64 { return mustAdd(t, pool, simpleJob, "data") }

		requireFailure(t, pool, jobs.Handlers{}, addJob, "no handler for job type test.simple")
	})

	t.Run("data of another type", func(t *testing.T) {
		pool := newDatabase(t)
		addJob := func() int64 { return mustAdd(t, pool, jobs.Type[int](simpleJob), 7) }

		requireFailure(t, pool, handlersFor(succeed), addJob,
			"read job data: json: cannot unmarshal number into Go value of type string")
	})

	t.Run("data that panics", func(t *testing.T) {
		const jobType = jobs.Type[explosiveData]("test.explosive")
		pool := newDatabase(t)
		addJob := func() int64 { return mustAdd(t, pool, jobs.Type[string](jobType), "data") }
		handlers := jobs.Handlers{}
		jobs.Handle(handlers, jobType, func(context.Context, explosiveData) error { return nil })

		requireFailure(t, pool, handlers, addJob, "panic: cannot read this")
	})
}

const secretNumber = 7_311_902_554

type secretData struct {
	Name  string
	Price int
}

// panicWith uses its arguments after the panic too, so that Go keeps them and a full
// stack trace would print them.
//
//go:noinline
func panicWith(name string, price int) int {
	if price > 0 {
		panic(fmt.Sprintf("%s costs %d", name, price))
	}

	return price + len(name)
}

func TestLogsNeverShowTheData(t *testing.T) {
	tests := map[string]func(context.Context, string) error{
		"error":     func(_ context.Context, data string) error { return errors.New(data) },
		"permanent": func(_ context.Context, data string) error { return jobs.Permanent(errors.New(data)) },
		"panic": func(_ context.Context, data string) error {
			var decoded secretData
			if err := json.Unmarshal([]byte(data), &decoded); err != nil {
				return err
			}

			return fmt.Errorf("unreachable %d", panicWith(decoded.Name, decoded.Price))
		},
	}

	data, err := json.Marshal(secretData{Name: secret, Price: secretNumber})
	if err != nil {
		t.Fatal(err)
	}

	for name, handle := range tests {
		t.Run(name, func(t *testing.T) {
			pool := newDatabase(t)
			_, logs := startRunner(t, pool, handlersFor(handle))
			id := mustAdd(t, pool, simpleJob, string(data))

			state, result := "waiting", "retry"
			if name == "permanent" {
				state, result = "failed", "failed"
			}

			job := waitForAttempt(t, pool, id, state, 1)
			if !strings.Contains(*job.errorText, secret) {
				t.Errorf("the table has %q, want the whole text", *job.errorText)
			}

			line := requireResultLine(t, logs, id, result)
			requireNoSecret(t, logs.Text())

			if name == "panic" {
				requirePanicPosition(t, line)
			}
		})
	}
}

func requireNoSecret(t *testing.T, text string) {
	t.Helper()

	forms := []string{secret, strconv.Itoa(secretNumber), strconv.FormatInt(secretNumber, 16)}
	for _, form := range forms {
		if strings.Contains(strings.ToLower(text), strings.ToLower(form)) {
			t.Errorf("the log shows %q: %s", form, text)
		}
	}
}

func requirePanicPosition(t *testing.T, line map[string]any) {
	t.Helper()
	position := fmt.Sprint(line["panic_at"])

	if !strings.Contains(position, "panicWith") || !strings.Contains(position, "result_test.go:") {
		t.Errorf("got position %q, want the function, file and line of the panic", position)
	}

	calls, _ := line["panic_at"].([]any)
	if len(calls) > 32 {
		t.Errorf("got %d calls, want at most 32", len(calls))
	}
}

func TestErrorTextIsValidInTheTable(t *testing.T) {
	pool := newDatabase(t)
	startRunner(t, pool, handlersFor(func(context.Context, string) error {
		panic(strings.Repeat("ế", maxErrorLength))
	}))

	job := waitForRetry(t, pool, mustAdd(t, pool, simpleJob, "data"), 1)

	if length := utf8.RuneCountInString(*job.errorText); length != maxErrorLength {
		t.Fatalf("got %d characters, want %d", length, maxErrorLength)
	}
}

func TestLostResultIsLoggedAndTheServerLives(t *testing.T) {
	t.Parallel()
	pool := newDatabase(t)
	admin := connectElsewhere(t, pool)
	database := pool.Config().ConnConfig.Database

	runnerPool := openAgain(t, pool.Config().ConnString())
	_, logs := startRunner(t, runnerPool, handlersFor(func(ctx context.Context, data string) error {
		if data == "cut off" {
			return cutOff(ctx, admin, database)
		}

		return nil
	}))

	id := mustAdd(t, pool, simpleJob, "cut off")
	line := waitForLostResult(t, logs, id)
	requireResultLine(t, logs, id, "succeeded")

	if line["level"] != "ERROR" || line["type"] != string(simpleJob) || line["error"] == nil {
		t.Errorf("got %v, want an error line with the type and the database error", line)
	}

	allowConnections(t, admin, database)
	pool.Reset() // its connections were ended, too
	requireState(t, pool, id, "running")
	waitForState(t, pool, mustAdd(t, pool, simpleJob, "next"), "succeeded")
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
func cutOff(ctx context.Context, admin *pgx.Conn, database string) error {
	if _, err := admin.Exec(ctx, "ALTER DATABASE "+database+" ALLOW_CONNECTIONS false"); err != nil {
		return err
	}

	const endConnections = "SELECT pg_terminate_backend(pid, 5000) FROM pg_stat_activity WHERE datname = $1"
	_, err := admin.Exec(ctx, endConnections, database)

	return err
}

func allowConnections(t *testing.T, admin *pgx.Conn, database string) {
	t.Helper()

	_, err := admin.Exec(context.Background(), "ALTER DATABASE "+database+" ALLOW_CONNECTIONS true")
	if err != nil {
		t.Fatal(err)
	}
}

func waitForLostResult(t *testing.T, logs *logtest.Recorder, id int64) map[string]any {
	t.Helper()

	dbtest.WaitFor(t, "the line about the lost result", func() bool {
		return len(logs.Lines(t, "result not recorded")) > 0
	})

	line := logs.Lines(t, "result not recorded")[0]
	if line["id"] != float64(id) {
		t.Fatalf("got %v, want job %d", line, id)
	}

	return line
}

func TestResultOfADeletedJobIsLost(t *testing.T) {
	pool := newDatabase(t)
	_, logs := startRunner(t, pool, handlersFor(func(ctx context.Context, _ string) error {
		_, err := pool.Exec(ctx, "DELETE FROM jobs.job")
		return err
	}))

	line := waitForLostResult(t, logs, mustAdd(t, pool, simpleJob, "data"))

	if cause, found := line["error"]; found {
		t.Fatalf("got error %v, but the database made none", cause)
	}
}
