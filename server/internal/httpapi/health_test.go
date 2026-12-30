package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeDatabase struct{ err error }

func (f fakeDatabase) Ping(context.Context) error { return f.err }

func TestHealthReportsOK(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	NewHandler(slog.New(slog.DiscardHandler), fakeDatabase{}, nil).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := response.Header().Get("X-Content-Type-Options"), "nosniff"; got != want {
		t.Errorf("GET /health X-Content-Type-Options = %q, want %q", got, want)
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

func TestHealthReportsDatabaseDown(t *testing.T) {
	const cause = "connection refused"
	var log bytes.Buffer
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	NewHandler(slog.New(slog.NewTextHandler(&log, nil)), fakeDatabase{err: errors.New(cause)}, nil).ServeHTTP(response, request)

	checkProblem(t, response, problem{Title: "Service Unavailable", Status: http.StatusServiceUnavailable})
	if !strings.Contains(log.String(), cause) {
		t.Errorf("log = %q, want it to contain %q", log.String(), cause)
	}
}
