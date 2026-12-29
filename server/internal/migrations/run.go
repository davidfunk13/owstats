package migrations

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log/slog"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed *.sql
var files embed.FS

type Command string

const (
	Up   Command = "up"
	Down Command = "down"
)

func Run(ctx context.Context, logger *slog.Logger, url string, command Command) (err error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, files)
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}

	results, err := apply(ctx, provider, command)
	if err != nil {
		return fmt.Errorf("migrate %s: %w", command, err)
	}
	for _, result := range results {
		logger.Info("migration done", "file", result.Source.Path, "direction", result.Direction)
	}
	logger.Info("migrate finished", "changes", len(results))
	return nil
}

func apply(ctx context.Context, provider *goose.Provider, command Command) ([]*goose.MigrationResult, error) {
	switch command {
	case Up:
		return provider.Up(ctx)
	case Down:
		result, err := provider.Down(ctx)
		if err != nil {
			return nil, err
		}
		return []*goose.MigrationResult{result}, nil
	default:
		return nil, fmt.Errorf("unknown command, want %q or %q", Up, Down)
	}
}
