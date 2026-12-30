package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

const requestTimeout = 5 * time.Second

type problem struct {
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
}

func newProblem(status int) problem {
	return problem{Title: http.StatusText(status), Status: status}
}

func badRequest(format string, args ...any) problem {
	answer := newProblem(http.StatusBadRequest)
	answer.Detail = fmt.Sprintf(format, args...)
	return answer
}

func (p problem) Error() string {
	return p.Title
}

type handler func(w http.ResponseWriter, r *http.Request) error

func handle(logger *slog.Logger, next handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		err := catchPanic(next, w, r.WithContext(ctx))
		if err == nil {
			return
		}

		// Errors are wrapped with %w so this can find our own problem inside them.
		// With %v only the text survives, and a 400 would turn into a 500.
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

func catchPanic(next handler, w http.ResponseWriter, r *http.Request) (err error) {
	defer func() {
		if caught := recover(); caught != nil {
			err = fmt.Errorf("panic: %v\n%s", caught, debug.Stack())
		}
	}()
	return next(w, r)
}
