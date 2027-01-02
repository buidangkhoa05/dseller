package jobs

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"time"
)

const (
	maxErrorLength = 2000 // characters
	maxPanicCalls  = 32

	// maxAttempts also limits the claims: a waiting job with this many is never taken. So
	// whoever resets a job by hand must set its attempt to 0.
	maxAttempts = 3

	// The first wait covers a short problem, the second a longer one or a deployment.
	firstWait  = 30 * time.Second
	secondWait = 5 * time.Minute

	stateWaiting   = "waiting"
	stateSucceeded = "succeeded"
	stateFailed    = "failed"

	textUnreadable     = "error text could not be read"
	textEndedGoroutine = "the handler ended its goroutine"
)

// result says how an attempt ended.
type result struct {
	failure    *string // nil if the job succeeded
	permanent  bool    // trying again is useless
	panicCalls []string
	ending
}

// ending says when the handler ended.
type ending struct {
	// isInTime means: before its context ended. Any other result does not count, because
	// it may only say that the context ended.
	isInTime bool
	duration time.Duration
}

func failed(text string) result { return result{failure: new(storable(text))} }

// nextState returns the state of the job after this attempt, and how long a waiting job
// has to wait.
func (r result) nextState(attempt int) (state string, wait time.Duration) {
	switch {
	case r.failure == nil:
		return stateSucceeded, 0
	case r.permanent || attempt >= maxAttempts:
		return stateFailed, 0
	case attempt == 1:
		return stateWaiting, firstWait
	default:
		return stateWaiting, secondWait
	}
}

// startHandler runs the handler in a goroutine of its own, so that neither a panic nor
// runtime.Goexit can end a worker. Exactly one result always arrives; the buffer lets
// the goroutine end when nobody waits for it any more.
func startHandler(ctx context.Context, handle handler, data []byte) <-chan result {
	results := make(chan result, 1)

	go func() {
		var seen ending
		ended := failed(textEndedGoroutine)

		// Registered first, so it runs last, whatever happens below.
		defer func() {
			ended.ending = seen
			results <- ended
		}()

		defer func() {
			if cause := recover(); cause != nil {
				// Set first, because reading the cause can end the goroutine.
				ended = failed("panic: " + textUnreadable)
				ended.panicCalls = panicCalls()
				ended.failure = failed("panic: " + readText(cause)).failure
			}
		}()

		err := seen.observe(ctx, handle, data)
		if err == nil {
			ended = result{}
			return
		}

		ended = failed(textUnreadable)
		ended = failed(readText(err))
		ended.permanent = isPermanent(err)
	}()

	return results
}

// observe runs the handler and notes when it ended, also if by a panic or runtime.Goexit,
// and before anything reads its error, which can take time.
func (e *ending) observe(ctx context.Context, handle handler, data []byte) error {
	start := time.Now()
	defer func() { *e = ending{isInTime: ctx.Err() == nil, duration: time.Since(start)} }()

	return handle(ctx, data)
}

// readText survives a cause whose own Error or String method panics. fmt.Sprint does
// so only as long as the value of that panic can be printed.
func readText(cause any) (text string) {
	text = textUnreadable
	defer func() { _ = recover() }()

	return fmt.Sprint(cause)
}

// isPermanent looks for the mark of Permanent. It survives an error whose own As or Unwrap
// method panics, and then says no.
func isPermanent(err error) (marked bool) {
	defer func() { _ = recover() }()

	var mark permanentError

	return errors.As(err, &mark)
}

// storable makes a text that PostgreSQL accepts, of a limited length.
func storable(text string) string {
	text = strings.ToValidUTF8(text, replacement)
	text = strings.ReplaceAll(text, "\x00", replacement)

	length := 0
	for position := range text {
		if length == maxErrorLength {
			return text[:position]
		}

		length++
	}

	return text
}

// panicCalls lists the calls that led to a panic. Call it directly in the deferred
// function that recovers. It is not debug.Stack, which also prints the arguments, and
// those can be seller data.
func panicCalls() []string {
	const skip = 3 // runtime.Callers, panicCalls and the deferred function

	counters := make([]uintptr, maxPanicCalls)
	frames := runtime.CallersFrames(counters[:runtime.Callers(skip, counters)])

	var calls []string
	for len(calls) < maxPanicCalls {
		frame, more := frames.Next()
		calls = append(calls, fmt.Sprintf("%s %s:%d", frame.Function, frame.File, frame.Line))

		if !more {
			break
		}
	}

	return calls
}
