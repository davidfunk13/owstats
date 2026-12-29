package database

import "testing"

func TestAPIUserOnlyReadsGameData(t *testing.T) {
	pool := connectAsAPI(t)

	for _, table := range []string{"sub_roles", "heroes", "map_types", "maps", "submaps", "ranks", "ranked_modes"} {
		t.Run(table, func(t *testing.T) {
			var reads, writes bool
			const query = `
				SELECT has_table_privilege($1, 'SELECT'),
				       has_table_privilege($1, 'INSERT, UPDATE, DELETE, TRUNCATE')`
			if err := pool.QueryRow(t.Context(), query, table).Scan(&reads, &writes); err != nil {
				t.Fatalf("read the API user's rights on %s: %v", table, err)
			}
			if !reads || writes {
				t.Errorf("API user on %s: reads %t, writes %t, want true, false", table, reads, writes)
			}
		})
	}
}
