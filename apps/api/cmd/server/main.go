// Command server starts the DSeller backend.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/config"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/httpserver"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
)

const (
	// Keep this clearly below shutdownTimeout: a connection that has sent nothing yet
	// holds up a stop for this long, and Shutdown looks only about every half second.
	readHeaderTimeout = 5 * time.Second

	readTimeout  = 30 * time.Second
	writeTimeout = 60 * time.Second
	idleTimeout  = 2 * time.Minute
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, logger, os.Getenv)
	stop()

	if err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run limits the memory, prepares the database, and then serves until ctx is cancelled. It
// listens last, so nothing reaches a server whose database is not ready.
func run(ctx context.Context, logger *slog.Logger, getenv func(string) string) error {
	limitMemory()

	cfg, err := config.Load(getenv)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer database.Close(pool)

	if err := migrate(ctx, logger, pool); err != nil {
		return err
	}

	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	logger.Info("listening", "addr", listener.Addr().String())

	runner := jobs.NewRunner(logger, pool, jobs.Handlers{})

	return serve(ctx, listener, newServer(httpserver.New(logger, pool)), runner)
}

// migrate prepares the schema of every owner, in this order.
func migrate(ctx context.Context, logger *slog.Logger, pool *pgxpool.Pool) error {
	logger.Info("applying migrations")

	return jobs.Migrate(ctx, pool)
}

func newServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
}
