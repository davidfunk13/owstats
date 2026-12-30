package httpapi

import (
	"log/slog"
	"net/http"
)

func NewHandler(logger *slog.Logger, database pinger, heroes heroStore) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /health", handle(logger, showHealth(database)))
	mux.Handle("GET /heroes", handle(logger, listHeroes(heroes)))

	return withoutSniffing(withUnmatched(mux, handle(logger, unmatched(mux))))
}

func withoutSniffing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func withUnmatched(mux *http.ServeMux, fallback http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern == "" {
			fallback.ServeHTTP(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func unmatched(mux *http.ServeMux) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		muxAnswer := statusRecorder{header: w.Header()}
		reply, _ := mux.Handler(r)
		reply.ServeHTTP(&muxAnswer, r)

		if muxAnswer.status < http.StatusBadRequest {
			w.WriteHeader(muxAnswer.status)
			return nil
		}
		return newProblem(muxAnswer.status)
	}
}

type statusRecorder struct {
	header http.Header
	status int
}

func (s *statusRecorder) Header() http.Header { return s.header }

func (s *statusRecorder) WriteHeader(status int) { s.status = status }

func (s *statusRecorder) Write(body []byte) (int, error) { return len(body), nil }
