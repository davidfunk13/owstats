package httpapi

import "net/http"

type health struct {
	Status string `json:"status"`
}

func showHealth(w http.ResponseWriter, _ *http.Request) error {
	return writeJSON(w, "application/json", http.StatusOK, health{Status: "ok"})
}
