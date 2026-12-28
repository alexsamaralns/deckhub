package server

import (
	"encoding/json"
	"log"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	data, err := json.Marshal(payload)

	if err != nil {
		log.Printf("Failed to encode HTTP response: %v", err)

		status = http.StatusInternalServerError
		data = []byte(`{"error":{"code":"INTERNAL_SERVER_ERROR"}}`)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if _, err := w.Write(data); err != nil {
		log.Printf("Failed to write HTTP response: %v", err)
	}
}
