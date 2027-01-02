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

const workerCount = 2

// Results that are only logged.
const (
	// resultRetry means that the job waits for its next attempt.
	resultRetry = "retry"

	// The job stays as it is in the table, and is taken again when the claim ends.
	resultInterrupted = "interrupted" // by the stop
	resultLost        = "lost"        // the claim, to another server or to the time
)

// Runner is a worker pool: its workers take due jobs from the table and run them.
type Runner struct {
	logger   *slog.Logger
	queue    queue
	handlers Handlers

	stopTaking  context.CancelFunc
	interrupt   context.CancelFunc
	workers     sync.WaitGroup
	interrupted atomic.Bool
}

// NewRunner returns a runner for these handlers. Handlers added later have no effect.
func NewRunner(logger *slog.Logger, pool *pgxpool.Pool, handlers Handlers) *Runner {
	return &Runner{
		logger:   logger,
		queue:    queue{pool: pool, times: realTimes()},
		handlers: maps.Clone(handlers),
	}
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
	next, err := r.queue.take(taking, working)
	if errors.Is(err, errStopped) {
		return 0
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return r.queue.times.idlePause
	}

	if err != nil {
		r.logger.Error("taking a job failed", "error", err)

		if working.Err() != nil {
			// PostgreSQL may have saved the claim, so a job can be left running.
			r.interrupted.Store(true)
		}

		return r.queue.times.errorPause
	}

	if next.isOver {
		r.jobLogger(next).Info("job", "result", stateFailed, "reason", textInterrupted)
		return 0
	}

	r.run(working, next)

	return 0
}

func (r *Runner) run(working context.Context, claimed job) {
	logger := r.jobLogger(claimed)

	handle, known := r.handlers[claimed.jobType]
	if !known {
		r.finish(working, logger, claimed, failed("no handler for job type "+claimed.jobType))
		return
	}

	// Cancelled only after the recording, so a context that has ended means that the job was
	// cut off.
	ctx, cancel := context.WithCancel(working)
	defer cancel()

	start := time.Now()
	results := startHandler(ctx, handle, claimed.data)
	current := attempt{queue: r.queue, logger: logger, claimed: claimed, results: results, cancel: cancel}
	ended, isLost := current.wait(working)

	if ended != nil && ended.isInTime {
		r.finish(working, logger, current.claimed, *ended)
		return
	}

	outcome := resultInterrupted
	if isLost {
		outcome = resultLost
	}

	logger.Info("job", "result", outcome, "duration", time.Since(start))

	if ended == nil || !isLost {
		r.interrupted.Store(true)
	}
}

func (r *Runner) jobLogger(claimed job) *slog.Logger {
	return r.logger.With("type", claimed.jobType, "id", claimed.id, "attempt", claimed.attempt)
}

// finish logs and records a result that counts.
func (r *Runner) finish(ctx context.Context, logger *slog.Logger, claimed job, ended result) {
	logResult(logger, claimed, ended)

	err := r.queue.record(ctx, claimed, ended)
	if errors.Is(err, errNotHeld) {
		logger.Error("result not recorded")
		return
	}

	if err != nil {
		logger.Error("result not recorded", "error", err)
	}
}

// logResult leaves out the error text, because it can contain seller data.
func logResult(logger *slog.Logger, claimed job, ended result) {
	if ended.panicCalls != nil {
		logger = logger.With("panic_at", ended.panicCalls)
	}

	name, _ := ended.nextState(claimed.attempt)
	if name == stateWaiting {
		name = resultRetry
	}

	logger.Info("job", "result", name, "duration", ended.duration)
}
