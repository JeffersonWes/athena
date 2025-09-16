package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestPasetoManager_GenerateAndValidateToken(t *testing.T) {
	// Setup
	manager := NewPasetoManager("test-secret-key", time.Hour, 24*time.Hour)
	
	userID := uuid.New()
	email := "test@example.com"
	role := "student"
	departmentID := uuid.New()
	sectionID := uuid.New()

	// Generate token
	token, err := manager.GenerateToken(userID, email, role, &departmentID, &sectionID)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	// Validate token
	claims, err := manager.ValidateToken(token)
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	
	// Verify claims
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, role, claims.Role)
	assert.NotNil(t, claims.DepartmentID)
	assert.Equal(t, departmentID, *claims.DepartmentID)
	assert.NotNil(t, claims.SectionID)
	assert.Equal(t, sectionID, *claims.SectionID)
}

func TestPasetoManager_GenerateTokenWithoutOptionalFields(t *testing.T) {
	// Setup
	manager := NewPasetoManager("test-secret-key", time.Hour, 24*time.Hour)
	
	userID := uuid.New()
	email := "test@example.com"
	role := "admin"

	// Generate token without optional fields
	token, err := manager.GenerateToken(userID, email, role, nil, nil)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	// Validate token
	claims, err := manager.ValidateToken(token)
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	
	// Verify claims
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, role, claims.Role)
	assert.Nil(t, claims.DepartmentID)
	assert.Nil(t, claims.SectionID)
}

func TestPasetoManager_ValidateInvalidToken(t *testing.T) {
	// Setup
	manager := NewPasetoManager("test-secret-key", time.Hour, 24*time.Hour)
	
	// Test with invalid token
	claims, err := manager.ValidateToken("invalid-token")
	assert.Error(t, err)
	assert.Nil(t, claims)
	assert.Contains(t, err.Error(), "failed to parse token")
}

func TestPasetoManager_ValidateTokenWithDifferentKey(t *testing.T) {
	// Setup
	manager1 := NewPasetoManager("secret-key-1", time.Hour, 24*time.Hour)
	manager2 := NewPasetoManager("secret-key-2", time.Hour, 24*time.Hour)
	
	// Generate token with first manager
	testUserID := uuid.New()
	token, err := manager1.GenerateToken(testUserID, "test@example.com", "student", nil, nil)
	assert.NoError(t, err)
	
	// Try to validate with second manager (different key)
	claims, err := manager2.ValidateToken(token)
	assert.Error(t, err)
	assert.Nil(t, claims)
}

func TestPasetoManager_ExtractTokenFromHeader(t *testing.T) {
	manager := NewPasetoManager("test-secret-key", time.Hour, 24*time.Hour)
	
	tests := []struct {
		name        string
		authHeader  string
		expectError bool
		expectedMsg string
	}{
		{
			name:        "valid bearer token",
			authHeader:  "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9",
			expectError: false,
		},
		{
			name:        "empty header",
			authHeader:  "",
			expectError: true,
			expectedMsg: "authorization header is required",
		},
		{
			name:        "invalid format - no bearer",
			authHeader:  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9",
			expectError: true,
			expectedMsg: "invalid authorization header format",
		},
		{
			name:        "invalid format - wrong prefix",
			authHeader:  "Basic eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9",
			expectError: true,
			expectedMsg: "invalid authorization header format",
		},
		{
			name:        "invalid format - missing token",
			authHeader:  "Bearer",
			expectError: true,
			expectedMsg: "invalid authorization header format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := manager.ExtractTokenFromHeader(tt.authHeader)
			
			if tt.expectError {
				assert.Error(t, err)
				assert.Empty(t, token)
				assert.Contains(t, err.Error(), tt.expectedMsg)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
				assert.Equal(t, "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9", token)
			}
		})
	}
}

func TestParseIDFromURLPaseto(t *testing.T) {
	validUUID := uuid.New()
	validUUIDStr := validUUID.String()
	
	tests := []struct {
		name        string
		idStr       string
		expected    uuid.UUID
		expectError bool
		expectedMsg string
	}{
		{
			name:        "valid UUID",
			idStr:       validUUIDStr,
			expected:    validUUID,
			expectError: false,
		},
		{
			name:        "empty string",
			idStr:       "",
			expectError: true,
			expectedMsg: "ID parameter is required",
		},
		{
			name:        "invalid format - letters",
			idStr:       "abc",
			expectError: true,
			expectedMsg: "invalid UUID format",
		},
		{
			name:        "invalid format - numbers",
			idStr:       "123",
			expectError: true,
			expectedMsg: "invalid UUID format",
		},
		{
			name:        "invalid format - float",
			idStr:       "123.45",
			expectError: true,
			expectedMsg: "invalid UUID format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseIDFromURLPaseto(tt.idStr)
			
			if tt.expectError {
				assert.Error(t, err)
				assert.Equal(t, uuid.Nil, result)
				assert.Contains(t, err.Error(), tt.expectedMsg)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestPasetoManager_TokenExpiration(t *testing.T) {
	// Setup with very short expiration for testing
	manager := NewPasetoManager("test-secret-key", time.Millisecond*100, time.Hour)
	
	// Generate token
	testUserID := uuid.New()
	token, err := manager.GenerateToken(testUserID, "test@example.com", "student", nil, nil)
	assert.NoError(t, err)
	
	// Wait for token to expire
	time.Sleep(time.Millisecond * 200)
	
	// Try to validate expired token
	claims, err := manager.ValidateToken(token)
	assert.Error(t, err)
	assert.Nil(t, claims)
	assert.Contains(t, err.Error(), "failed to parse token")
}
