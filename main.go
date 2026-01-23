package main

import (
	"fmt"
	"net/http"
	"encoding/json"
	"strings"
	"database/sql"
	"log"
	"os"
	"time"
	"errors"
	"chirpy/internal/auth"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/joho/godotenv"
	"chirpy/internal/database"
)

type User struct {
	ID    uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email string `json:"email"`
	Token string `json:"token"`
}

type apiConfig struct {
	platform	   string
	db            *database.Queries
	JWTSecret	   string
}



func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, r *http.Request) {
		htmlTemplate := `<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited times!</p>
  </body>
</html>`
		
		body := htmlTemplate

		w.Header().Set("Content-Type", "text/html")

		w.Write([]byte(body))
	}




func readinessHandler(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}

// respondWithJSON sends a JSON response with the given payload and HTTP status code.
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	jsonResponse, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(jsonResponse)
}

// respondWithError sends an error response with the given message and HTTP status code.
func respondWithError(w http.ResponseWriter, code int, msg string) {
	respondWithJSON(w, code, map[string]string{"error": msg})
}



// handlerCreateUser handles the creation of a new user.
func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type CreateUserRequest struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	user, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:          req.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	userResponse := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}

	respondWithJSON(w, http.StatusCreated, userResponse)
}

// handlerAdminReset handles the admin reset endpoint to delete all users.
func (cfg *apiConfig) handlerAdminReset(w http.ResponseWriter, r *http.Request) {
	fmt.Println("handlerAdminReset called")
	
	if cfg.platform != "dev" {
		respondWithError(w, http.StatusForbidden, "Reset endpoint is only available in dev environment")
		return
	}

	err := cfg.db.DeleteAllUsers(r.Context())
	if err != nil {
		fmt.Println("DeleteAllUsers error:", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to reset database")
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// handlerCreateChirp validates and creates a new chirp.
func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Missing or invalid Authorization header")
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.JWTSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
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


	chirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body: cleanedText,
		UserID: userID,
	})
	if err != nil {
		fmt.Println("Error creating chirp:", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create chirp")
		return
	}

	chirpResponse := ChirpResponse{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}

	respondWithJSON(w, http.StatusCreated, chirpResponse)
}


// handlerGetAllChirps retrieves all chirps from the database.
func (cfg *apiConfig) handlerGetAllChirps(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.db.GetAllChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve chirps")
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

	respondWithJSON(w, http.StatusOK, responses)
}

// handlerGetChirpByID retrieves a chirp by its ID.
func (cfg *apiConfig) handlerGetChirpByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		respondWithError(w, http.StatusBadRequest, "Invalid path")
		return
	}

	idstr := parts[len(parts)-1]
	chirpID, err := uuid.Parse(idstr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chirp UUID")
		return
	}

	chirp, err := cfg.db.GetChirpByID(r.Context(), chirpID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Chirp not found")
			return
		}
		respondWithError(w, http.StatusNotFound, "Chirp not found")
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
	respondWithJSON(w, http.StatusOK, response)
}

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		ExpiresInSeconds int `json:"expires_in_seconds"`
	}

	req := LoginRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}


	user, err := cfg.db.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	expirationTime := time.Hour
	if req.ExpiresInSeconds > 0 && req.ExpiresInSeconds <= 3600 {
		expirationTime = time.Duration(req.ExpiresInSeconds) * time.Second
	}

	token, err := auth.MakeJWT(user.ID, cfg.JWTSecret, expirationTime)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create JWT")
		return
	}

	match, err := auth.CheckPasswordHash(req.Password, user.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to check password")
		return
	}
	if !match {
		respondWithError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	userResponse := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		Token:     token,
	}
	
	respondWithJSON(w, http.StatusOK, userResponse)
}	
	







func main() {
	const filepathRoot = "."
	const port = "8080"

	err := godotenv.Load()
	if err != nil {
	log.Fatal("Error loading .env file:", err)
}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL is not set in the environment")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}


	dbQueries := database.New(db)


	cfg := &apiConfig{
		platform:    os.Getenv("PLATFORM"),
		db:            dbQueries,
		JWTSecret: os.Getenv("SECRET_KEY"),
	}


	mux := http.NewServeMux()

	mux.Handle("/app/", cfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))

	mux.HandleFunc("GET /api/healthz", readinessHandler)
	mux.HandleFunc("POST /api/users", cfg.handlerCreateUser)
	mux.HandleFunc("POST /api/chirps", cfg.handlerCreateChirp)
	mux.HandleFunc("GET /api/chirps", cfg.handlerGetAllChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", cfg.handlerGetChirpByID)
	mux.HandleFunc("POST /api/login", cfg.handlerLogin)

	mux.HandleFunc("POST /admin/reset", cfg.handlerAdminReset)
	mux.HandleFunc("GET /admin/metrics", cfg.handlerMetrics)
	
	
	

	server := http.Server{
		Addr:   ":8080",
		Handler: mux,
	}
	

	server.ListenAndServe()
}


