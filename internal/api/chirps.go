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
	authorIDStr := r.URL.Query().Get("author_id")

	var chirps []database.Chirp
	var err error

	if authorIDStr != "" {
		authorID, err := uuid.Parse(authorIDStr)
		if err != nil {
			RespondWithError(w, http.StatusBadRequest, "Invalid author_id UUID")
			return
		}
		chirps, err = cfg.DB.GetAuthorsChirps(r.Context(), authorID)
		if err != nil {
			fmt.Println("Error retrieving chirps:", err)
			RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve chirps")
			return
		}
	} else {
		chirps, err = cfg.DB.GetAllChirps(r.Context())
		if err != nil {
			fmt.Println("Error retrieving chirps:", err)
			RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve chirps")
			return
		}
	}

	type ChirpResponse struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}

	var response []ChirpResponse
	for _, chirp := range chirps {
		response = append(response, ChirpResponse{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		})
	}

	RespondWithJSON(w, http.StatusOK, response)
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


// handlerLogin handles user login and JWT generation.
func (cfg *ApiConfig) HandlerLogin(w http.ResponseWriter, r *http.Request) {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type response struct {
		User
		Token string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	

	user, err := cfg.DB.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		RespondWithError(w, http.StatusUnauthorized, "Invalid email or password")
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

	token, err := auth.MakeJWT(user.ID, cfg.JWTSecret, time.Hour)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create JWT")
		return
	}

	refreshToken, err := auth.MakeRefreshToken()
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create refresh token")
		return
	}

	_, err = cfg.DB.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		fmt.Println("Error storing refresh token:", err)
		RespondWithError(w, http.StatusInternalServerError, "Failed to store refresh token")
		return
	}

	respondWithJSON(w, http.StatusOK, response{
		User: User{
			ID:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
			IsChirpyRed: user.IsChirpyRed,
		},
		Token: token,
		RefreshToken: refreshToken,
	})
}


// handlerRefreshToken handles the generation of a new JWT using a refresh token.
func (cfg *ApiConfig) HandlerRefreshToken(w http.ResponseWriter, r *http.Request) {

	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		RespondWithError(w, http.StatusUnauthorized, "Missing or invalid Authorization header")
		return
	}

	refreshToken := strings.TrimPrefix(authHeader, "Bearer ")

	type RefreshResponse struct {
		Token string `json:"token"`
	}

	user, err := cfg.DB.GetUserFromRefreshToken(r.Context(), refreshToken)
	if err != nil {
		RespondWithError(w, http.StatusUnauthorized, "Invalid refresh token")
		return
	}
	
	token, err := auth.MakeJWT(user.ID, cfg.JWTSecret, time.Hour)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to create JWT")
		return
	}


	resp := RefreshResponse{
		Token: token,
	}

	RespondWithJSON(w, http.StatusOK, resp)
}


// HandlerRevokeToken revokes a refresh token.
func (cfg *ApiConfig) HandlerRevokeToken(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		RespondWithError(w, http.StatusUnauthorized, "Missing or invalid Authorization header")
		return
	}

	refreshToken := strings.TrimPrefix(authHeader, "Bearer ")

	err := cfg.DB.RevokeRefreshToken(r.Context(), refreshToken)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to revoke token")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}


// handlerDeleteChirp handles deleting a chirp by its ID.
func (cfg *ApiConfig) HandlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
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
		RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve chirp")
		return
	}

	if chirp.UserID != userID {
		RespondWithError(w, http.StatusForbidden, "You do not have permission to delete this chirp")
		return
	}

	err = cfg.DB.DeleteChirp(r.Context(), chirpID)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Failed to delete chirp")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}