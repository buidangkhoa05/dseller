//go:build integration

package database_test

import (
	"context"
	"net"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgproto3"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database"
	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/database/dbtest"
)

// maxCloseTime is the limit of database.Close with room for a slow computer.
const maxCloseTime = 5 * time.Second

func migration(sql string) fstest.MapFS {
	return migrationFiles(map[string]string{"00001_init.sql": sql})
}

func migrationFiles(sqlByName map[string]string) fstest.MapFS {
	files := fstest.MapFS{}
	for name, sql := range sqlByName {
		files["migrations/"+name] = &fstest.MapFile{Data: []byte("-- +goose Up\n" + sql)}
	}

	return files
}

func TestMigrateKeepsEachModuleInItsOwnSchema(t *testing.T) {
	pool := dbtest.New(t)

	// Both modules use version 1 and the same table name, and must not collide.
	for _, schema := range []string{"catalog", "pricing"} {
		migrateTwice(t, pool, schema)
	}

	const countTables = `
		SELECT count(*) FROM information_schema.tables
		WHERE table_schema IN ('catalog', 'pricing')
		  AND table_name IN ('item', 'goose_db_version')`

	if tables := count(t, pool, countTables); tables != 4 {
		t.Fatalf("got %d tables, want 4", tables)
	}
}

// migrateTwice also checks that running the same migrations again does nothing.
func migrateTwice(t *testing.T, pool *pgxpool.Pool, schema string) {
	t.Helper()
	files := migration("CREATE TABLE " + schema + ".item (id int);")

	for range 2 {
		if err := database.Migrate(context.Background(), pool, schema, files); err != nil {
			t.Fatalf("migrate %s: %v", schema, err)
		}
	}
}

func count(t *testing.T, pool *pgxpool.Pool, query string) int {
	t.Helper()

	var n int
	if err := pool.QueryRow(context.Background(), query).Scan(&n); err != nil {
		t.Fatal(err)
	}

	return n
}

func TestMigrateWorksWhenServersStartTogether(t *testing.T) {
	const rounds, servers = 5, 2
	files := migration("CREATE TABLE catalog.item (id int);")

	// Each round is a test of its own, so that its connections end with it.
	for round := range rounds {
		t.Run(strconv.Itoa(round), func(t *testing.T) { migrateTogether(t, files, servers) })
	}
}

func migrateTogether(t *testing.T, files fstest.MapFS, servers int) {
	t.Helper()
	pool := dbtest.New(t)
	results := make(chan error, servers)

	// Every server is connected before the first one migrates, or they would
	// take turns.
	pools := make([]*pgxpool.Pool, servers)
	for i := range pools {
		pools[i] = openAgain(t, pool)
	}

	for _, server := range pools {
		go func() { results <- database.Migrate(context.Background(), server, "catalog", files) }()
	}

	for range servers {
		if err := <-results; err != nil {
			t.Errorf("migrate: %v", err)
		}
	}

	const countApplied = "SELECT count(*) FROM catalog.goose_db_version WHERE version_id = 1"
	if applied := count(t, pool, countApplied); applied != 1 {
		t.Errorf("version 1 recorded %d times, want once", applied)
	}
}

// The first server's migration is held up, so the second one certainly starts during it.
func TestMigrateWaitsForTheMigrationOfAnotherServer(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	gate := closeGate(t, pool)
	files := migration("CREATE TABLE catalog.item (id int);\nLOCK TABLE gate;")
	results := make(chan error, 2)
	migrate := func(server *pgxpool.Pool) { results <- database.Migrate(ctx, server, "catalog", files) }

	const countBlocked = `
		SELECT count(*) FROM pg_stat_activity
		WHERE datname = current_database() AND wait_event_type = 'Lock'`

	go migrate(openAgain(t, pool))
	dbtest.WaitFor(t, "the first migration to run", func() bool { return count(t, pool, countBlocked) == 1 })

	const countRefused = `
		SELECT count(*) FROM pg_stat_activity
		WHERE datname = current_database() AND pid <> pg_backend_pid()
		  AND query LIKE '%pg_try_advisory_lock%'`

	go migrate(openAgain(t, pool))
	dbtest.WaitFor(t, "the second server to wait", func() bool { return count(t, pool, countRefused) == 1 })

	if err := gate.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := <-results; err != nil {
			t.Errorf("migrate: %v", err)
		}
	}

	const countApplied = "SELECT count(*) FROM catalog.goose_db_version WHERE version_id = 1"
	if applied := count(t, pool, countApplied); applied != 1 {
		t.Errorf("version 1 recorded %d times, want once", applied)
	}
}

// closeGate creates the table gate and locks it until the transaction ends.
func closeGate(t *testing.T, pool *pgxpool.Pool) pgx.Tx {
	t.Helper()
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "CREATE TABLE gate ()"); err != nil {
		t.Fatal(err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })

	if _, err := tx.Exec(ctx, "LOCK TABLE gate"); err != nil {
		t.Fatal(err)
	}

	return tx
}

// openAgain returns a second pool on the same database, like a second server.
func openAgain(t *testing.T, pool *pgxpool.Pool) *pgxpool.Pool {
	t.Helper()

	second, err := database.Open(context.Background(), pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close(second) })

	return second
}

