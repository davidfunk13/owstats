package database

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestEverySlugHasItsPictures(t *testing.T) {
	const assets = "../../../web/src/assets"
	tests := []struct {
		folder  string
		query   string
		endings []string
	}{
		{"heroes", "SELECT slug FROM heroes", []string{"-128.webp", "-256.webp"}},
		{"modes", "SELECT slug FROM map_types", []string{".svg"}},
		{"maps", "SELECT slug FROM maps", []string{"-320.webp", "-640.webp"}},
		{"submaps", "SELECT slug FROM submaps", []string{"-320.webp", "-640.webp"}},
		{"ranks", "SELECT slug FROM ranks", []string{".webp"}},
	}
	pool := connectAsAPI(t)

	for _, tt := range tests {
		t.Run(tt.folder, func(t *testing.T) {
			rows, err := pool.Query(t.Context(), tt.query)
			if err != nil {
				t.Fatalf("%s: %v", tt.query, err)
			}
			slugs, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				t.Fatalf("%s: %v", tt.query, err)
			}
			if len(slugs) == 0 {
				t.Fatalf("%s: no rows", tt.query)
			}
			for _, slug := range slugs {
				for _, ending := range tt.endings {
					if _, err := os.Stat(filepath.Join(assets, tt.folder, slug+ending)); err != nil {
						t.Errorf("picture for %q: %v", slug, err)
					}
				}
			}
		})
	}
}
