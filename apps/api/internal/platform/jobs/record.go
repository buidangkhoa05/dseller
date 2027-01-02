package jobs

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// finish logs and records a result that counts.
func (r *Runner) finish(working context.Context, logger *slog.Logger, claimed job, ended result) {
	logResult(logger, claimed, ended)

	for hasFailed := false; ; hasFailed = true {
		err := r.queue.record(working, claimed, ended)
		if err == nil {
			return
		}

		if errors.Is(err, errNotHeld) {
			logNotHeld(logger, hasFailed)
			return
		}

		logger.Warn("recording a result failed", "error", err)

		if !r.canRecordAgain(working, claimed) {
			logger.Error("result not recorded", "error", err)
			return
		}
	}
}

// canRecordAgain waits for the next try. Another one is useful until the lease ends, because
// then the job is taken again, and possible until the limit of the stop.
func (r *Runner) canRecordAgain(working context.Context, claimed job) bool {
	select {
	case <-time.After(r.queue.times.recordPause):
	case <-working.Done():
	}

	if working.Err() != nil {
		r.interrupted.Store(true)
		return false
	}

	return time.Now().Before(claimed.leaseEnd)
}

// logNotHeld is also right after a try whose answer was lost: that one can have been saved.
func logNotHeld(logger *slog.Logger, hasFailedBefore bool) {
	if hasFailedBefore {
		logger = logger.With("maybe_recorded", true)
	}

	logger.Error("result not recorded")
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
