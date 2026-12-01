//go:build integration

package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nicograef/what-the-flag/internal/config"
)

// TestPool opens a pool on the database the environment names and closes it
// in Cleanup. Missing environment fails the test, never skips it.
func TestPool(tb testing.TB) *pgxpool.Pool {
	tb.Helper()
	dbURL, err := config.DatabaseURL(os.Getenv)
	if err != nil {
		tb.Fatalf("test database: %v", err)
	}
	// A Cleanup may open a pool, and Cleanup runs after the test's context is canceled.
	pool, err := NewPool(context.WithoutCancel(tb.Context()), dbURL)
	if err != nil {
		tb.Fatalf("test database: %v", err)
	}
	tb.Cleanup(pool.Close)
	return pool
}

// TestTx begins a transaction on a TestPool and rolls it back in Cleanup.
func TestTx(tb testing.TB) pgx.Tx {
	tb.Helper()
	pool := TestPool(tb)
	tx, err := pool.Begin(tb.Context())
	if err != nil {
		tb.Fatalf("begin test transaction: %v", err)
	}
	tb.Cleanup(func() {
		// Cleanup runs after the test's context is canceled.
		if err := tx.Rollback(context.WithoutCancel(tb.Context())); err != nil {
			tb.Errorf("roll back test transaction: %v", err)
		}
	})
	return tx
}
