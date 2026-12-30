package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/davidfunk13/owstats/server/internal/database"
	"github.com/davidfunk13/owstats/server/internal/httpapi"
)

const (
	defaultPort       = "8000"
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = time.Minute
	shutdownTimeout   = 10 * time.Second
)

type config struct {
	port        string
	databaseURL string
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(context.Background(), logger); err != nil {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func readConfig() (config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return config{}, errors.New("DATABASE_URL is not set")
	}
	return config{port: cmp.Or(os.Getenv("PORT"), defaultPort), databaseURL: databaseURL}, nil
}

func run(ctx context.Context, logger *slog.Logger) error {
	settings, err := readConfig()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, settings.databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	server := &http.Server{
		Addr:              net.JoinHostPort("", settings.port),
		Handler:           httpapi.NewHandler(logger, pool, database.NewHeroes(pool)),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()
	logger.Info("api starting", "port", settings.port)

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve on port %s: %w", settings.port, err)
	case <-ctx.Done():
		stop()
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down: %w", err)
	}
	return nil
}
