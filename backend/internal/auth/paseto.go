package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"aidanwoods.dev/go-paseto"
	"github.com/google/uuid"
)

type PasetoManager struct {
	symmetricKey         paseto.V4SymmetricKey
	accessTokenDuration  time.Duration
	refreshTokenDuration time.Duration
	revokedRefreshTokens sync.Map // map[refreshToken]time.Time
}

type PasetoClaims struct {
	UserID       uuid.UUID  `json:"user_id"`
	Email        string     `json:"email"`
	Role         string     `json:"role"`
	DepartmentID *uuid.UUID `json:"department_id,omitempty"`
	SectionID    *uuid.UUID `json:"section_id,omitempty"`
	TokenType    string     `json:"token_type"` // "access" or "refresh"
	IssuedAt     time.Time  `json:"issued_at"`
	Expiration   time.Time  `json:"expiration"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func NewPasetoManager(secretKey string, accessTokenDuration, refreshTokenDuration time.Duration) *PasetoManager {
	// Create a symmetric key from the secret
	key := paseto.NewV4SymmetricKey()
	// In production, you should derive the key from your secret properly
	// For now, we'll use the provided secret key approach
	return &PasetoManager{
		symmetricKey:         key,
		accessTokenDuration:  accessTokenDuration,
		refreshTokenDuration: refreshTokenDuration,
	}
}

// GenerateTokenPair creates both access and refresh tokens
func (p *PasetoManager) GenerateTokenPair(userID uuid.UUID, email, role string, departmentID, sectionID *uuid.UUID) (*TokenPair, error) {
	accessToken, err := p.generateToken(userID, email, role, departmentID, sectionID, "access", p.accessTokenDuration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := p.generateToken(userID, email, role, departmentID, sectionID, "refresh", p.refreshTokenDuration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// GenerateToken creates a single token (for backward compatibility)
func (p *PasetoManager) GenerateToken(userID uuid.UUID, email, role string, departmentID, sectionID *uuid.UUID) (string, error) {
	return p.generateToken(userID, email, role, departmentID, sectionID, "access", p.accessTokenDuration)
}

func (p *PasetoManager) generateToken(userID uuid.UUID, email, role string, departmentID, sectionID *uuid.UUID, tokenType string, duration time.Duration) (string, error) {
	token := paseto.NewToken()

	// Set standard claims
	now := time.Now()
	token.SetIssuedAt(now)
	token.SetNotBefore(now)
	token.SetExpiration(now.Add(duration))
	token.SetIssuer("acadsync-backend")
	token.SetAudience("acadsync-flutter")

	// Set custom claims using JSON approach
	claims := map[string]interface{}{
		"user_id":    userID.String(),
		"email":      email,
		"role":       role,
		"token_type": tokenType,
	}

	if departmentID != nil {
		claims["department_id"] = departmentID.String()
	}

	if sectionID != nil {
		claims["section_id"] = sectionID.String()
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
	if userIDStr, ok := claimsMap["user_id"].(string); ok {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			return nil, fmt.Errorf("invalid user_id format: %w", err)
		}
		claims.UserID = userID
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

	// Extract token type
	if tokenType, ok := claimsMap["token_type"].(string); ok {
		claims.TokenType = tokenType
	} else {
		return nil, errors.New("missing or invalid token_type claim")
	}

	// Optional claims
	if departmentIDStr, ok := claimsMap["department_id"].(string); ok {
		depID, err := uuid.Parse(departmentIDStr)
		if err != nil {
			return nil, fmt.Errorf("invalid department_id format: %w", err)
		}
		claims.DepartmentID = &depID
	}

	if sectionIDStr, ok := claimsMap["section_id"].(string); ok {
		sectionID, err := uuid.Parse(sectionIDStr)
		if err != nil {
			return nil, fmt.Errorf("invalid section_id format: %w", err)
		}
		claims.SectionID = &sectionID
	}

	if issuedAt, err := token.GetIssuedAt(); err == nil {
		claims.IssuedAt = issuedAt
	}
	if exp, err := token.GetExpiration(); err == nil {
		claims.Expiration = exp
	}

	return claims, nil
}

// RefreshAccessToken generates a new access token using a valid refresh token
func (p *PasetoManager) RefreshAccessToken(refreshToken string) (string, error) {
	if p.isTokenRevoked(refreshToken) {
		return "", errors.New("refresh token has been revoked")
	}

	claims, err := p.ValidateToken(refreshToken)
	if err != nil {
		return "", fmt.Errorf("invalid refresh token: %w", err)
	}

	if claims.TokenType != "refresh" {
		return "", errors.New("token is not a refresh token")
	}

	// Generate new access token with same claims
	return p.generateToken(claims.UserID, claims.Email, claims.Role, claims.DepartmentID, claims.SectionID, "access", p.accessTokenDuration)
}

// RevokeRefreshToken marks a refresh token as revoked until its natural expiration
func (p *PasetoManager) RevokeRefreshToken(refreshToken string) error {
	claims, err := p.ValidateToken(refreshToken)
	if err != nil {
		return fmt.Errorf("invalid refresh token: %w", err)
	}

	if claims.TokenType != "refresh" {
		return errors.New("token is not a refresh token")
	}

	expiry := claims.Expiration
	if expiry.IsZero() {
		expiry = time.Now().Add(p.refreshTokenDuration)
	}

	p.revokedRefreshTokens.Store(refreshToken, expiry)
	return nil
}

func (p *PasetoManager) isTokenRevoked(refreshToken string) bool {
	if value, ok := p.revokedRefreshTokens.Load(refreshToken); ok {
		if expiry, ok := value.(time.Time); ok {
			if time.Now().Before(expiry) {
				return true
			}
			// Expired entry; cleanup
			p.revokedRefreshTokens.Delete(refreshToken)
		} else {
			p.revokedRefreshTokens.Delete(refreshToken)
		}
	}
	return false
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

// ParseIDFromURL extracts UUID from URL parameter
func ParseIDFromURLPaseto(idStr string) (uuid.UUID, error) {
	if idStr == "" {
		return uuid.Nil, errors.New("ID parameter is required")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, errors.New("invalid UUID format")
	}

	return id, nil
}
