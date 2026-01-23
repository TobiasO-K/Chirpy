package api

import (
	"encoding/json"
	"net/http"
	"chirpy/internal/database"
	"github.com/google/uuid"
	"time"
	"chirpy/internal/auth"
	"strings"
	"errors"
	"fmt"
	"database/sql"
)


// handlerCreateChirp validates and creates a new chirp.
func (cfg *ApiConfig) HandlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		RespondWithError(w, http.StatusUnauthorized, "Missing or invalid Authorization header")
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.JWTSecret)
	if err != nil {
		RespondWithError(w, http.StatusUnauthorized, "Invalid token")
		return
	}

	type ChirpRequest struct {
		Body string `json:"body"`
	}

	type ChirpResponse struct {
		ID uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body string `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}

	var chirpRequest ChirpRequest
	if err := json.NewDecoder(r.Body).Decode(&chirpRequest); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Something went wrong")
		return
	}

	if len(chirpRequest.Body) > 140 {
		RespondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}
	
	if len(chirpRequest.Body) == 0 {
		RespondWithError(w, http.StatusBadRequest, "Chirp cannot be empty")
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


	chirp, err := cfg.DB.CreateChirp(r.Context(), database.CreateChirpParams{
		Body: cleanedText,
		UserID: userID,
	})
	if err != nil {
		fmt.Println("Error creating chirp:", err)
		RespondWithError(w, http.StatusInternalServerError, "Failed to create chirp")
		return
	}

	chirpResponse := ChirpResponse{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}

	RespondWithJSON(w, http.StatusCreated, chirpResponse)
}



// handlerGetAllChirps retrieves all chirps from the database.
func (cfg *ApiConfig) HandlerGetAllChirps(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.DB.GetAllChirps(r.Context())
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve chirps")
		return
	}

	type ChirpResponse struct {
		ID        uuid.UUID `json:"id"`
		Body	  string    `json:"body"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		UserID    uuid.UUID `json:"user_id"`
	}

	responses := make([]ChirpResponse, 0, len(chirps))
	for _, chirp := range chirps {
		trimmed := strings.TrimSpace(chirp.Body)
		if trimmed == "" {
			continue
		}
		
		respChirp := ChirpResponse{
			ID:        chirp.ID,
			Body:      chirp.Body,
			CreatedAt: chirp.CreatedAt,	
			UpdatedAt: chirp.UpdatedAt,
			UserID:    chirp.UserID,
		}
		responses = append(responses, respChirp)		

	}

	RespondWithJSON(w, http.StatusOK, responses)
}




// handlerGetChirpByID retrieves a chirp by its ID.
func (cfg *ApiConfig) HandlerGetChirpByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		RespondWithError(w, http.StatusBadRequest, "Invalid path")
		return
	}

	idstr := parts[len(parts)-1]
	chirpID, err := uuid.Parse(idstr)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid chirp UUID")
		return
	}

	chirp, err := cfg.DB.GetChirpByID(r.Context(), chirpID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			RespondWithError(w, http.StatusNotFound, "Chirp not found")
			return
		}
		RespondWithError(w, http.StatusNotFound, "Chirp not found")
		return
	}

	type ChirpResponse struct {
		ID        uuid.UUID `json:"id"`
		Body      string    `json:"body"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		UserID    uuid.UUID `json:"user_id"`
	}

	response := ChirpResponse{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}
	RespondWithJSON(w, http.StatusOK, response)
}

func (cfg *ApiConfig) HandlerLogin(w http.ResponseWriter, r *http.Request) {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		ExpiresInSeconds int `json:"expires_in_seconds"`
	}

	req := LoginRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}


	user, err := cfg.DB.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		RespondWithError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	expirationTime := time.Hour
	if req.ExpiresInSeconds > 0 && req.ExpiresInSeconds <= 3600 {
		expirationTime = time.Duration(req.ExpiresInSeconds) * time.Second
	}

	token, err := auth.MakeJWT(user.ID, cfg.JWTSecret, expirationTime)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create JWT")
		return
	}

	match, err := auth.CheckPasswordHash(req.Password, user.HashedPassword)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to check password")
		return
	}
	if !match {
		RespondWithError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	userResponse := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		Token:     token,
	}

	RespondWithJSON(w, http.StatusOK, userResponse)
}