package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode"

	"github.com/google/uuid"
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
func GetUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	// Get from Paseto claims stored in context under "user" key
	if claims, ok := ctx.Value("user").(*PasetoClaims); ok {
		return claims.UserID, nil
	}
	return uuid.Nil, errors.New("user ID not found in context")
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

// GetUserDepartmentIDFromContext extracts user department ID from context (Paseto claims)
func GetUserDepartmentIDFromContext(ctx context.Context) (*uuid.UUID, error) {
	// Get from Paseto claims stored in context under "user" key
	if claims, ok := ctx.Value("user").(*PasetoClaims); ok {
		return claims.DepartmentID, nil
	}
	return nil, errors.New("user department ID not found in context")
}

// GetUserSectionIDFromContext extracts user section ID from context (Paseto claims)
func GetUserSectionIDFromContext(ctx context.Context) (*uuid.UUID, error) {
	// Get from Paseto claims stored in context under "user" key
	if claims, ok := ctx.Value("user").(*PasetoClaims); ok {
		return claims.SectionID, nil
	}
	return nil, errors.New("user section ID not found in context")
}

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}

// WriteErrorResponse writes an error response to the HTTP response writer
func WriteErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Success: false, Error: message})
}

// WriteJSONResponse writes a JSON response to the HTTP response writer
func WriteJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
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

const passwordMinLength = 12

// ValidatePasswordStrength ensures the provided password satisfies complexity policies.
func ValidatePasswordStrength(password string) error {
	var hasUpper, hasLower, hasDigit, hasSymbol bool

	if len(password) < passwordMinLength {
		return errors.New("password must be at least 12 characters long")
	}

	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r), unicode.IsSymbol(r):
			hasSymbol = true
		}
	}

	missing := make([]string, 0, 4)
	if !hasUpper {
		missing = append(missing, "uppercase letter")
	}
	if !hasLower {
		missing = append(missing, "lowercase letter")
	}
	if !hasDigit {
		missing = append(missing, "digit")
	}
	if !hasSymbol {
		missing = append(missing, "special character")
	}

	if len(missing) > 0 {
		return errors.New("password must include " + strings.Join(missing, ", "))
	}

	return nil
}

// ParseIDFromURL parses a UUID from URL parameter
func ParseIDFromURL(idStr string) (uuid.UUID, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, errors.New("invalid UUID format")
	}
	return id, nil
}
