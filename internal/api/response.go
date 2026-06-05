package api

import (
	"time"

	"github.com/0xgeorgeassaad/Weighn/internal/database"
	"github.com/google/uuid"
)

type UserResponse struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
}

func NewUserResponse(u database.User) UserResponse {
	return UserResponse{
		ID:          u.ID,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
		Email:       u.Email,
		IsChirpyRed: u.IsChirpyRed,
	}
}

type UserLoginResponse struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
	RefreshToken string    `json:"refresh_token"`
}

func NewUserLoginResponse(u database.User, token string, refreshToken string) UserLoginResponse {
	return UserLoginResponse{
		ID:           u.ID,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
		Email:        u.Email,
		Token:        token,
		IsChirpyRed:  u.IsChirpyRed,
		RefreshToken: refreshToken,
	}
}

type WeighnResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func NewWeighnResponse(w database.Weighn) WeighnResponse {
	return WeighnResponse{
		ID:        w.ID,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
		Body:      w.Body,
		UserID:    w.UserID,
	}
}
