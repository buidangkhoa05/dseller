package jobs

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	workerCount = 2

	claimTimeout  = 5 * time.Second
	recordTimeout = 2 * time.Second
	idlePause     = time.Second
	errorPause    = 5 * time.Second

	stateSucceeded = "succeeded"
	stateFailed    = "failed"
	// resultInterrupted is only logged: the job stays running in the table.
	resultInterrupted = "interrupted"
)

// errStopped means that no job was claimed, because no more may be taken.
var errStopped = errors.New("no more jobs are taken")

// Runner is a worker pool: its workers take waiting jobs from the table and run them.
type Runner struct {
	logger   *slog.Logger
	pool     *pgxpool.Pool
	handlers Handlers

	stopTaking  context.CancelFunc
	interrupt   context.CancelFunc
	workers     sync.WaitGroup
	interrupted atomic.Bool
}

// NewRunner returns a runner for these handlers. Handlers added later have no effect.
func NewRunner(logger *slog.Logger, pool *pgxpool.Pool, handlers Handlers) *Runner {
	return &Runner{logger: logger, pool: pool, handlers: maps.Clone(handlers)}
}

// Start runs jobs in the background until ctx ends. Jobs that run at that moment go
// on, so call Stop afterwards to wait for them.
func (r *Runner) Start(ctx context.Context) {
	var taking, working context.Context

	taking, r.stopTaking = context.WithCancel(ctx)
	// Not ended by ctx: a claim that PostgreSQL has already saved must not be cut off.
	working, r.interrupt = context.WithCancel(context.WithoutCancel(ctx))

	for range workerCount {
		r.workers.Go(func() { r.work(taking, working) })
	}
}

// Stop takes no more jobs and waits for the running ones. When ctx ends, it cancels
// them, and returns an error if one had not finished. Call it once, after Start.
func (r *Runner) Stop(ctx context.Context) error {
	r.stopTaking()
	defer r.interrupt()

	stopWaiting := context.AfterFunc(ctx, r.interrupt)
	defer stopWaiting()

	r.workers.Wait()

	if r.interrupted.Load() {
		return errors.New("stop jobs: not all jobs finished in time")
	}

	return nil
}

func (r *Runner) work(taking, working context.Context) {
	for taking.Err() == nil {
		pause := r.runNext(taking, working)

		select {
		case <-time.After(pause):
		case <-taking.Done():
		}
	}
}

// runNext runs one job, and returns how long to wait before the next one.
func (r *Runner) runNext(taking, working context.Context) time.Duration {
	next, err := r.claim(taking, working)
	if errors.Is(err, errStopped) {
		return 0
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return idlePause
	}

	if err != nil {
		r.logger.Error("taking a job failed", "error", err)

		if working.Err() != nil {
			// PostgreSQL may have saved the claim, so a job can be left running.
			r.interrupted.Store(true)
		}

		return errorPause
	}

	r.run(working, next)

	return 0
}

// job is one claimed row.
type job struct {
	id      int64
	jobType string
	data    []byte
}

// claim marks the oldest waiting job as running and returns it. Its time limit includes
// the wait for a connection, and finds a database that no longer answers.
//
// The wait ends with taking. Once the query is sent only working ends it, because
// PostgreSQL may already have saved the claim.
func (r *Runner) claim(taking, working context.Context) (job, error) {
	deadline := time.Now().Add(claimTimeout)

	conn, err := r.acquire(taking, deadline)
	if err != nil {
		return job{}, err
	}
	defer conn.Release()

	ctx, cancel := context.WithDeadline(working, deadline)
	defer cancel()

	// "id = (...)", not "id IN (...)", which PostgreSQL may run more than once.
	const query = `
		UPDATE jobs.job SET state = 'running', started_at = now()
		WHERE id = (
			SELECT id FROM jobs.job WHERE state = 'waiting'
			ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING id, type, data`

	var claimed job
	err = conn.QueryRow(ctx, query).Scan(&claimed.id, &claimed.jobType, &claimed.data)

	return claimed, err
}

// acquire returns errStopped if taking has ended, also when a connection arrived.
func (r *Runner) acquire(taking context.Context, deadline time.Time) (*pgxpool.Conn, error) {
	ctx, cancel := context.WithDeadline(taking, deadline)
	defer cancel()

	conn, err := r.pool.Acquire(ctx)
	if taking.Err() == nil {
		return conn, err
	}

	if err == nil {
		conn.Release()
	}

	return nil, errStopped
}

func (r *Runner) run(ctx context.Context, claimed job) {
	logger := r.logger.With("type", claimed.jobType, "id", claimed.id)
	start := time.Now()

	ended, finished := r.handle(ctx, claimed)
	duration := time.Since(start)

	if !finished {
		r.interrupted.Store(true)
		logger.Info("job", "result", resultInterrupted, "duration", duration)

		return
	}

	logResult(logger, ended, duration)
	r.record(ctx, logger, claimed.id, ended)
}

// logResult leaves out the error text, because it can contain seller data.
func logResult(logger *slog.Logger, ended result, duration time.Duration) {
	if ended.panicCalls != nil {
		logger = logger.With("panic_at", ended.panicCalls)
	}

	logger.Info("job", "result", ended.state(), "duration", duration)
}

// handle returns false if the limit came before the handler was done. A result that
// arrives after the limit does not count, because it may only say that.
func (r *Runner) handle(ctx context.Context, claimed job) (ended result, finished bool) {
	handle, known := r.handlers[claimed.jobType]
	if !known {
		return failed("no handler for job type " + claimed.jobType), true
	}

	select {
	case ended = <-startHandler(ctx, handle, claimed.data):
		return ended, ctx.Err() == nil
	case <-ctx.Done():
		return result{}, false
	}
}

// record saves how the job ended. If that fails, the job stays running.
func (r *Runner) record(ctx context.Context, logger *slog.Logger, id int64, ended result) {
	// Not ended by ctx, or a result just before the limit would be lost.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	const query = "UPDATE jobs.job SET state = $2, error = $3, finished_at = now() WHERE id = $1"

	updated, err := r.pool.Exec(ctx, query, id, ended.state(), ended.failure)
	if err != nil {
		logger.Error("result not recorded", "error", err)
		return
	}

	if updated.RowsAffected() == 0 {
		logger.Error("result not recorded")
	}
}
