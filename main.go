package main

import (
	"net/http"
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/joho/godotenv"
	"chirpy/internal/database"
	"chirpy/internal/api"
)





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


	cfg := &api.ApiConfig{
		Platform:   os.Getenv("PLATFORM"),
		DB:         dbQueries,
		JWTSecret: os.Getenv("SECRET_KEY"),
		PolkaKey:   os.Getenv("POLKA_KEY"),
	}


	mux := http.NewServeMux()

	mux.Handle("/app/", cfg.MiddlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))

	mux.HandleFunc("GET /api/healthz", api.ReadinessHandler)
	mux.HandleFunc("POST /api/users", cfg.HandlerCreateUser)
	mux.HandleFunc("POST /api/chirps", cfg.HandlerCreateChirp)
	mux.HandleFunc("GET /api/chirps", cfg.HandlerGetAllChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", cfg.HandlerGetChirpByID)
	mux.HandleFunc("POST /api/login", cfg.HandlerLogin)
	mux.HandleFunc("POST /api/refresh", cfg.HandlerRefreshToken)
	mux.HandleFunc("POST /api/revoke", cfg.HandlerRevokeToken)
	mux.HandleFunc("PUT /api/users", cfg.HandlerUpdateUser)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", cfg.HandlerDeleteChirp)
	mux.HandleFunc("POST /api/polka/webhooks", cfg.HandlerUpgradeUserToChirpyRed)

	mux.HandleFunc("POST /admin/reset", cfg.HandlerAdminReset)
	mux.HandleFunc("GET /admin/metrics", cfg.HandlerMetrics)
	
	
	

	server := http.Server{
		Addr:   ":8080",
		Handler: mux,
	}
	

	server.ListenAndServe()
}


