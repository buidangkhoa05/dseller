package httpserver

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type pingFunc func(context.Context) error

func (f pingFunc) Ping(ctx context.Context) error { return f(ctx) }

func get(handler http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

	return rec
}

func TestRoutes(t *testing.T) {
	const (
		okBody       = `{"status":"ok"}`
		notReadyBody = `{"error":{"code":"unavailable","message":"the database is not reachable"}}`
		notFoundBody = `{"error":{"code":"not_found","message":"no such resource"}}`
	)

	up := pingFunc(func(context.Context) error { return nil })
	down := pingFunc(func(context.Context) error { return errors.New("password=secret") })

	tests := []struct {
		name   string
		path   string
		db     Pinger
		status int
		body   string
	}{
		{name: "alive without database", path: "/healthz", db: down, status: http.StatusOK, body: okBody},
		{name: "ready", path: "/readyz", db: up, status: http.StatusOK, body: okBody},
		{
			name:   "not ready hides the cause",
			path:   "/readyz",
			db:     down,
			status: http.StatusServiceUnavailable,
			body:   notReadyBody,
		},
		{name: "unknown path", path: "/nope", db: up, status: http.StatusNotFound, body: notFoundBody},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := New(slog.New(slog.DiscardHandler), tt.db)

			rec := get(handler, tt.path)

			if got := strings.TrimSpace(rec.Body.String()); rec.Code != tt.status || got != tt.body {
				t.Fatalf("got %d %s", rec.Code, got)
			}
		})
	}
}

func TestPanicBecomesInternalError(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	panics := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })

	rec := get(withLogging(logger, panics), "/x")

	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "boom") {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}

	if !strings.Contains(logs.String(), "boom") || !strings.Contains(logs.String(), "status=500") {
		t.Fatalf("log misses the panic or status: %s", logs.String())
	}
}
