//go:build integration

package jobs_test

import (
	"context"
	"os"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database/dbtest"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/jobs"
)

// newFirstVersion returns a database as the first version of the job table left it,
// with one job in each state.
func newFirstVersion(t *testing.T) (pool *pgxpool.Pool, ids map[string]int64) {
	t.Helper()
	const firstFile = "migrations/00001_create_job.sql"

	sql, err := os.ReadFile(firstFile)
	if err != nil {
		t.Fatal(err)
	}

	pool = dbtest.New(t)
	files := fstest.MapFS{firstFile: {Data: sql}}
	if err := database.Migrate(context.Background(), pool, "jobs", files); err != nil {
		t.Fatal(err)
	}

	ids = map[string]int64{}
	for _, state := range []string{"waiting", "running", "succeeded", "failed"} {
		ids[state] = mustAdd(t, pool, simpleJob, state)
		mustExec(t, pool, "UPDATE jobs.job SET state = $2 WHERE id = $1", ids[state], state)
	}

	return pool, ids
}

func TestJobsOfTheFirstVersionGetTheirAttempts(t *testing.T) {
	pool, ids := newFirstVersion(t)

	if err := jobs.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}

	now := databaseTime(t, pool)
	for state, attempt := range map[string]int{"waiting": 0, "running": 1, "succeeded": 1, "failed": 1} {
		job := readJob(t, pool, ids[state])
		if job.state != state || job.attempt != attempt || job.dueAt.After(now) {
			t.Errorf("got %+v, want state %s, attempt %d and due now", job, state, attempt)
		}
	}
}
