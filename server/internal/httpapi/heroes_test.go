package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/davidfunk13/owstats/server/internal/database"
	"github.com/davidfunk13/owstats/server/internal/database/databasetest"
)

func askForHeroes(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	pool := databasetest.Connect(t)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	response := httptest.NewRecorder()
	NewHandler(slog.New(slog.DiscardHandler), pool, database.NewHeroes(pool)).ServeHTTP(response, request)
	return response
}

func TestHeroesCanBeFiltered(t *testing.T) {
	tests := []struct {
		path        string
		wantHero    string
		wantMissing string
	}{
		{"/heroes", "Ana", ""},
		{"/heroes?role=tank", "Reinhardt", "Ana"},
		{"/heroes?subRole=tactician", "Ana", "Mercy"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			response := askForHeroes(t, tt.path)
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d, body %s", response.Code, http.StatusOK, response.Body)
			}
			var got list[hero]
			if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			names := make(map[string]bool, len(got.Data))
			for _, hero := range got.Data {
				names[hero.Name] = true
			}
			if !names[tt.wantHero] || names[tt.wantMissing] {
				t.Errorf("heroes = %v, want %q in it and %q not", got.Data, tt.wantHero, tt.wantMissing)
			}
		})
	}
}

func TestHeroesRefusesABadFilter(t *testing.T) {
	tests := []struct {
		path   string
		detail string
	}{
		{"/heroes?role=healer", "role must be tank, damage or support"},
		{"/heroes?subRole=healer", `"healer" is not a sub-role`},
		{"/heroes?rol=tank", `"rol" is not a filter here`},
		{"/heroes?role=tank&role=damage", "role can only be given once"},
		{"/heroes?subRole=%00", "subRole has characters that are not allowed"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			response := askForHeroes(t, tt.path)
			checkProblem(t, response, problem{Title: "Bad Request", Status: http.StatusBadRequest, Detail: tt.detail})
		})
	}
}
