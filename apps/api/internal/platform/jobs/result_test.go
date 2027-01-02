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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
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
	t.Parallel()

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
			t.Parallel()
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
