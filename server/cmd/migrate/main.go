package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/davidfunk13/owstats/server/internal/migrations"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(context.Background(), logger, os.Args[1:]); err != nil {
		logger.Error("migrate stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: migrate up|down")
	}
	url := os.Getenv("OWNER_DATABASE_URL")
	if url == "" {
		return errors.New("OWNER_DATABASE_URL is not set")
	}
	return migrations.Run(ctx, logger, url, migrations.Command(args[0]))
}
