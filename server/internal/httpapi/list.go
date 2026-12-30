package httpapi

import "net/http"

type list[T any] struct {
	Data []T `json:"data"`
}

type convert[Row, T any] func(Row) T

func sendList[Row, T any](w http.ResponseWriter, rows []Row, toAnswer convert[Row, T]) error {
	data := make([]T, 0, len(rows))
	for _, row := range rows {
		data = append(data, toAnswer(row))
	}
	return writeJSON(w, "application/json", http.StatusOK, list[T]{Data: data})
}
