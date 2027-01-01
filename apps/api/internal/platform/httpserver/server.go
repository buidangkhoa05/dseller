// Package httpserver builds the HTTP handler shared by all modules.
package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

const readinessTimeout = 2 * time.Second

// Pinger reports whether a dependency is reachable.
type Pinger interface {
	Ping(ctx context.Context) error
}

// New returns the root handler. /healthz says the process is alive; /readyz says
// it can also reach the database.
func New(logger *slog.Logger, db Pinger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("GET /readyz", handleReady(logger, db))
	mux.HandleFunc("/", handleNotFound)

	return withLogging(logger, mux)
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeOK(w)
}

func handleReady(logger *slog.Logger, db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			logger.WarnContext(ctx, "database not reachable", "error", err)
			WriteError(w, http.StatusServiceUnavailable, "unavailable",
				"the database is not reachable")
			return
		}

		writeOK(w)
	}
}

func handleNotFound(w http.ResponseWriter, _ *http.Request) {
	WriteError(w, http.StatusNotFound, "not_found", "no such resource")
}

func writeOK(w http.ResponseWriter) {
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
