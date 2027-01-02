// Package database connects to PostgreSQL and applies each module's migrations.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

const (
	maxConns       = 10
	connectTimeout = 10 * time.Second
	closeTimeout   = time.Second

	migrationsFolder = "migrations"

	// schemaLockID keeps servers that start together from creating the same schema
	// at once, which CREATE SCHEMA IF NOT EXISTS does not prevent. The value is free to
	// choose, but must differ from goose's own lock.
	schemaLockID = 7_310_001

	// goose asks for its lock again every migrationLockInterval seconds, at most
	// migrationLockAttempts times.
	migrationLockInterval = 1
	migrationLockAttempts = 300
)

// Open returns a connection pool that has been checked to reach the server.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}

	cfg.MaxConns = maxConns
	cfg.ConnConfig.ConnectTimeout = connectTimeout

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		Close(pool)
		return nil, fmt.Errorf("reach database: %w", err)
	}

	return pool, nil
}

// Close closes the pool, but waits only a short time. Closing takes as long as the
// slowest connection, which is for ever if one is never given back, and many
// seconds if the database no longer answers.
func Close(pool *pgxpool.Pool) {
	closed := make(chan struct{})
	go func() {
		pool.Close()
		close(closed)
	}()

	select {
	case <-closed:
	case <-time.After(closeTimeout):
	}
}

// Migrate applies the pending SQL files of one module, from the folder "migrations"
// in files. The module owns the schema, which also records its applied versions,
// so modules do not collide. Locks make it safe for several servers to start at once.
func Migrate(ctx context.Context, pool *pgxpool.Pool, schema string, files fs.FS) error {
	if err := createSchema(ctx, pool, schema); err != nil {
		return err
	}

	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()

	provider, err := newMigrator(db, schema, files)
	if err != nil {
		return fmt.Errorf("load migrations of %s: %w", schema, err)
	}

	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate %s: %w", schema, err)
	}

	return nil
}

// createSchema holds a lock until its transaction ends.
func createSchema(ctx context.Context, pool *pgxpool.Pool, schema string) error {
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", schemaLockID); err != nil {
			return err
		}

		_, err := tx.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+pgx.Identifier{schema}.Sanitize())

		return err
	})

	if err != nil {
		return fmt.Errorf("create schema %s: %w", schema, err)
	}

	return nil
}

func newMigrator(db *sql.DB, schema string, files fs.FS) (*goose.Provider, error) {
	timeout := lock.WithLockTimeout(migrationLockInterval, migrationLockAttempts)
	locker, err := lock.NewPostgresSessionLocker(timeout)
	if err != nil {
		return nil, fmt.Errorf("create migration lock: %w", err)
	}

	folder, err := fs.Sub(files, migrationsFolder)
	if err != nil {
		return nil, fmt.Errorf("open folder %s: %w", migrationsFolder, err)
	}

	return goose.NewProvider(goose.DialectPostgres, db, folder,
		goose.WithTableName(schema+".goose_db_version"),
		goose.WithSessionLocker(locker))
}
