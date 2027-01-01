package jobs

import (
	"context"
	"fmt"
	"runtime"
	"strings"
)

const (
	maxErrorLength = 2000 // characters
	maxPanicCalls  = 32

	textUnreadable     = "error text could not be read"
	textEndedGoroutine = "the handler ended its goroutine"
)

// result says how a job ended.
type result struct {
	failure    *string // nil if the job succeeded
	panicCalls []string
}

func failed(text string) result { return result{failure: new(storable(text))} }

func (r result) state() string {
	if r.failure == nil {
		return stateSucceeded
	}

	return stateFailed
}

// startHandler runs the handler in a goroutine of its own, so that neither a panic nor
// runtime.Goexit can end a worker. Exactly one result always arrives; the buffer lets
// the goroutine end when nobody waits for it any more.
func startHandler(ctx context.Context, handle handler, data []byte) <-chan result {
	results := make(chan result, 1)

	go func() {
		ended := failed(textEndedGoroutine)

		// Registered first, so it runs last, whatever happens below.
		defer func() { results <- ended }()

		defer func() {
			if cause := recover(); cause != nil {
				// Set first, because reading the cause can end the goroutine.
				ended = failed("panic: " + textUnreadable)
				ended.panicCalls = panicCalls()
				ended.failure = failed("panic: " + readText(cause)).failure
			}
		}()

		err := handle(ctx, data)
		if err == nil {
			ended = result{}
			return
		}

		ended = failed(textUnreadable)
		ended = failed(readText(err))
	}()

	return results
}

// readText survives a cause whose own Error or String method panics. fmt.Sprint does
// so only as long as the value of that panic can be printed.
func readText(cause any) (text string) {
	text = textUnreadable
	defer func() { _ = recover() }()

	return fmt.Sprint(cause)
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
