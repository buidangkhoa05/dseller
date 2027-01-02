//go:build integration

package jobs

import (
	"cmp"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Times are the times that a test can change. Zero keeps the real one.
type Times struct {
	Lease         time.Duration
	RenewInterval time.Duration
	RenewLimit    time.Duration
	ClaimLimit    time.Duration
	RecordLimit   time.Duration
	RecordPause   time.Duration
	IdlePause     time.Duration
	ErrorPause    time.Duration
}

// NewRunnerWithTimes is NewRunner with other times.
func NewRunnerWithTimes(
	logger *slog.Logger, pool *pgxpool.Pool, handlers Handlers, changed Times,
) *Runner {
	runner := NewRunner(logger, pool, handlers)
	times := &runner.queue.times

	times.lease = cmp.Or(changed.Lease, times.lease)
	times.renewInterval = cmp.Or(changed.RenewInterval, times.renewInterval)
	times.renewLimit = cmp.Or(changed.RenewLimit, times.renewLimit)
	times.claimLimit = cmp.Or(changed.ClaimLimit, times.claimLimit)
	times.recordLimit = cmp.Or(changed.RecordLimit, times.recordLimit)
	times.recordPause = cmp.Or(changed.RecordPause, times.recordPause)
	times.idlePause = cmp.Or(changed.IdlePause, times.idlePause)
	times.errorPause = cmp.Or(changed.ErrorPause, times.errorPause)

	return runner
}
