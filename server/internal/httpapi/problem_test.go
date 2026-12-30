package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
)

func TestUnmatchedRequestsGetAProblem(t *testing.T) {
	tests := []struct {
		method string
		path   string
		want   problem
		allow  string
	}{
		{http.MethodGet, "/nope", problem{Title: "Not Found", Status: http.StatusNotFound}, ""},
		{http.MethodPost, "/health", problem{Title: "Method Not Allowed", Status: http.StatusMethodNotAllowed}, "GET, HEAD"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			response := httptest.NewRecorder()

			NewHandler(slog.New(slog.DiscardHandler), fakeDatabase{}, nil).ServeHTTP(response, request)

			checkProblem(t, response, tt.want)
			if got := response.Header().Get("Allow"); got != tt.allow {
				t.Errorf("Allow = %q, want %q", got, tt.allow)
			}
		})
	}
}

func TestUnexpectedErrorIsLoggedAndHidden(t *testing.T) {
	const cause = "database password rejected"
	var log bytes.Buffer
	broken := func(http.ResponseWriter, *http.Request) error { return errors.New(cause) }
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	handle(slog.New(slog.NewTextHandler(&log, nil)), broken).ServeHTTP(response, request)

	if body := response.Body.String(); strings.Contains(body, cause) {
		t.Errorf("body = %s, want no mention of %q", body, cause)
	}
	if !strings.Contains(log.String(), cause) {
		t.Errorf("log = %q, want it to contain %q", log.String(), cause)
	}
	checkProblem(t, response, problem{Title: "Internal Server Error", Status: http.StatusInternalServerError})
}

func TestCrashIsLoggedAndHidden(t *testing.T) {
	const crashedIn = "listHeroes"
	var log bytes.Buffer
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/heroes", nil)
	response := httptest.NewRecorder()

	NewHandler(slog.New(slog.NewTextHandler(&log, nil)), fakeDatabase{}, nil).ServeHTTP(response, request)

	if !strings.Contains(log.String(), crashedIn) {
		t.Errorf("log = %q, want it to contain %q", log.String(), crashedIn)
	}
	checkProblem(t, response, problem{Title: "Internal Server Error", Status: http.StatusInternalServerError})
}

func TestStuckRequestIsStopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stuck := func(_ http.ResponseWriter, r *http.Request) error {
			<-r.Context().Done()
			return r.Context().Err()
		}
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		response := httptest.NewRecorder()

		handle(slog.New(slog.DiscardHandler), stuck).ServeHTTP(response, request)

		checkProblem(t, response, problem{Title: "Internal Server Error", Status: http.StatusInternalServerError})
	})
}

func checkProblem(t *testing.T, response *httptest.ResponseRecorder, want problem) {
	t.Helper()
	if response.Code != want.Status {
		t.Errorf("status = %d, want %d", response.Code, want.Status)
	}
	if got, want := response.Header().Get("Content-Type"), "application/problem+json"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
	var got problem
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	if got != want {
		t.Errorf("problem = %+v, want %+v", got, want)
	}
}
