package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/models"
	"github.com/pratikab/athena/backend/internal/repository"
)

type AuthHandler struct {
	repo          *repository.Repository
	pasetoManager *auth.PasetoManager
}

func NewAuthHandler(repo *repository.Repository, pasetoManager *auth.PasetoManager) *AuthHandler {
	return &AuthHandler{
		repo:          repo,
		pasetoManager: pasetoManager,
	}
}

func NewAuthHandlerWithPaseto(repo *repository.Repository, pasetoManager *auth.PasetoManager) *AuthHandler {
	return &AuthHandler{
		repo:          repo,
		pasetoManager: pasetoManager,
	}
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	User         *UserInfo `json:"user"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type RefreshTokenResponse struct {
	AccessToken string `json:"access_token"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type UserInfo struct {
	ID           uuid.UUID  `json:"id"`
	Email        string     `json:"email"`
	FullName     string     `json:"full_name"`
	Role         string     `json:"role"`
	DepartmentID *uuid.UUID `json:"department_id,omitempty"`
	SectionID    *uuid.UUID `json:"section_id,omitempty"`
	Year         *int32     `json:"year,omitempty"`
}

type RegisterRequest struct {
	Email        string  `json:"email" validate:"required,email"`
	Password     string  `json:"password" validate:"required,min=12"`
	FullName     string  `json:"full_name" validate:"required"`
	Role         string  `json:"role" validate:"required,oneof=student teacher admin"`
	DepartmentID *string `json:"department_id,omitempty"`
	SectionID    *string `json:"section_id,omitempty"`
	Year         *int32  `json:"year,omitempty"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Get user by email
	user, err := h.repo.GetQueries().GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Check password
	if err := auth.CheckPassword(user.PasswordHash, req.Password); err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Generate tokens
	var departmentID, sectionID *uuid.UUID
	var year *int32

	if user.DepartmentID.Valid {
		uuid, _ := uuid.FromBytes(user.DepartmentID.Bytes[:])
		departmentID = &uuid
	}
	if user.SectionID.Valid {
		uuid, _ := uuid.FromBytes(user.SectionID.Bytes[:])
		sectionID = &uuid
	}
	if user.Year.Valid {
		year = &user.Year.Int32
	}

	var token string
	var refreshToken string

	// Generate token pair for Paseto
	tokenPair, err := h.pasetoManager.GenerateTokenPair(user.ID, user.Email, user.Role, departmentID, sectionID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to generate tokens")
		return
	}
	token = tokenPair.AccessToken
	refreshToken = tokenPair.RefreshToken

	userInfo := &UserInfo{
		ID:           user.ID,
		Email:        user.Email,
		FullName:     user.FullName,
		Role:         user.Role,
		DepartmentID: departmentID,
		SectionID:    sectionID,
		Year:         year,
	}

	response := models.NewAuthResponse(token, refreshToken, userInfo)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Logout revokes a refresh token to prevent further use
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if h.pasetoManager == nil {
		auth.WriteErrorResponse(w, http.StatusNotImplemented, "Logout not supported for JWT tokens")
		return
	}

	var req LogoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.RefreshToken == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Refresh token is required")
		return
	}

	if err := h.pasetoManager.RevokeRefreshToken(req.RefreshToken); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid refresh token")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Logout successful"})
}

// RefreshToken generates a new access token using a valid refresh token
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if h.pasetoManager == nil {
		auth.WriteErrorResponse(w, http.StatusNotImplemented, "Refresh tokens not supported with JWT")
		return
	}

	// Generate new access token using refresh token
	newAccessToken, err := h.pasetoManager.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	response := models.NewTokenResponse(newAccessToken)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Hash password
	if err := auth.ValidatePasswordStrength(req.Password); err != nil {
		log.Printf("Register failed - Weak password for email %s: %v", req.Email, err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Password does not meet strength requirements: "+err.Error())
		return
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// Create user
	params := db.CreateUserParams{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
		Role:         req.Role,
		DepartmentID: pgtype.UUID{Valid: req.DepartmentID != nil},
		SectionID:    pgtype.UUID{Valid: req.SectionID != nil},
		Year:         pgtype.Int4{Int32: 0, Valid: req.Year != nil},
	}

	// Set actual values if pointers are not nil
	if req.DepartmentID != nil {
		departmentUUID, err := uuid.Parse(*req.DepartmentID)
		if err != nil {
			log.Printf("Register failed - Invalid department ID format: %s", *req.DepartmentID)
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID: must be a valid UUID")
			return
		}
		params.DepartmentID.Bytes = departmentUUID
	}
	if req.SectionID != nil {
		sectionUUID, err := uuid.Parse(*req.SectionID)
		if err != nil {
			log.Printf("Register failed - Invalid section ID format: %s", *req.SectionID)
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section ID: must be a valid UUID")
			return
		}
		params.SectionID.Bytes = sectionUUID
	}
	if req.Year != nil {
		params.Year.Int32 = *req.Year
	}

	user, err := h.repo.GetQueries().CreateUser(r.Context(), params)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusConflict, "User already exists or invalid data")
		return
	}

	// Generate tokens
	var departmentID, sectionID *uuid.UUID
	var year *int32

	if user.DepartmentID.Valid {
		uuid, _ := uuid.FromBytes(user.DepartmentID.Bytes[:])
		departmentID = &uuid
	}
	if user.SectionID.Valid {
		uuid, _ := uuid.FromBytes(user.SectionID.Bytes[:])
		sectionID = &uuid
	}
	if user.Year.Valid {
		year = &user.Year.Int32
	}

	var token string
	var refreshToken string

	// Generate token pair for Paseto
	tokenPair, err := h.pasetoManager.GenerateTokenPair(user.ID, user.Email, user.Role, departmentID, sectionID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to generate tokens")
		return
	}
	token = tokenPair.AccessToken
	refreshToken = tokenPair.RefreshToken

	userInfo := &UserInfo{
		ID:           user.ID,
		Email:        user.Email,
		FullName:     user.FullName,
		Role:         user.Role,
		DepartmentID: departmentID,
		SectionID:    sectionID,
		Year:         year,
	}

	response := models.NewAuthResponse(token, refreshToken, userInfo)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	user, err := h.repo.GetQueries().GetUser(r.Context(), userID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "User not found")
		return
	}

	var departmentID, sectionID *uuid.UUID
	var year *int32

	if user.DepartmentID.Valid {
		uuid, _ := uuid.FromBytes(user.DepartmentID.Bytes[:])
		departmentID = &uuid
	}
	if user.SectionID.Valid {
		uuid, _ := uuid.FromBytes(user.SectionID.Bytes[:])
		sectionID = &uuid
	}
	if user.Year.Valid {
		year = &user.Year.Int32
	}

	userInfo := UserInfo{
		ID:           user.ID,
		Email:        user.Email,
		FullName:     user.FullName,
		Role:         user.Role,
		DepartmentID: departmentID,
		SectionID:    sectionID,
		Year:         year,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(userInfo)
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=12"`
}

// generateResetToken creates a secure random token for password reset
func generateResetToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// ForgotPassword initiates the password reset process
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req ForgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Check if user exists
	user, err := h.repo.GetQueries().GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		// Don't reveal if email exists or not for security
		log.Printf("Forgot password request for non-existent email: %s", req.Email)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "If the email exists, a password reset link has been sent",
		})
		return
	}

	// Generate reset token
	resetToken, err := generateResetToken()
	if err != nil {
		log.Printf("Failed to generate reset token: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to process request")
		return
	}

	// Set token expiration (1 hour from now)
	expiresAt := pgtype.Timestamptz{
		Time:  time.Now().Add(1 * time.Hour),
		Valid: true,
	}

	// Save token to database
	err = h.repo.GetQueries().SetPasswordResetToken(r.Context(), db.SetPasswordResetTokenParams{
		Email:                req.Email,
		ResetToken:           pgtype.Text{String: resetToken, Valid: true},
		ResetTokenExpiresAt:  expiresAt,
	})
	if err != nil {
		log.Printf("Failed to save reset token: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to process request")
		return
	}

	// TODO: Send email with reset link
	// For now, log the token (in production, send via email service)
	log.Printf("Password reset token for %s (user: %s): %s", req.Email, user.FullName, resetToken)
	log.Printf("Reset link: http://localhost:8080/reset-password?token=%s", resetToken)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "If the email exists, a password reset link has been sent",
	})
}

