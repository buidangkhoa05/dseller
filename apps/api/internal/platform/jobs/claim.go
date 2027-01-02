package jobs

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// attempt is one run of a claimed job. It keeps the claim while the handler runs.
type attempt struct {
	queue   queue
	logger  *slog.Logger
	claimed job
	results <-chan result
	cancel  context.CancelFunc // ends the handler's context
}

// wait returns the handler's result, or nil if the limit of the stop, which ends working,
// came first. It waits also after the claim was lost: otherwise handlers that ignore their
// context could pile up.
func (a *attempt) wait(working context.Context) (ended *result, isLost bool) {
	ended, isLost = a.hold(working)
	if ended != nil || !isLost {
		return ended, false
	}

	a.logger.Error("claim lost")
	a.cancel()

	select {
	case late := <-a.results:
		return &late, true
	case <-working.Done():
		return a.resultSoFar(), true
	}
}

// hold renews the claim until the handler returns, working ends or the claim is lost. It
// does all this in one goroutine, so that no renewal can follow the recording.
func (a *attempt) hold(working context.Context) (ended *result, isLost bool) {
	renewals := time.NewTicker(a.queue.times.renewInterval)
	defer renewals.Stop()

	for !isLost {
		select {
		case result := <-a.results:
			return &result, false
		case <-working.Done():
			return a.resultSoFar(), false
		case <-time.After(time.Until(a.claimed.leaseEnd)):
			isLost = true
		case <-renewals.C:
			isLost = !a.renew(working)
		}
	}

	return a.resultSoFar(), true
}

// resultSoFar finds a result that arrived while a renewal kept the worker waiting.
func (a *attempt) resultSoFar() *result {
	select {
	case ended := <-a.results:
		return &ended
	default:
		return nil
	}
}

// renew returns false if the claim is lost. Any other failure may pass until the next try.
func (a *attempt) renew(working context.Context) (isHeld bool) {
	// When a renewal and the end of the lease are due together, select picks one at random.
	if !time.Now().Before(a.claimed.leaseEnd) {
		return false
	}

	leaseEnd, err := a.queue.renew(working, a.claimed)
	if err == nil {
		a.claimed.leaseEnd = leaseEnd
		return true
	}

	if errors.Is(err, errNotHeld) {
		return false
	}

	if working.Err() == nil {
		a.logger.Warn("renewing a claim failed", "error", err)
	}

	return true
}
