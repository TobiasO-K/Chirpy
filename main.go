package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"encoding/json"
	"strings"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) getFileserverHits() int32 {
	return cfg.fileserverHits.Load()
}

func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, r *http.Request) {
		hits := cfg.getFileserverHits()
		htmlTemplate := `<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`
		
		body := fmt.Sprintf(htmlTemplate, hits)

		w.Header().Set("Content-Type", "text/html")

		w.Write([]byte(body))
	}

func (cfg *apiConfig) handlerResetMetrics(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Store(0)
		fmt.Fprint(w, "OK")
	}



func readinessHandler(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}


func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	jsonResponse, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(jsonResponse)
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	respondWithJSON(w, code, map[string]string{"error": msg})
}

// handlerValidateChirp validates the chirp content sent in the request body.
func (cfg *apiConfig) handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	type ChirpRequest struct {
		Body string `json:"body"`
	}

	type ChirpResponse struct {
		CleanedBody string `json:"cleaned_body"`
	}

	var chirpRequest ChirpRequest
	if err := json.NewDecoder(r.Body).Decode(&chirpRequest); err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong")
		return
	}

	if len(chirpRequest.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}
	
	if len(chirpRequest.Body) == 0 {
		respondWithError(w, http.StatusBadRequest, "Chirp cannot be empty")
		return
	}

	var cleanedText string

	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":   {},
		"fornax":  {},
	}

	words := strings.Split(chirpRequest.Body, " ")
	for i, word := range words {
		lower := strings.ToLower(word)
		if _, exists := badWords[lower]; exists {
			words[i] = "****"
		}
	}

	cleanedText = strings.Join(words, " ")


	respondWithJSON(w, http.StatusOK, ChirpResponse{
		CleanedBody: cleanedText,
	})
}




	
func main() {
	mux := http.NewServeMux()

	cfg := &apiConfig{}

	mux.Handle("/app/", cfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))

	mux.HandleFunc("GET /api/healthz", readinessHandler)
	mux.HandleFunc("POST /api/validate_chirp", cfg.handlerValidateChirp)
	
	mux.HandleFunc("POST /admin/reset", cfg.handlerResetMetrics)
	mux.HandleFunc("GET /admin/metrics", cfg.handlerMetrics)
	
	
	

	server := http.Server{
		Addr:   ":8080",
		Handler: mux,
	}

	server.ListenAndServe()
}