// ResetPassword completes the password reset process
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req ResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate password strength
	if err := auth.ValidatePasswordStrength(req.NewPassword); err != nil {
		log.Printf("Reset password failed - Weak password: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Password does not meet strength requirements: "+err.Error())
		return
	}

	// Get user by reset token
	user, err := h.repo.GetQueries().GetUserByResetToken(r.Context(), pgtype.Text{
		String: req.Token,
		Valid:  true,
	})
	if err != nil {
		log.Printf("Invalid or expired reset token")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid or expired reset token")
		return
	}

	// Hash new password
	hashedPassword, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		log.Printf("Failed to hash password: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to reset password")
		return
	}

	// Update password
	err = h.repo.GetQueries().UpdateUserPassword(r.Context(), db.UpdateUserPasswordParams{
		ID:           user.ID,
		PasswordHash: hashedPassword,
	})
	if err != nil {
		log.Printf("Failed to update password: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to reset password")
		return
	}

	// Clear reset token
	err = h.repo.GetQueries().ClearPasswordResetToken(r.Context(), user.ID)
	if err != nil {
		log.Printf("Failed to clear reset token: %v", err)
		// Don't fail the request, password was already updated
	}

	log.Printf("Password successfully reset for user: %s", user.Email)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Password has been successfully reset",
	})
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=12"`
}

// ChangePassword allows authenticated users to change their password
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get user from database
	user, err := h.repo.GetQueries().GetUser(r.Context(), userID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "User not found")
		return
	}

	// Verify current password
	if err := auth.CheckPassword(user.PasswordHash, req.CurrentPassword); err != nil {
		log.Printf("Change password failed - Invalid current password for user: %s", user.Email)
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "Current password is incorrect")
		return
	}

	// Validate new password strength
	if err := auth.ValidatePasswordStrength(req.NewPassword); err != nil {
		log.Printf("Change password failed - Weak new password for user %s: %v", user.Email, err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "New password does not meet strength requirements: "+err.Error())
		return
	}

	// Check if new password is different from current password
	if err := auth.CheckPassword(user.PasswordHash, req.NewPassword); err == nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "New password must be different from current password")
		return
	}

	// Hash new password
	hashedPassword, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		log.Printf("Failed to hash new password for user %s: %v", user.Email, err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to change password")
		return
	}

	// Update password
	err = h.repo.GetQueries().UpdateUserPassword(r.Context(), db.UpdateUserPasswordParams{
		ID:           userID,
		PasswordHash: hashedPassword,
	})
	if err != nil {
		log.Printf("Failed to update password for user %s: %v", user.Email, err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to change password")
		return
	}

	log.Printf("Password successfully changed for user: %s", user.Email)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Password has been successfully changed",
	})
}
