// Package httpserver builds the HTTP handler shared by all modules.
package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/contract"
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
	mux.Handle("GET /readyz", &readiness{logger: logger, db: db})
	mux.HandleFunc("/", handleNotFound)

	return withLogging(logger, mux)
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeOK(w)
}

// readiness answers whether the server can reach the database.
type readiness struct {
	logger *slog.Logger
	db     Pinger
}

func (h *readiness) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		h.logger.WarnContext(ctx, "database not reachable", "error", err)
		WriteError(w, http.StatusServiceUnavailable, "unavailable",
			"the database is not reachable")

		return
	}

	writeOK(w)
}

func handleNotFound(w http.ResponseWriter, _ *http.Request) {
	WriteError(w, http.StatusNotFound, "not_found", "no such resource")
}

func writeOK(w http.ResponseWriter) {
	WriteJSON(w, http.StatusOK, contract.HealthStatus{Status: contract.HealthStatusStatusOk})
}
