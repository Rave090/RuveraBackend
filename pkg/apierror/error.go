package apierror

import "net/http"

type Code string

const (
	CodeInvalidCredentials  Code = "INVALID_CREDENTIALS"
	CodeValidationError     Code = "VALIDATION_ERROR"
	CodeRateLimited         Code = "RATE_LIMITED"
	CodeServerError         Code = "SERVER_ERROR"
	CodeEmailTaken          Code = "EMAIL_TAKEN"
	CodeInvalidRefreshToken Code = "INVALID_REFRESH_TOKEN"
	CodeRefreshTokenExpired Code = "REFRESH_TOKEN_EXPIRED"
	CodeUnauthorized        Code = "UNAUTHORIZED"
)

type AppError struct {
	Code       Code              `json:"code"`
	Message    string            `json:"message"`
	StatusCode int               `json:"statusCode"`
	Details    map[string]string `json:"details,omitempty"`
}

func (e *AppError) Error() string { return e.Message }

func New(code Code, message string, status int) *AppError {
	return &AppError{Code: code, Message: message, StatusCode: status}
}

func InvalidCredentials() *AppError {
	return New(CodeInvalidCredentials, "Invalid email or password", http.StatusUnauthorized)
}

func ValidationError(details map[string]string) *AppError {
	e := New(CodeValidationError, "Validation failed", http.StatusUnprocessableEntity)
	e.Details = details
	return e
}

func RateLimited() *AppError {
	return New(CodeRateLimited, "Too many requests", http.StatusTooManyRequests)
}

func ServerError() *AppError {
	return New(CodeServerError, "Internal server error", http.StatusInternalServerError)
}

func EmailTaken() *AppError {
	return New(CodeEmailTaken, "An account with this email already exists", http.StatusConflict)
}

func InvalidRefreshToken() *AppError {
	return New(CodeInvalidRefreshToken, "Refresh token is invalid", http.StatusUnauthorized)
}

func RefreshTokenExpired() *AppError {
	return New(CodeRefreshTokenExpired, "Refresh token has expired", http.StatusUnauthorized)
}

func Unauthorized() *AppError {
	return New(CodeUnauthorized, "Unauthorized", http.StatusUnauthorized)
}

func NotFound(resource string) *AppError {
	return New("NOT_FOUND", resource+" not found", http.StatusNotFound)
}
