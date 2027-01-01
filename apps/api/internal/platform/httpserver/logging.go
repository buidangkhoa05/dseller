package httpserver

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}

	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}

	return r.ResponseWriter.Write(body)
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// withLogging is a Decorator around a handler: it logs each request and turns a
// panic into an internal error instead of a dropped connection.
func withLogging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w}

		// Deferred calls run last first: recover, then log the final status.
		defer logRequest(logger, rec, r, time.Now())
		defer recoverPanic(logger, rec, r)

		next.ServeHTTP(rec, r)
	})
}

// recoverPanic must be deferred directly, or recover returns nothing.
func recoverPanic(logger *slog.Logger, rec *statusRecorder, r *http.Request) {
	cause := recover()
	if cause == nil {
		return
	}

	logger.ErrorContext(r.Context(), "panic", "cause", cause, "stack", string(debug.Stack()))

	if rec.status == 0 {
		WriteError(rec, http.StatusInternalServerError, "internal", "something went wrong")
	}
}

// logRequest leaves out the query string, because it may carry tokens.
func logRequest(logger *slog.Logger, rec *statusRecorder, r *http.Request, start time.Time) {
	logger.InfoContext(r.Context(), "request",
		"method", r.Method,
		"path", r.URL.Path,
		"status", rec.status,
		"duration", time.Since(start))
}
