package database

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func connectAsAPI(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Fatal("DATABASE_URL is not set, see Check it in the README")
	}
	pool, err := Connect(t.Context(), url)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestAPIUserCannotSkipRowRules(t *testing.T) {
	pool := connectAsAPI(t)

	var superuser, bypassesRowRules, createsTables bool
	const query = `
		SELECT rolsuper, rolbypassrls, has_schema_privilege('public', 'CREATE')
		FROM pg_roles WHERE rolname = current_user`
	if err := pool.QueryRow(t.Context(), query).Scan(&superuser, &bypassesRowRules, &createsTables); err != nil {
		t.Fatalf("read the API user's rights: %v", err)
	}
	if superuser || bypassesRowRules || createsTables {
		t.Errorf("API user: superuser %t, bypasses row rules %t, creates tables %t, want all false",
			superuser, bypassesRowRules, createsTables)
	}
}
