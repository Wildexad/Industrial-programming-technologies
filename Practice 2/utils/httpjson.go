package utils

import (
	"encoding/json"
	"net/http"
)

// JSONError — единый формат ошибки в ответах API (Упр. B).
type JSONError struct {
	Error string `json:"error"`
}

// WriteJSON кодирует v в JSON с указанным статус-кодом.
func WriteJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteErr отвечает JSON-ошибкой единого формата.
func WriteErr(w http.ResponseWriter, code int, msg string) {
	WriteJSON(w, code, JSONError{Error: msg})
}
