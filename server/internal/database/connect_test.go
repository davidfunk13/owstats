package database_test

import (
	"testing"

	"github.com/davidfunk13/owstats/server/internal/database/databasetest"
)

func TestAPIUserCannotSkipRowRules(t *testing.T) {
	pool := databasetest.Connect(t)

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
