package auth

import (
	"testing"

	"github.com/google/uuid"
)

func TestValidatePasswordStrength(t *testing.T) {
	tests := []struct {
		name      string
		password  string
		wantError bool
	}{
		{"valid password", "Str0ng!Passw0rd", false},
		{"too short", "Ab1!", true},
		{"missing uppercase", "weakpassword1!", true},
		{"missing lowercase", "WEAKPASSWORD1!", true},
		{"missing digit", "WeakPassword!", true},
		{"missing symbol", "WeakPassword1", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePasswordStrength(tt.password)
			if tt.wantError && err == nil {
				t.Fatalf("expected error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Fatalf("did not expect error but got %v", err)
			}
		})
	}
}

func TestHashAndCheckPassword(t *testing.T) {
	password := "Str0ng!Passw0rd"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}

	if err := CheckPassword(hash, password); err != nil {
		t.Fatalf("CheckPassword failed for correct password: %v", err)
	}

	if err := CheckPassword(hash, "WrongPassword1!"); err == nil {
		t.Fatalf("CheckPassword succeeded for incorrect password")
	}
}

func TestParseIDFromURL(t *testing.T) {
	validID := uuid.New().String()
	parsed, err := ParseIDFromURL(validID)
	if err != nil {
		t.Fatalf("expected success parsing valid UUID, got error: %v", err)
	}
	if parsed.String() != validID {
		t.Fatalf("expected parsed UUID to match, got %s", parsed.String())
	}

	if _, err := ParseIDFromURL("not-a-uuid"); err == nil {
		t.Fatalf("expected error for invalid UUID string")
	}
}
