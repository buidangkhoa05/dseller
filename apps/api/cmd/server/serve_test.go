//go:build integration

package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database/dbtest"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/logtest"
)

const testJob = jobs.Type[string]("test.job")

// workerCount is the number of jobs that one server runs at the same time.
const workerCount = 2

// busyServer is serving with one open request and a running job in every worker. They
// wait until the test finishes them.
type busyServer struct {
	pool     *pgxpool.Pool
	listener net.Listener
	jobs     []int64

	signal        context.CancelFunc // the stop request
	stopping      chan struct{}      // closed when serve has begun to stop
	result        chan error
	finishJobs    chan struct{}
	finishRequest chan struct{}
	requestCtx    context.Context
	response      chan string // empty if the request was cut off
}

func startBusyServer(t *testing.T) *busyServer {
	t.Helper()

	// The server has its own pool, which the test may leave with a stuck connection.
	pool := newJobDatabase(t)
	serverPool, err := database.Open(context.Background(), databaseURL(pool))
	if err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	ctx, signal := context.WithCancel(context.Background())
	t.Cleanup(signal)

	busy := &busyServer{
		pool:          pool,
		listener:      listener,
		signal:        signal,
		stopping:      make(chan struct{}),
		result:        make(chan error, 1),
		finishJobs:    make(chan struct{}),
		finishRequest: make(chan struct{}),
		response:      make(chan string, 1),
	}

	jobStarted := make(chan struct{}, workerCount)
	requestStarted := make(chan context.Context, 1)
	logger, _ := logtest.New()
	runner := jobs.NewRunner(logger, serverPool, busy.handlers(serverPool, jobStarted))
	server := newServer(busy.httpHandler(requestStarted))
	server.RegisterOnShutdown(func() { close(busy.stopping) })

	// As run does it: serve, then close the pool.
	go func() {
		err := serve(ctx, listener, server, runner)
		database.Close(serverPool)
		busy.result <- err
	}()

	go busy.request()

	for range workerCount {
		busy.jobs = append(busy.jobs, addJob(t, pool))
		<-jobStarted
	}

	busy.requestCtx = <-requestStarted

	return busy
}

// handlers returns a handler that ignores its context and keeps a connection.
func (b *busyServer) handlers(pool *pgxpool.Pool, started chan<- struct{}) jobs.Handlers {
	handlers := jobs.Handlers{}
	jobs.Handle(handlers, testJob, func(ctx context.Context, _ string) error {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			return err
		}
		defer conn.Release()

		started <- struct{}{}
		<-b.finishJobs

		return nil
	})

	return handlers
}

func (b *busyServer) httpHandler(started chan<- context.Context) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- r.Context()
		<-b.finishRequest
		_, _ = io.WriteString(w, "done")
	})
}

func (b *busyServer) request() {
	response, err := http.Get("http://" + b.listener.Addr().String())
	if err != nil {
		b.response <- ""
		return
	}
	defer func() { _ = response.Body.Close() }()

	body, _ := io.ReadAll(response.Body)
	b.response <- string(body)
}

func newJobDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := dbtest.New(t)

	if err := jobs.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}

	return pool
}

func addJob(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()

	id, err := jobs.Add(context.Background(), pool, testJob, "data")
	if err != nil {
		t.Fatal(err)
	}

	return id
}

func jobState(t *testing.T, pool *pgxpool.Pool, id int64) string {
	t.Helper()

	var state string
	const query = "SELECT state FROM jobs.job WHERE id = $1"
	if err := pool.QueryRow(context.Background(), query, id).Scan(&state); err != nil {
		t.Fatal(err)
	}

	return state
}

func requireJobState(t *testing.T, pool *pgxpool.Pool, id int64, want string) {
	t.Helper()

	if state := jobState(t, pool, id); state != want {
		t.Errorf("the job is %s, want %s", state, want)
	}
}

func (b *busyServer) requireJobs(t *testing.T, state string) {
	t.Helper()

	for _, id := range b.jobs {
		requireJobState(t, b.pool, id, state)
	}
}

func TestStopLetsTheRequestAndTheJobsFinish(t *testing.T) {
	tests := map[string]struct {
		stop      func(*busyServer)
		wantError bool
	}{
		"stop request":  {stop: func(b *busyServer) { b.signal() }, wantError: false},
		"serving fails": {stop: func(b *busyServer) { _ = b.listener.Close() }, wantError: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			busy := startBusyServer(t)

			test.stop(busy)
			<-busy.stopping
			later := addJob(t, busy.pool)

			close(busy.finishRequest)
			if response := <-busy.response; response != "done" {
				t.Errorf("got response %q", response)
			}

			close(busy.finishJobs)
			if err := <-busy.result; (err != nil) != test.wantError {
				t.Errorf("got error %v, want an error: %t", err, test.wantError)
			}

			busy.requireJobs(t, "succeeded")
			requireJobState(t, busy.pool, later, "waiting")
		})
	}
}

// The next tests take the real 6 seconds.

func TestStopCutsOffWhatDoesNotFinish(t *testing.T) {
	t.Parallel()
	busy := startBusyServer(t)

	start := time.Now()
	busy.signal()
	err := <-busy.result
	took := time.Since(start)

	close(busy.finishJobs)
	close(busy.finishRequest)

	if err == nil {
		t.Error("want an error")
	}

	// One after the other, the request and the jobs would take 12 seconds.
	if took < shutdownTimeout || took >= killDelay {
		t.Errorf("stopping took %v, want at least %v and less than %v", took, shutdownTimeout, killDelay)
	}

	busy.requireJobs(t, "running")
}

func TestJobsAreRecordedWhenTheRequestIsCutOff(t *testing.T) {
	t.Parallel()
	busy := startBusyServer(t)

	busy.signal()
	close(busy.finishJobs)

	if err := <-busy.result; err == nil {
		t.Error("want an error")
	}

	select {
	case <-busy.requestCtx.Done():
	case <-time.After(startTimeout):
		t.Fatal("the request's context has not ended")
	}

	if response := <-busy.response; response != "" {
		t.Errorf("got response %q, want none", response)
	}

	close(busy.finishRequest)
	busy.requireJobs(t, "succeeded")
}

func TestFailedServingTakesNoMoreJobs(t *testing.T) {
	t.Parallel()
	busy := startBusyServer(t)

	// The open request keeps the server busy until the limit, while its workers are free.
	_ = busy.listener.Close()
	<-busy.stopping
	later := addJob(t, busy.pool)
	close(busy.finishJobs)

	if err := <-busy.result; err == nil {
		t.Error("want an error")
	}

	close(busy.finishRequest)
	busy.requireJobs(t, "succeeded")
	requireJobState(t, busy.pool, later, "waiting")
}
