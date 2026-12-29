package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthReportsOK(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	NewHandler(slog.New(slog.DiscardHandler)).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := response.Header().Get("Content-Type"), "application/json"; got != want {
		t.Errorf("GET /health Content-Type = %q, want %q", got, want)
	}

	var got health
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("decode GET /health body: %v", err)
	}
	if want := (health{Status: "ok"}); got != want {
		t.Errorf("GET /health body = %+v, want %+v", got, want)
	}
}
