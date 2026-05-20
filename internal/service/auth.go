package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"
	"unicode"

	authdomain "github.com/pravakarpaudel/RuveraAi/internal/domain/auth"
	"github.com/pravakarpaudel/RuveraAi/internal/domain/user"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
	"github.com/pravakarpaudel/RuveraAi/pkg/hash"
	jwtpkg "github.com/pravakarpaudel/RuveraAi/pkg/jwt"
	"github.com/pravakarpaudel/RuveraAi/pkg/uid"
)

type AuthService struct {
	users         user.Repository
	refreshTokens authdomain.RefreshTokenRepository
	jwt           *jwtpkg.Service
	refreshTTL    time.Duration
}

func NewAuthService(
	users user.Repository,
	refreshTokens authdomain.RefreshTokenRepository,
	jwtSvc *jwtpkg.Service,
	refreshTTL time.Duration,
) *AuthService {
	return &AuthService{users: users, refreshTokens: refreshTokens, jwt: jwtSvc, refreshTTL: refreshTTL}
}

func (s *AuthService) Login(ctx context.Context, req authdomain.LoginRequest) (*authdomain.AuthResponse, error) {
	u, err := s.users.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, apierror.ServerError()
	}
	if u == nil || !hash.Compare(u.PasswordHash, req.Password) {
		return nil, apierror.InvalidCredentials()
	}
	return s.buildAuthResponse(ctx, u)
}

func (s *AuthService) Signup(ctx context.Context, req authdomain.SignupRequest) (*authdomain.AuthResponse, error) {
	if err := validatePasswordStrength(req.Password); err != nil {
		return nil, err
	}
	existing, err := s.users.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, apierror.ServerError()
	}
	if existing != nil {
		return nil, apierror.EmailTaken()
	}
	passwordHash, err := hash.Password(req.Password)
	if err != nil {
		return nil, apierror.ServerError()
	}
	now := time.Now()
	u := &user.User{
		ID:           uid.New("usr"),
		Email:        req.Email,
		DisplayName:  req.DisplayName,
		Role:         req.Role,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, apierror.ServerError()
	}
	return s.buildAuthResponse(ctx, u)
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*authdomain.TokenPair, error) {
	stored, err := s.refreshTokens.FindByToken(ctx, refreshToken)
	if err != nil {
		return nil, apierror.ServerError()
	}
	if stored == nil || stored.Revoked {
		return nil, apierror.InvalidRefreshToken()
	}
	if time.Now().After(stored.ExpiresAt) {
		return nil, apierror.RefreshTokenExpired()
	}
	if err := s.refreshTokens.Revoke(ctx, refreshToken); err != nil {
		return nil, apierror.ServerError()
	}
	u, err := s.users.FindByID(ctx, stored.UserID)
	if err != nil || u == nil {
		return nil, apierror.ServerError()
	}
	accessToken, err := s.jwt.Sign(u.ID, u.Email, string(u.Role))
	if err != nil {
		return nil, apierror.ServerError()
	}
	newRefresh, err := s.storeRefreshToken(ctx, u.ID)
	if err != nil {
		return nil, apierror.ServerError()
	}
	return &authdomain.TokenPair{AccessToken: accessToken, RefreshToken: newRefresh}, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	if err := s.refreshTokens.Revoke(ctx, refreshToken); err != nil {
		return apierror.ServerError()
	}
	return nil
}

func (s *AuthService) buildAuthResponse(ctx context.Context, u *user.User) (*authdomain.AuthResponse, error) {
	accessToken, err := s.jwt.Sign(u.ID, u.Email, string(u.Role))
	if err != nil {
		return nil, apierror.ServerError()
	}
	refreshToken, err := s.storeRefreshToken(ctx, u.ID)
	if err != nil {
		return nil, apierror.ServerError()
	}
	return &authdomain.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         u.ToProfile(),
	}, nil
}

func (s *AuthService) storeRefreshToken(ctx context.Context, userID string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	rt := &authdomain.RefreshToken{
		ID:        uid.New("rt"),
		UserID:    userID,
		Token:     token,
		ExpiresAt: time.Now().Add(s.refreshTTL),
		CreatedAt: time.Now(),
	}
	return token, s.refreshTokens.Create(ctx, rt)
}

func validatePasswordStrength(password string) *apierror.AppError {
	var hasUpper, hasDigit bool
	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsDigit(c):
			hasDigit = true
		}
	}
	if !hasUpper || !hasDigit {
		return apierror.ValidationError(map[string]string{
			"password": "must contain at least 1 uppercase letter and 1 digit",
		})
	}
	return nil
}
