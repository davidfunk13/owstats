package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type health struct {
	Status string `json:"status"`
}

func healthHandler(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(health{Status: "ok"}); err != nil {
			logger.ErrorContext(r.Context(), "write health response", "error", err)
		}
	}
}
