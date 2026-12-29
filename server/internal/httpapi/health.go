package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

const pingTimeout = 2 * time.Second

type pinger interface {
	Ping(ctx context.Context) error
}

type health struct {
	Status string `json:"status"`
}

func showHealth(database pinger) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		ctx, cancel := context.WithTimeout(r.Context(), pingTimeout)
		defer cancel()
		if err := database.Ping(ctx); err != nil {
			return fmt.Errorf("%w: reach database: %w", newProblem(http.StatusServiceUnavailable), err)
		}
		return writeJSON(w, "application/json", http.StatusOK, health{Status: "ok"})
	}
}
