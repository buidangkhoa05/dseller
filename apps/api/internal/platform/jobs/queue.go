package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	claimTimeout  = 5 * time.Second
	recordTimeout = 2 * time.Second
)

// errStopped means that no job was claimed, because no more may be taken.
var errStopped = errors.New("no more jobs are taken")

// queue runs all queries on the job table except Add.
type queue struct {
	pool *pgxpool.Pool
}

// job is one claimed row.
type job struct {
	id      int64
	jobType string
	data    []byte
	attempt int // with the id, it is the claim: every later claim has a higher number
}

// take marks the job that has been due longest as running and returns it. Its time limit includes
// the wait for a connection, and finds a database that no longer answers.
//
// The wait ends with taking. Once the query is sent only working ends it, because
// PostgreSQL may already have saved the claim.
func (q queue) take(taking, working context.Context) (job, error) {
	deadline := time.Now().Add(claimTimeout)

	conn, err := q.acquire(taking, deadline)
	if err != nil {
		return job{}, err
	}
	defer conn.Release()

	ctx, cancel := context.WithDeadline(working, deadline)
	defer cancel()

	// "id = (...)", not "id IN (...)", which PostgreSQL may run more than once.
	const query = `
		UPDATE jobs.job SET state = 'running', attempt = attempt + 1, started_at = now()
		WHERE id = (
			SELECT id FROM jobs.job
			WHERE state = 'waiting' AND due_at <= now() AND attempt < $1
			ORDER BY due_at, id LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING id, type, data, attempt`

	var claimed job
	row := conn.QueryRow(ctx, query, maxAttempts)
	err = row.Scan(&claimed.id, &claimed.jobType, &claimed.data, &claimed.attempt)

	return claimed, err
}

// acquire returns errStopped if taking has ended, also when a connection arrived.
func (q queue) acquire(taking context.Context, deadline time.Time) (*pgxpool.Conn, error) {
	ctx, cancel := context.WithDeadline(taking, deadline)
	defer cancel()

	conn, err := q.pool.Acquire(ctx)
	if taking.Err() == nil {
		return conn, err
	}

	if err == nil {
		conn.Release()
	}

	return nil, errStopped
}

// record saves how an attempt ended. It returns false if the claim is not valid any more.
func (q queue) record(ctx context.Context, claimed job, ended result) (bool, error) {
	// Not ended by ctx, or a result just before the limit would be lost.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	state, wait := ended.nextState(claimed.attempt)

	const query = `
		UPDATE jobs.job
		SET state = $3, error = $4, due_at = now() + $5,
			finished_at = CASE WHEN $3 <> 'waiting' THEN now() END
		WHERE id = $1 AND attempt = $2 AND state = 'running'`

	updated, err := q.pool.Exec(ctx, query, claimed.id, claimed.attempt, state, ended.failure, wait)

	return updated.RowsAffected() > 0, err
}
