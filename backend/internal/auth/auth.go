package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"golang.org/x/crypto/bcrypt"
)

// Context keys for user information
type contextKey string

const (
	UserIDKey         contextKey = "user_id"
	UserEmailKey      contextKey = "user_email"
	UserRoleKey       contextKey = "user_role"
	UserDepartmentKey contextKey = "user_department"
	UserSectionKey    contextKey = "user_section"
)

// GetUserIDFromContext extracts user ID from context (Paseto claims)
func GetUserIDFromContext(ctx context.Context) (int64, error) {
	// Get from Paseto claims stored in context under "user" key
	if claims, ok := ctx.Value("user").(*PasetoClaims); ok {
		return claims.UserID, nil
	}
	return 0, errors.New("user ID not found in context")
}

// GetUserEmailFromContext extracts user email from context (Paseto claims)
func GetUserEmailFromContext(ctx context.Context) (string, error) {
	// Get from Paseto claims stored in context under "user" key
	if claims, ok := ctx.Value("user").(*PasetoClaims); ok {
		return claims.Email, nil
	}
	return "", errors.New("user email not found in context")
}

// GetUserRoleFromContext extracts user role from context (Paseto claims)
func GetUserRoleFromContext(ctx context.Context) (string, error) {
	// Get from Paseto claims stored in context under "user" key
	if claims, ok := ctx.Value("user").(*PasetoClaims); ok {
		return claims.Role, nil
	}
	return "", errors.New("user role not found in context")
}

// GetUserDepartmentFromContext extracts user department from context (Paseto claims)
func GetUserDepartmentFromContext(ctx context.Context) (*int64, error) {
	// Get from Paseto claims stored in context under "user" key
	if claims, ok := ctx.Value("user").(*PasetoClaims); ok {
		return claims.DepartmentID, nil
	}
	return nil, errors.New("user department not found in context")
}

// GetUserSectionFromContext extracts user section from context (Paseto claims)
func GetUserSectionFromContext(ctx context.Context) (*int64, error) {
	// Get from Paseto claims stored in context under "user" key
	if claims, ok := ctx.Value("user").(*PasetoClaims); ok {
		return claims.SectionID, nil
	}
	return nil, errors.New("user section not found in context")
}

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// WriteErrorResponse writes an error response to the HTTP response writer
func WriteErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// CheckPassword compares a hashed password with a plain text password
func CheckPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// ParseIDFromURL extracts an ID from URL path parameter string
func ParseIDFromURL(idStr string) (int64, error) {
	if idStr == "" {
		return 0, errors.New("ID parameter not found")
	}
	
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, errors.New("invalid ID format")
	}
	
	return id, nil
}
