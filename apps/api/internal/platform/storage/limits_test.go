package storage_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
)

const (
	short = 300 * time.Millisecond

	// never is a limit that a test does not expect to reach, and soon is clearly before it.
	never = time.Minute
	soon  = 20 * time.Second

	large = 10_000_000
)

func openLimitedStore(t *testing.T, endpoint string, limits storage.Limits) *storage.Store {
	t.Helper()

	store, err := storage.NewWithLimits(settingsFor(endpoint), limits)
	if err != nil {
		t.Fatal(err)
	}

	return store
}

// newSilentServer accepts connections, and never reads or answers. Closing it at the end also
// keeps the listener referenced: Go would close it earlier otherwise.
func newSilentServer(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	return "http://" + listener.Addr().String()
}

// newStuckServer runs the handler, and then stays silent until the test ends.
func newStuckServer(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	end := make(chan struct{})

	stuck := newServer(t, asS3(func(w http.ResponseWriter, r *http.Request) {
		handler(w, r)
		<-end
	}))
	t.Cleanup(func() { close(end) })

	return stuck.url
}

func TestNewUsesTheRealLimits(t *testing.T) {
	want := storage.Limits{Connect: 4 * time.Second, NoProgress: 5 * time.Second, Operation: 30 * time.Second}

	if got := openStore(t, settingsFor("http://storage:9000")).Limits(); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestLargeSaveToASilentServerWithTheRealLimits(t *testing.T) {
	t.Parallel()
	store := openStore(t, settingsFor(newSilentServer(t)))

	started := time.Now()
	err := store.Save(context.Background(), key, randomFile(large))

	requireFailure(t, err)

	if took := time.Since(started); took >= 10*time.Second {
		t.Fatalf("it took %v", took)
	}
}

// requireSoon runs the operation, which must fail long before the limits that are never.
func requireSoon(t *testing.T, ctx context.Context, operation func(context.Context, string) error) error {
	t.Helper()

	// Without it, an operation whose own limit is missing would stop the whole test run.
	ctx, cancel := context.WithTimeout(ctx, soon)
	defer cancel()

	started := time.Now()
	err := operation(ctx, key)
	took := time.Since(started)

	requireFailure(t, err)

	if took >= soon {
		t.Fatalf("it took %v", took)
	}

	t.Logf("it took %v", took) // shows whether the network let an address without an answer wait

	return err
}

func TestUnreachableServer(t *testing.T) {
	endpoints := map[string]string{
		"refused":      "http://127.0.0.1:1",
		"unknown name": "http://storage.invalid:9000",
		"no answer":    "http://192.0.2.1:9000", // reserved for documentation
	}

	for name, endpoint := range endpoints {
		limits := storage.Limits{Connect: short, NoProgress: never, Operation: never}
		store := openLimitedStore(t, endpoint, limits)

		for action, operation := range operations(t, store, randomFile(large)) {
			t.Run(name+" "+action, func(t *testing.T) {
				t.Parallel()
				_ = requireSoon(t, context.Background(), operation)
			})
		}
	}
}

func TestServerGoesSilent(t *testing.T) {
	readAll := func(_ http.ResponseWriter, r *http.Request) { _, _ = io.Copy(io.Discard, r.Body) }

	endpoints := map[string]string{
		"from the start": newSilentServer(t),
		"during the request": newStuckServer(t, func(_ http.ResponseWriter, r *http.Request) {
			_, _ = io.CopyN(io.Discard, r.Body, 1_000_000)
		}),
		"before the answer": newStuckServer(t, readAll),
		"during the answer": newStuckServer(t, func(w http.ResponseWriter, r *http.Request) {
			readAll(w, r)
			w.Header().Set("Content-Length", "1000")
			_, _ = io.WriteString(w, "half")
			_ = http.NewResponseController(w).Flush()
		}),
	}

	for name, endpoint := range endpoints {
		limits := storage.Limits{Connect: never, NoProgress: short, Operation: never}
		store := openLimitedStore(t, endpoint, limits)

		for action, operation := range operations(t, store, randomFile(large)) {
			if name == "during the answer" && action != "read" {
				continue // the other answers have no content to wait for
			}

			t.Run(name+" "+action, func(t *testing.T) {
				t.Parallel()
				_ = requireSoon(t, context.Background(), operation)
			})
		}
	}
}

// answerSlowly sends a header that never ends. Each byte of it is progress.
func answerSlowly(w http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)

	connection, _, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return
	}
	defer func() { _ = connection.Close() }()

	_, err = io.WriteString(connection, "HTTP/1.1 200 OK\r\nX-Slow: ")
	for err == nil {
		time.Sleep(short / 10)
		_, err = io.WriteString(connection, "a")
	}
}

