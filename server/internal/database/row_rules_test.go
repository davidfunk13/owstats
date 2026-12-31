package database_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/davidfunk13/owstats/server/internal/database/databasetest"
)

const (
	anaTag   = "Ana#1234"
	mercyTag = "Mercy#5678"
)

func TestPlayersOnlyReachTheirOwnProfiles(t *testing.T) {
	tx := databasetest.BeginAsOwner(t)
	ana := addPlayer(t, tx, "ana@example.com", anaTag)
	mercy := addPlayer(t, tx, "mercy@example.com", mercyTag)
	run(t, tx, "SET LOCAL ROLE owstats_api")

	if err := readWithoutAccount(t, tx); err == nil {
		t.Error("without an account: reading profiles = no error, want one")
	}

	run(t, tx, "SELECT set_config('owstats.account_id', $1::bigint::text, true)", ana)

	if got, want := visibleTags(t, tx), []string{anaTag}; !slices.Equal(got, want) {
		t.Errorf("as Ana: BattleTags = %v, want %v", got, want)
	}
	if changed := run(t, tx, "UPDATE game_profiles SET name = 'Changed'"); changed != 1 {
		t.Errorf("as Ana: updating every profile changed %d, want 1", changed)
	}
	if deleted := run(t, tx, "DELETE FROM game_profiles WHERE account_id = $1", mercy); deleted != 0 {
		t.Errorf("as Ana: deleting Mercy's profiles removed %d, want 0", deleted)
	}

	const insufficientPrivilege = "42501"
	_, err := tx.Exec(t.Context(), "INSERT INTO game_profiles (account_id, name) VALUES ($1, 'Extra')", mercy)
	var refused *pgconn.PgError
	if !errors.As(err, &refused) || refused.Code != insufficientPrivilege {
		t.Errorf("as Ana: adding a profile to Mercy = %v, want error %s", err, insufficientPrivilege)
	}
}

func addPlayer(t *testing.T, tx pgx.Tx, email, battletag string) int64 {
	t.Helper()
	const query = `
		WITH account AS (INSERT INTO accounts (email) VALUES ($1) RETURNING id)
		INSERT INTO game_profiles (account_id, name, battletag)
		SELECT id, 'Main', $2 FROM account
		RETURNING account_id`
	var accountID int64
	if err := tx.QueryRow(t.Context(), query, email, battletag).Scan(&accountID); err != nil {
		t.Fatalf("add player %s: %v", email, err)
	}
	return accountID
}

func readWithoutAccount(t *testing.T, tx pgx.Tx) error {
	t.Helper()
	attempt, err := tx.Begin(t.Context())
	if err != nil {
		t.Fatalf("begin attempt: %v", err)
	}
	_, readErr := attempt.Exec(t.Context(), "SELECT battletag FROM game_profiles")
	if err := attempt.Rollback(t.Context()); err != nil {
		t.Fatalf("roll back attempt: %v", err)
	}
	return readErr
}

func visibleTags(t *testing.T, tx pgx.Tx) []string {
	t.Helper()
	rows, err := tx.Query(t.Context(), "SELECT battletag FROM game_profiles ORDER BY battletag")
	if err != nil {
		t.Fatalf("list BattleTags: %v", err)
	}
	tags, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("list BattleTags: %v", err)
	}
	return tags
}

func run(t *testing.T, tx pgx.Tx, query string, args ...any) int64 {
	t.Helper()
	result, err := tx.Exec(t.Context(), query, args...)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return result.RowsAffected()
}
