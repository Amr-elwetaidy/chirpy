package types

import (
	"sync/atomic"
	"time"

	"github.com/Amr-elwetaidy/chirpy/internal/database"
	"github.com/google/uuid"
)

type ApiConfig struct {
	Status         string
	FileserverHits atomic.Int32
	Db             *database.Queries
	TokenSecret    string
	PolkaKey       string
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type User struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
	Token        string    `json:"token,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

type TokenResponse struct {
	Token string `json:"token"`
}
