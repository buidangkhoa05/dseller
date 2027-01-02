package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// textInterrupted is the error of a job whose last attempt never ended.
const textInterrupted = "interrupted"

var (
	// errStopped means that no job was claimed, because no more may be taken.
	errStopped = errors.New("no more jobs are taken")

	// errNotHeld means that the claim is not valid any more, so nothing was changed.
	errNotHeld = errors.New("another server has the job, or it is gone")
)

// queue runs all queries on the job table except Add. Only PostgreSQL's clock sets the
// times in the table, because the clocks of the servers can differ.
type queue struct {
	pool  *pgxpool.Pool
	times times
}

// job is one claimed row. The claim is a lease, and the attempt is its fencing number:
// every later claim has a higher one, so a server that lost the job cannot change it.
type job struct {
	id      int64
	jobType string
	data    []byte
	attempt int

	// leaseEnd is never later than the time in the table.
	leaseEnd time.Time

	// isOver means that the job was not claimed but failed: a server claimed it for the
	// last time and never said how it ended.
	isOver bool
}

// take claims the job that has been due longest, or fails one that is over. Its time limit
// includes the wait for a connection, and finds a database that no longer answers.
//
// The wait ends with taking. Once a query is sent only working ends it, because
// PostgreSQL may already have saved the claim.
func (q queue) take(taking, working context.Context) (taken job, err error) {
	deadline := time.Now().Add(q.times.claimLimit)

	conn, err := q.acquire(taking, deadline)
	if err != nil {
		return job{}, err
	}
	defer conn.Release()

	err = q.limited(working, deadline, func(ctx context.Context) error {
		taken, err = q.failInterrupted(ctx, conn)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		// The stop request can have come during the first query.
		if taking.Err() != nil {
			return errStopped
		}

		taken, err = q.claim(ctx, conn)

		return err
	})

	return taken, err
}

// acquire returns errStopped if taking has ended, also when a connection arrived.
func (q queue) acquire(taking context.Context, deadline time.Time) (conn *pgxpool.Conn, err error) {
	err = q.limited(taking, deadline, func(ctx context.Context) error {
		conn, err = q.pool.Acquire(ctx)
		return err
	})

	if taking.Err() == nil {
		return conn, err
	}

	if err == nil {
		conn.Release()
	}

	return nil, errStopped
}

// limited runs a query with a deadline. If that ends it, the connections may be dead
// without being closed, and pgx would find out one at a time. So it replaces them all;
// those in use are only closed when they are given back.
func (q queue) limited(
	parent context.Context, deadline time.Time, query func(context.Context) error,
) error {
	ctx, cancel := context.WithDeadline(parent, deadline)
	defer cancel()

	err := query(ctx)
	if !hasAnswer(err) && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		q.pool.Reset()
	}

	return err
}

// hasAnswer says whether the database did what it was asked, also if it found no job.
func hasAnswer(err error) bool {
	return err == nil || errors.Is(err, pgx.ErrNoRows) || errors.Is(err, errNotHeld) ||
		errors.Is(err, errStopped)
}

// failInterrupted ends one job whose last claim ran out.
func (q queue) failInterrupted(ctx context.Context, conn *pgxpool.Conn) (job, error) {
	// "id = (...)", not "id IN (...)", which PostgreSQL may run more than once.
	const query = `
		UPDATE jobs.job SET state = 'failed', error = $2, finished_at = now()
		WHERE id = (
			SELECT id FROM jobs.job
			WHERE state = 'running' AND due_at <= now() AND attempt >= $1
			ORDER BY due_at, id LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING id, type, attempt`

	over := job{isOver: true}
	row := conn.QueryRow(ctx, query, maxAttempts, textInterrupted)
	err := row.Scan(&over.id, &over.jobType, &over.attempt)

	return over, err
}

func (q queue) claim(ctx context.Context, conn *pgxpool.Conn) (job, error) {
	const query = `
		UPDATE jobs.job
		SET state = 'running', attempt = attempt + 1, started_at = now(), due_at = now() + $2
		WHERE id = (
			SELECT id FROM jobs.job
			WHERE state IN ('waiting', 'running') AND due_at <= now() AND attempt < $1
			ORDER BY due_at, id LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING id, type, data, attempt`

	claimed := job{leaseEnd: time.Now().Add(q.times.lease)}
	row := conn.QueryRow(ctx, query, maxAttempts, q.times.lease)
	err := row.Scan(&claimed.id, &claimed.jobType, &claimed.data, &claimed.attempt)

	return claimed, err
}

// renew makes the claim valid for another lease, and returns its new end.
func (q queue) renew(ctx context.Context, claimed job) (leaseEnd time.Time, err error) {
	start := time.Now()
	deadline := start.Add(q.times.renewLimit)
	if claimed.leaseEnd.Before(deadline) {
		deadline = claimed.leaseEnd
	}

	const query = `
		UPDATE jobs.job SET due_at = now() + $3
		WHERE id = $1 AND attempt = $2 AND state = 'running'`

	err = q.limited(ctx, deadline, func(ctx context.Context) error {
		return q.change(ctx, query, claimed.id, claimed.attempt, q.times.lease)
	})

	return start.Add(q.times.lease), err
}

// record saves how an attempt ended. ctx does not end it: a result that arrives at the limit
// of the stop must still be saved.
func (q queue) record(ctx context.Context, claimed job, ended result) error {
	state, wait := ended.nextState(claimed.attempt)

	const query = `
		UPDATE jobs.job
		SET state = $3, error = $4, due_at = now() + $5,
			finished_at = CASE WHEN $3 <> 'waiting' THEN now() END
		WHERE id = $1 AND attempt = $2 AND state = 'running'`

	deadline := time.Now().Add(q.times.recordLimit)

	return q.limited(context.WithoutCancel(ctx), deadline, func(ctx context.Context) error {
		return q.change(ctx, query, claimed.id, claimed.attempt, state, ended.failure, wait)
	})
}

// change runs a query for the holder of a claim, and returns errNotHeld if no row matched.
func (q queue) change(ctx context.Context, query string, args ...any) error {
	changed, err := q.pool.Exec(ctx, query, args...)
	if err == nil && changed.RowsAffected() == 0 {
		return errNotHeld
	}

	return err
}
