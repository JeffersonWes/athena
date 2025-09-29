package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/repository"
)

type UserHandler struct {
	repo *repository.Repository
}

func NewUserHandler(repo *repository.Repository) *UserHandler {
	return &UserHandler{repo: repo}
}

type CreateUserRequest struct {
	Email        string  `json:"email"`
	Password     string  `json:"password"`
	FullName     string  `json:"full_name"`
	Role         string  `json:"role"`
	DepartmentID *string `json:"department_id"`
	SectionID    *string `json:"section_id"`
	Year         *int32  `json:"year"`
}

type UpdateUserRequest struct {
	Email        string  `json:"email"`
	FullName     string  `json:"full_name"`
	Role         string  `json:"role"`
	DepartmentID *string `json:"department_id"`
	SectionID    *string `json:"section_id"`
	Year         *int32  `json:"year"`
}

func getUUIDValue(val *string) (uuid.UUID, bool) {
	if val != nil && *val != "" {
		if parsed, err := uuid.Parse(*val); err == nil {
			return parsed, true
		}
	}
	return uuid.Nil, false
}

func getInt32Value(val *int32) int32 {
	if val != nil {
		return *val
	}
	return 0
}

// CreateUser creates a new user
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := auth.ValidatePasswordStrength(req.Password); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Password does not meet strength requirements: "+err.Error())
		return
	}

	// Hash password
	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	deptUUID, deptValid := getUUIDValue(req.DepartmentID)
	sectUUID, sectValid := getUUIDValue(req.SectionID)

	params := db.CreateUserParams{
		Email:        req.Email,
		PasswordHash: passwordHash,
		FullName:     req.FullName,
		Role:         req.Role,
		DepartmentID: pgtype.UUID{Bytes: deptUUID, Valid: deptValid},
		SectionID:    pgtype.UUID{Bytes: sectUUID, Valid: sectValid},
		Year:         pgtype.Int4{Int32: getInt32Value(req.Year), Valid: req.Year != nil},
	}

	user, err := h.repo.GetQueries().CreateUser(r.Context(), params)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	// Remove password hash from response
	user.PasswordHash = ""
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

// GetUser retrieves a user by ID
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid user ID: must be a valid UUID")
		return
	}

	user, err := h.repo.GetQueries().GetUser(r.Context(), id)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "User not found")
		return
	}

	// Remove password hash from response
	user.PasswordHash = ""
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}

// ListUsers retrieves users with pagination
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limitStr = "10"
	}
	offsetStr := r.URL.Query().Get("offset")
	if offsetStr == "" {
		offsetStr = "0"
	}

	limit, err := strconv.ParseInt(limitStr, 10, 32)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid limit")
		return
	}

	offset, err := strconv.ParseInt(offsetStr, 10, 32)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid offset")
		return
	}

	params := db.ListUsersParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	}

	users, err := h.repo.GetQueries().ListUsers(r.Context(), params)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve users")
		return
	}

	// Remove password hashes from response
	for i := range users {
		users[i].PasswordHash = ""
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(users)
}

// UpdateUser updates an existing user
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid user ID: must be a valid UUID")
		return
	}

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	deptUUID, deptValid := getUUIDValue(req.DepartmentID)
	sectUUID, sectValid := getUUIDValue(req.SectionID)

	params := db.UpdateUserParams{
		ID:           id,
		Email:        req.Email,
		FullName:     req.FullName,
		Role:         req.Role,
		DepartmentID: pgtype.UUID{Bytes: deptUUID, Valid: deptValid},
		SectionID:    pgtype.UUID{Bytes: sectUUID, Valid: sectValid},
		Year:         pgtype.Int4{Int32: getInt32Value(req.Year), Valid: req.Year != nil},
	}

	user, err := h.repo.GetQueries().UpdateUser(r.Context(), params)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to update user")
		return
	}

	// Remove password hash from response
	user.PasswordHash = ""
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}

// DeleteUser deletes a user (admin only)
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid user ID: must be a valid UUID")
		return
	}

	// Get current user role from context
	userRole, err := auth.GetUserRoleFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User role not found")
		return
	}

	// Only admins can delete other users
	if userRole != "admin" {
		auth.WriteErrorResponse(w, http.StatusForbidden, "Only admins can delete users")
		return
	}

	user, err := h.repo.GetQueries().GetUser(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			auth.WriteErrorResponse(w, http.StatusNotFound, "User not found")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve user")
		}
		return
	}

	if user.IsDeleted {
		auth.WriteErrorResponse(w, http.StatusGone, "User has already been deleted")
		return
	}

	if err := h.repo.GetQueries().DeleteUser(r.Context(), id); err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to delete user")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "User deleted successfully"})
}

// DeleteMyAccount allows a logged-in user to delete their own account
func (h *UserHandler) DeleteMyAccount(w http.ResponseWriter, r *http.Request) {
	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == uuid.Nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Optional: Require password confirmation for security
	var req struct {
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Password == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Password confirmation required")
		return
	}

	// Get user to verify password
	user, err := h.repo.GetQueries().GetUser(r.Context(), userID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "User not found")
		return
	}

	// Verify password
	if err := auth.CheckPassword(user.PasswordHash, req.Password); err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "Invalid password")
		return
	}

	// Delete the user's own account
	err = h.repo.GetQueries().DeleteUser(r.Context(), userID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to delete account")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Account deleted successfully"})
}
