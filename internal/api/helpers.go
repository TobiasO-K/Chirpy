package api

import (
	"encoding/json"
	"net/http"
)


// respondWithJSON sends a JSON response with the given payload and HTTP status code.
func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	jsonResponse, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(jsonResponse)
}

// respondWithError sends an error response with the given message and HTTP status code.
func RespondWithError(w http.ResponseWriter, code int, msg string) {
	RespondWithJSON(w, code, map[string]string{"error": msg})
}
