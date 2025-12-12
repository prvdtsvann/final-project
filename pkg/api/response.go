package api

import (
	"encoding/json"
	"net/http"
)

func writeJson(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)

	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		return
	}
}

func writeError(w http.ResponseWriter, msg string, statusCode int) {
	writeJson(w, statusCode, map[string]string{
		"error": msg,
	})

}
