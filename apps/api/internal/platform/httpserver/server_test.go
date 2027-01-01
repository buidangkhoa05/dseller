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

func TestRoutes(t *testing.T) {
	up := pingFunc(func(context.Context) error { return nil })
	down := pingFunc(func(context.Context) error { return errors.New("password=secret") })
	tests := []struct {
		name, path string
		db         Pinger
		status     int
		body       string
	}{
		{"alive without database", "/healthz", down, http.StatusOK, `{"status":"ok"}`},
		{"ready", "/readyz", up, http.StatusOK, `{"status":"ok"}`},
		{"not ready hides the cause", "/readyz", down, http.StatusServiceUnavailable, `{"error":{"code":"unavailable","message":"the database is not reachable"}}`},
		{"unknown path", "/nope", up, http.StatusNotFound, `{"error":{"code":"not_found","message":"no such resource"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := New(slog.New(slog.DiscardHandler), tt.db)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if got := strings.TrimSpace(rec.Body.String()); rec.Code != tt.status || got != tt.body {
				t.Fatalf("got %d %s", rec.Code, got)
			}
		})
	}
}

func TestPanicBecomesInternalError(t *testing.T) {
	var logs bytes.Buffer
	handler := withLogging(slog.New(slog.NewTextHandler(&logs, nil)), http.HandlerFunc(
		func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))

	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "boom") {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(logs.String(), "boom") || !strings.Contains(logs.String(), "status=500") {
		t.Fatalf("log misses the panic or status: %s", logs.String())
	}
}
