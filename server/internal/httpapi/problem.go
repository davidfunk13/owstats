package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
)

type problem struct {
	Title  string `json:"title"`
	Status int    `json:"status"`
}

func newProblem(status int) problem {
	return problem{Title: http.StatusText(status), Status: status}
}

func (p problem) Error() string {
	return p.Title
}

type handler func(w http.ResponseWriter, r *http.Request) error

func handle(logger *slog.Logger, next handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := next(w, r)
		if err == nil {
			return
		}

		var answer problem
		if !errors.As(err, &answer) {
			answer = newProblem(http.StatusInternalServerError)
		}
		if answer.Status >= http.StatusInternalServerError {
			logger.ErrorContext(r.Context(), "request failed", "route", r.Pattern, "error", err)
		}
		if errors.Is(err, errSend) {
			return
		}
		if err := writeJSON(w, "application/problem+json", answer.Status, answer); err != nil {
			logger.ErrorContext(r.Context(), "write problem", "route", r.Pattern, "error", err)
		}
	})
}
