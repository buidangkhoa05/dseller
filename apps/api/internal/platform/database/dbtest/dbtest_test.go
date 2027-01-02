//go:build integration

package dbtest_test

import (
	"context"
	"testing"
	"time"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database/dbtest"
)

// A test that fails in the middle of a transaction must not stop the whole run.
func TestDatabaseIsRemovedDespiteAnOpenTransaction(t *testing.T) {
	const limit = 10 * time.Second

	var ended time.Time

	t.Run("test with an open transaction", func(t *testing.T) {
		transaction, err := dbtest.New(t).Begin(context.Background())
		if err != nil {
			t.Fatal(err)
		}

		// Without this, a clean-up that waits for the transaction would wait for ever.
		time.AfterFunc(limit, func() { _ = transaction.Rollback(context.Background()) })

		ended = time.Now()
	})

	if took := time.Since(ended); took >= limit {
		t.Fatalf("removing the database took %v", took)
	}
}
