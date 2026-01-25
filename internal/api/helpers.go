package api

import (
	"encoding/json"
	"net/http"
	"log"
)


// respondWithJSON sends a JSON response with the given payload and HTTP status code.
func respondWithError(w http.ResponseWriter, code int, msg string, err error) {
    if err != nil {
        log.Println(err)
    }
    if code > 499 {
        log.Printf("Responding with 5XX error: %s", msg)
    }
    type errorResponse struct {
        Error string `json:"error"`
    }
    respondWithJSON(w, code, errorResponse{
        Error: msg,
    })
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
    w.Header().Set("Content-Type", "application/json")
    dat, err := json.Marshal(payload)
    if err != nil {
        log.Printf("Error marshalling JSON: %s", err)
        w.WriteHeader(500)
        return
    }
    w.WriteHeader(code)
    w.Write(dat)
}

// RespondWithError is a wrapper for respondWithError that doesn't require an error parameter
func RespondWithError(w http.ResponseWriter, code int, msg string) {
	respondWithError(w, code, msg, nil)
}

// RespondWithJSON is a wrapper for respondWithJSON (capitalized for exported use)
func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	respondWithJSON(w, code, payload)
}