// sendSlowly sends the content of a file, a byte at a time.
func sendSlowly(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Length", "1000000")

	var err error
	for err == nil && r.Context().Err() == nil {
		_, _ = io.WriteString(w, "a")
		err = http.NewResponseController(w).Flush()

		time.Sleep(short / 10)
	}
}

func TestSlowAnswerEndsAtTheLimitOfTheOperation(t *testing.T) {
	limits := storage.Limits{Connect: never, NoProgress: never, Operation: short}
	store := openLimitedStore(t, newServer(t, answerSlowly).url, limits)

	actions := operations(t, store, randomFile(10))
	slowContent := openLimitedStore(t, newServer(t, asS3(sendSlowly)).url, limits)
	actions["read slow content"] = operations(t, slowContent, storage.File{})["read"]

	for name, operation := range actions {
		t.Run(name, func(t *testing.T) {
			err := requireSoon(t, context.Background(), operation)

			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("got %v, want the limit of the operation", err)
			}
		})
	}
}

// smallBufferListener keeps the system from taking much data that the server has not read.
// The store cannot see that such data still moves.
type smallBufferListener struct{ net.Listener }

func (l smallBufferListener) Accept() (net.Conn, error) {
	connection, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}

	return connection, connection.(*net.TCPConn).SetReadBuffer(64 * 1024)
}

func TestSlowButSteadySaveSucceeds(t *testing.T) {
	t.Parallel()

	const (
		noProgress = 3 * time.Second
		step       = 512 * 1024
		pause      = 150 * time.Millisecond // 16 MiB take about 5 seconds
	)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	slow := &http.Server{
		ReadHeaderTimeout: never,
		Handler: asS3(func(_ http.ResponseWriter, r *http.Request) {
			for {
				if _, err := io.CopyN(io.Discard, r.Body, step); err != nil {
					return
				}

				time.Sleep(pause)
			}
		}),
	}
	t.Cleanup(func() { _ = slow.Close() })

	go func() { _ = slow.Serve(smallBufferListener{listener}) }()

	limits := storage.Limits{Connect: never, NoProgress: noProgress, Operation: never}
	store := openLimitedStore(t, "http://"+listener.Addr().String(), limits)
	started := time.Now()

	if err := store.Save(context.Background(), key, randomFile(storage.MaxFileSize)); err != nil {
		t.Fatal(err)
	}

	if took := time.Since(started); took <= noProgress {
		t.Fatalf("it took only %v, so it does not show that progress counts", took)
	}
}

func TestSlowButSteadyReadSucceeds(t *testing.T) {
	t.Parallel()

	const (
		noProgress = 2 * time.Second
		pause      = 150 * time.Millisecond
		steps      = 20 // together 3 seconds
	)

	steady := newServer(t, asS3(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(steps))

		for range steps {
			_, _ = io.WriteString(w, "a")
			_ = http.NewResponseController(w).Flush()

			time.Sleep(pause)
		}
	}))

	limits := storage.Limits{Connect: never, NoProgress: noProgress, Operation: never}

	got, err := openLimitedStore(t, steady.url, limits).Read(context.Background(), key)
	if err != nil || len(got.Content) != steps {
		t.Fatalf("got %d bytes, %v", len(got.Content), err)
	}
}

func TestCancelledBeforeTheOperation(t *testing.T) {
	store, server := newAcceptingStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	for name, operation := range operations(t, store, randomFile(10)) {
		t.Run(name, func(t *testing.T) {
			if err := operation(ctx, key); !errors.Is(err, context.Canceled) {
				t.Fatalf("got %v, want context.Canceled", err)
			}

			requireRequests(t, server, 0)
		})
	}
}

func TestCallerEndsARunningOperation(t *testing.T) {
	limits := storage.Limits{Connect: never, NoProgress: never, Operation: never}
	store := openLimitedStore(t, newSilentServer(t), limits)

	halfSent := newStuckServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = io.WriteString(w, "half")
		_ = http.NewResponseController(w).Flush()
	})

	actions := operations(t, store, randomFile(large))
	actions["read half"] = operations(t, openLimitedStore(t, halfSent, limits), storage.File{})["read"]

	for name, operation := range actions {
		t.Run(name+" cancelled", func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			time.AfterFunc(short, cancel)

			if err := requireSoon(t, ctx, operation); !errors.Is(err, context.Canceled) {
				t.Fatalf("got %v, want context.Canceled", err)
			}
		})

		t.Run(name+" out of time", func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), short)
			defer cancel()

			if err := requireSoon(t, ctx, operation); !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("got %v, want context.DeadlineExceeded", err)
			}
		})
	}
}
