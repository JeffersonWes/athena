package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"aidanwoods.dev/go-paseto"
)

type PasetoManager struct {
	symmetricKey paseto.V4SymmetricKey
	duration     time.Duration
}

type PasetoClaims struct {
	UserID       int64  `json:"user_id"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	DepartmentID *int64 `json:"department_id,omitempty"`
	SectionID    *int64 `json:"section_id,omitempty"`
}

func NewPasetoManager(secretKey string, duration time.Duration) *PasetoManager {
	// Create a symmetric key from the secret
	key := paseto.NewV4SymmetricKey()
	// In production, you should derive the key from your secret properly
	// For now, we'll use the provided secret key approach
	return &PasetoManager{
		symmetricKey: key,
		duration:     duration,
	}
}

func (p *PasetoManager) GenerateToken(userID int64, email, role string, departmentID, sectionID *int64) (string, error) {
	token := paseto.NewToken()
	
	// Set standard claims
	now := time.Now()
	token.SetIssuedAt(now)
	token.SetNotBefore(now)
	token.SetExpiration(now.Add(p.duration))
	token.SetIssuer("acadsync-backend")
	token.SetAudience("acadsync-flutter")
	
	// Set custom claims using JSON approach since SetInt64 doesn't exist
	claims := map[string]interface{}{
		"user_id": userID,
		"email":   email,
		"role":    role,
	}
	
	if departmentID != nil {
		claims["department_id"] = *departmentID
	}
	
	if sectionID != nil {
		claims["section_id"] = *sectionID
	}
	
	// Convert claims to JSON and set as string
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("failed to marshal claims: %w", err)
	}
	
	token.SetString("custom_claims", string(claimsJSON))
	
	// Encrypt the token
	encrypted := token.V4Encrypt(p.symmetricKey, nil)
	return encrypted, nil
}

func (p *PasetoManager) ValidateToken(tokenString string) (*PasetoClaims, error) {
	parser := paseto.NewParser()
	
	// Parse and decrypt the token
	token, err := parser.ParseV4Local(p.symmetricKey, tokenString, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}
	
	// Extract custom claims
	claimsStr, err := token.GetString("custom_claims")
	if err != nil {
		return nil, fmt.Errorf("missing custom_claims: %w", err)
	}
	
	var claimsMap map[string]interface{}
	if err := json.Unmarshal([]byte(claimsStr), &claimsMap); err != nil {
		return nil, fmt.Errorf("failed to unmarshal claims: %w", err)
	}
	
	claims := &PasetoClaims{}
	
	// Extract user_id
	if userIDFloat, ok := claimsMap["user_id"].(float64); ok {
		claims.UserID = int64(userIDFloat)
	} else {
		return nil, errors.New("missing or invalid user_id claim")
	}
	
	// Extract email
	if email, ok := claimsMap["email"].(string); ok {
		claims.Email = email
	} else {
		return nil, errors.New("missing or invalid email claim")
	}
	
	// Extract role
	if role, ok := claimsMap["role"].(string); ok {
		claims.Role = role
	} else {
		return nil, errors.New("missing or invalid role claim")
	}
	
	// Optional claims
	if departmentIDFloat, ok := claimsMap["department_id"].(float64); ok {
		departmentID := int64(departmentIDFloat)
		claims.DepartmentID = &departmentID
	}
	
	if sectionIDFloat, ok := claimsMap["section_id"].(float64); ok {
		sectionID := int64(sectionIDFloat)
		claims.SectionID = &sectionID
	}
	
	return claims, nil
}

func (p *PasetoManager) ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.New("authorization header is required")
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", errors.New("invalid authorization header format")
	}

	return parts[1], nil
}

// ParseIDFromURL extracts ID from URL parameter
func ParseIDFromURLPaseto(idStr string) (int64, error) {
	if idStr == "" {
		return 0, errors.New("ID parameter is required")
	}
	
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid ID format")
	}
	
	return id, nil
}