func TestStoppedMigrationLeavesNothingBehind(t *testing.T) {
	pool := dbtest.New(t)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	slow := migration("CREATE TABLE catalog.item (id int);\nSELECT pg_sleep(60);")
	result := make(chan error, 1)
	go func() { result <- database.Migrate(ctx, pool, "catalog", slow) }()

	const countSleeping = `
		SELECT count(*) FROM pg_stat_activity
		WHERE datname = current_database() AND wait_event = 'PgSleep'`

	dbtest.WaitFor(t, "the migration to run", func() bool { return count(t, pool, countSleeping) == 1 })
	stop()

	if err := <-result; err == nil {
		t.Fatal("want an error")
	}

	const countItemTables = "SELECT count(*) FROM information_schema.tables WHERE table_name = 'item'"
	if tables := count(t, pool, countItemTables); tables != 0 {
		t.Fatal("the stopped migration left its table behind")
	}

	migrateTwice(t, pool, "catalog")
}

func TestMigrateErrorNamesTheSchema(t *testing.T) {
	tests := map[string]fstest.MapFS{
		"wrong SQL":       migration("CREATE TABLEX;"),
		"no folder":       {},
		"no SQL files":    {"migrations/readme.txt": {}},
		"files elsewhere": {"00001_init.sql": {Data: []byte("-- +goose Up\nSELECT 1;")}},
	}

	for name, files := range tests {
		t.Run(name, func(t *testing.T) {
			err := database.Migrate(context.Background(), dbtest.New(t), "catalog", files)

			requireErrorNaming(t, err, "catalog")
		})
	}
}

func requireErrorNaming(t *testing.T, err error, schema string) {
	t.Helper()

	if err == nil || !strings.Contains(err.Error(), schema) {
		t.Fatalf("got %v, want an error that names %s", err, schema)
	}
}

func TestMigrateWithDifferentVersionsOfTheServer(t *testing.T) {
	first := map[string]string{"00001_a.sql": "SELECT 1;"}
	late := map[string]string{"00001_a.sql": "SELECT 1;", "00002_b.sql": "SELECT 1;", "00003_c.sql": "SELECT 1;"}
	newer := map[string]string{"00001_a.sql": "SELECT 1;", "00003_c.sql": "SELECT 1;"}

	ctx := context.Background()
	pool := dbtest.New(t)
	if err := database.Migrate(ctx, pool, "catalog", migrationFiles(newer)); err != nil {
		t.Fatal(err)
	}

	t.Run("an older server starts on a newer database", func(t *testing.T) {
		if err := database.Migrate(ctx, pool, "catalog", migrationFiles(first)); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("a number below the applied ones is refused", func(t *testing.T) {
		err := database.Migrate(ctx, pool, "catalog", migrationFiles(late))

		requireErrorNaming(t, err, "catalog")
	})
}

func TestCloseClosesTheConnections(t *testing.T) {
	pool := dbtest.New(t)
	second := openAgain(t, pool)

	// PostgreSQL's own processes, such as autovacuum, come and go.
	const countConnections = `
		SELECT count(*) FROM pg_stat_activity
		WHERE datname = current_database() AND backend_type = 'client backend'`

	before := count(t, pool, countConnections)
	database.Close(second)

	dbtest.WaitFor(t, "the connection to end", func() bool {
		return count(t, pool, countConnections) == before-1
	})
}

func TestCloseDoesNotWaitForAConnectionInUse(t *testing.T) {
	pool := openAgain(t, dbtest.New(t))

	conn, err := pool.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()

	start := time.Now()
	database.Close(pool)

	if took := time.Since(start); took > maxCloseTime {
		t.Fatalf("closing took %v", took)
	}
}

func TestOpenStopsWhenTheDatabaseFallsSilent(t *testing.T) {
	address, loggedIn := silentDatabase(t)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	result := make(chan error, 1)
	go func() {
		_, err := database.Open(ctx, "postgres://postgres@"+address+"/x?sslmode=disable")
		result <- err
	}()

	<-loggedIn
	stop()

	select {
	case err := <-result:
		if err == nil {
			t.Fatal("want an error")
		}
	case <-time.After(maxCloseTime):
		t.Fatalf("still connecting %v after the stop", maxCloseTime)
	}
}

// silentDatabase accepts one login and never answers after it. The channel is
// closed when the client has sent its first query.
func silentDatabase(t *testing.T) (address string, queried <-chan struct{}) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	done := make(chan struct{})
	go func() {
		defer close(done)

		conn, err := listener.Accept()
		if err != nil {
			return
		}
		t.Cleanup(func() { _ = conn.Close() })

		acceptLogin(t, pgproto3.NewBackend(conn, conn))
	}()

	return listener.Addr().String(), done
}

// acceptLogin returns when the client has sent a message after its login.
func acceptLogin(t *testing.T, server *pgproto3.Backend) {
	if _, err := server.ReceiveStartupMessage(); err != nil {
		t.Errorf("read login: %v", err)
		return
	}

	server.Send(&pgproto3.AuthenticationOk{})
	server.Send(&pgproto3.BackendKeyData{ProcessID: 1, SecretKey: []byte{0, 0, 0, 1}})
	server.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})

	if err := server.Flush(); err != nil {
		t.Errorf("answer login: %v", err)
		return
	}

	if _, err := server.Receive(); err != nil {
		t.Errorf("read first query: %v", err)
	}
}
