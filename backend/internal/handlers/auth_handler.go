package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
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

	response := LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User: &UserInfo{
			ID:           user.ID,
			Email:        user.Email,
			FullName:     user.FullName,
			Role:         user.Role,
			DepartmentID: departmentID,
			SectionID:    sectionID,
			Year:         year,
		},
	}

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

	response := RefreshTokenResponse{
		AccessToken: newAccessToken,
	}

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

	response := LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User: &UserInfo{
			ID:           user.ID,
			Email:        user.Email,
			FullName:     user.FullName,
			Role:         user.Role,
			DepartmentID: departmentID,
			SectionID:    sectionID,
			Year:         year,
		},
	}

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
