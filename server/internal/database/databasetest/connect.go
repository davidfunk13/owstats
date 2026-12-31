package databasetest

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/davidfunk13/owstats/server/internal/database"
)

func Connect(t *testing.T) *pgxpool.Pool {
	t.Helper()
	return connect(t, "DATABASE_URL")
}

func BeginAsOwner(t *testing.T) pgx.Tx {
	t.Helper()
	tx, err := connect(t, "OWNER_DATABASE_URL").Begin(t.Context())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() {
		if err := tx.Rollback(context.WithoutCancel(t.Context())); err != nil {
			t.Errorf("roll back: %v", err)
		}
	})
	return tx
}

func connect(t *testing.T, setting string) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv(setting)
	if url == "" {
		t.Fatalf("%s is not set, run make test", setting)
	}
	pool, err := database.Connect(t.Context(), url)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}
