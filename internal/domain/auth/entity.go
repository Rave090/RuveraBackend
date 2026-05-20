package auth

import (
	"time"

	"github.com/pravakarpaudel/RuveraAi/internal/domain/user"
)

type RefreshToken struct {
	ID        string
	UserID    string
	Token     string
	ExpiresAt time.Time
	Revoked   bool
	CreatedAt time.Time
}

type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type SignupRequest struct {
	DisplayName string    `json:"displayName" binding:"required,min=2,max=50"`
	Email       string    `json:"email"       binding:"required,email"`
	Password    string    `json:"password"    binding:"required,min=8"`
	Role        user.Role `json:"role"        binding:"required,oneof=user vendor dermatologist"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type TokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type AuthResponse struct {
	AccessToken  string       `json:"accessToken"`
	RefreshToken string       `json:"refreshToken"`
	User         user.Profile `json:"user"`
}
