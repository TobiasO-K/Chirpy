package api

import (
	"time"
	"github.com/google/uuid"
	"chirpy/internal/database"
)




type User struct {
	ID    uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email string `json:"email"`
	IsChirpyRed bool `json:"is_chirpy_red"`
	Token string `json:"token"`
}

type ApiConfig struct {
	Platform   string
	DB         *database.Queries
	JWTSecret  string
	PolkaKey   string
}