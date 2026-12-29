package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var errSend = errors.New("send answer")

func writeJSON(w http.ResponseWriter, contentType string, status int, body any) error {
	encoded, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode answer: %w", err)
	}

	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	if _, err := w.Write(encoded); err != nil {
		return fmt.Errorf("%w: %w", errSend, err)
	}
	return nil
}
