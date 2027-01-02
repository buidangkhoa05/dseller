package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
)

// shutdownTimeout is shared by open requests and running jobs. With the time to record
// a result and to close the pool, a stop takes up to 9 seconds. Docker's documented default
// is to kill a container after 10, but it can be shorter, so compose.yaml and every
// deployment must set the time.
const shutdownTimeout = 6 * time.Second

// serve runs jobs and answers requests until ctx is cancelled or serving fails, and
// then stops both. It returns an error if serving failed or something was cut off.
func serve(ctx context.Context, listener net.Listener, server *http.Server, runner *jobs.Runner) error {
	// Also ends when serving fails, so that no job is taken while open requests finish.
	taking, stopTaking := context.WithCancel(ctx)
	defer stopTaking()

	runner.Start(taking)

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()

	var failure error
	select {
	case err := <-failed:
		failure = fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	stopTaking()

	return errors.Join(failure, shutDown(ctx, server, runner))
}

// shutDown gives open requests and running jobs the same time to finish.
func shutDown(ctx context.Context, server *http.Server, runner *jobs.Runner) error {
	// Without the cancellation, or a stop request would leave no time at all.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	err := server.Shutdown(ctx)
	if err != nil {
		// Cancels the requests that are still open, so they give back their connections.
		_ = server.Close()
		err = fmt.Errorf("shut down: %w", err)
	}

	return errors.Join(err, runner.Stop(ctx))
}
