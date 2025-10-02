package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/models"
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

// BulkCreateUsers creates multiple users at once
func (h *UserHandler) BulkCreateUsers(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Users []CreateUserRequest `json:"users"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if len(req.Users) == 0 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "No users provided")
		return
	}

	if len(req.Users) > 100 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Maximum 100 users per bulk operation")
		return
	}

	var createdUsers []db.User
	var errors []string

	for i, userReq := range req.Users {
		// Validate password strength
		if err := auth.ValidatePasswordStrength(userReq.Password); err != nil {
			errors = append(errors, fmt.Sprintf("User %d: %s", i+1, err.Error()))
			continue
		}

		// Hash password
		passwordHash, err := auth.HashPassword(userReq.Password)
		if err != nil {
			errors = append(errors, fmt.Sprintf("User %d: Failed to hash password", i+1))
			continue
		}

		deptUUID, deptValid := getUUIDValue(userReq.DepartmentID)
		sectUUID, sectValid := getUUIDValue(userReq.SectionID)

		params := db.CreateUserParams{
			Email:        userReq.Email,
			PasswordHash: passwordHash,
			FullName:     userReq.FullName,
			Role:         userReq.Role,
			DepartmentID: pgtype.UUID{Bytes: deptUUID, Valid: deptValid},
			SectionID:    pgtype.UUID{Bytes: sectUUID, Valid: sectValid},
			Year:         pgtype.Int4{Int32: getInt32Value(userReq.Year), Valid: userReq.Year != nil},
		}

		user, err := h.repo.GetQueries().CreateUser(r.Context(), params)
		if err != nil {
			errors = append(errors, fmt.Sprintf("User %d (%s): %s", i+1, userReq.Email, err.Error()))
			continue
		}

		user.PasswordHash = ""
		createdUsers = append(createdUsers, user)
	}

	response := map[string]interface{}{
		"created": len(createdUsers),
		"failed":  len(errors),
		"users":   createdUsers,
	}

	if len(errors) > 0 {
		response["errors"] = errors
	}

	w.Header().Set("Content-Type", "application/json")
	if len(createdUsers) > 0 {
		w.WriteHeader(http.StatusCreated)
	} else {
		w.WriteHeader(http.StatusBadRequest)
	}
	json.NewEncoder(w).Encode(response)
}

// GetUserStats returns user statistics
func (h *UserHandler) GetUserStats(w http.ResponseWriter, r *http.Request) {
	totalUsers, err := h.repo.GetQueries().CountUsers(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to count users")
		return
	}

	studentCount, err := h.repo.GetQueries().CountUsersByRole(r.Context(), "student")
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to count students")
		return
	}

	teacherCount, err := h.repo.GetQueries().CountUsersByRole(r.Context(), "teacher")
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to count teachers")
		return
	}

	adminCount, err := h.repo.GetQueries().CountUsersByRole(r.Context(), "admin")
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to count admins")
		return
	}

	departmentCount, err := h.repo.GetQueries().CountDepartments(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to count departments")
		return
	}

	stats := map[string]interface{}{
		"total_users": totalUsers,
		"students":    studentCount,
		"teachers":    teacherCount,
		"admins":      adminCount,
		"departments": departmentCount,
		"by_role": map[string]int64{
			"student": studentCount,
			"teacher": teacherCount,
			"admin":   adminCount,
		},
	}

	response := models.NewStatsResponse(stats)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// SearchUsers searches users by email or name
func (h *UserHandler) SearchUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Search query 'q' is required")
		return
	}

	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limitStr = "10"
	}

	limit, err := strconv.ParseInt(limitStr, 10, 32)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid limit")
		return
	}

	// Search by email or name (using LIKE query)
	params := db.ListUsersParams{
		Limit:  int32(limit),
		Offset: 0,
	}

	allUsers, err := h.repo.GetQueries().ListUsers(r.Context(), params)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to search users")
		return
	}

	// Filter results (simple in-memory search)
	var matchedUsers []db.User
	queryLower := strings.ToLower(query)
	for _, user := range allUsers {
		if strings.Contains(strings.ToLower(user.Email), queryLower) ||
			strings.Contains(strings.ToLower(user.FullName), queryLower) {
			user.PasswordHash = ""
			matchedUsers = append(matchedUsers, user)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(matchedUsers)
}

// AdminResetPassword allows admin to reset user password
func (h *UserHandler) AdminResetPassword(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid user ID: must be a valid UUID")
		return
	}

	var req struct {
		NewPassword string `json:"new_password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := auth.ValidatePasswordStrength(req.NewPassword); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Password does not meet strength requirements: "+err.Error())
		return
	}

	// Check if user exists
	user, err := h.repo.GetQueries().GetUser(r.Context(), id)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "User not found")
		return
	}

	// Hash new password
	hashedPassword, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// Update password
	err = h.repo.GetQueries().UpdateUserPassword(r.Context(), db.UpdateUserPasswordParams{
		ID:           id,
		PasswordHash: hashedPassword,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to update password")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": fmt.Sprintf("Password reset successfully for user: %s", user.Email),
	})
}

// UpdateUserStatus updates user active/inactive status
func (h *UserHandler) UpdateUserStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid user ID: must be a valid UUID")
		return
	}

	var req struct {
		IsActive bool `json:"is_active"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Check if user exists
	user, err := h.repo.GetQueries().GetUser(r.Context(), id)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "User not found")
		return
	}

	// For now, we'll use soft delete as status toggle
	// If is_active = false, soft delete; if true, we'd need an "undelete" function
	if !req.IsActive {
		err = h.repo.GetQueries().DeleteUser(r.Context(), id)
		if err != nil {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to deactivate user")
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":   fmt.Sprintf("User status updated: %s", user.Email),
		"is_active": req.IsActive,
	})
}

// GetUsersByRole retrieves users by their role
func (h *UserHandler) GetUsersByRole(w http.ResponseWriter, r *http.Request) {
	role := chi.URLParam(r, "role")
	if role == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Role parameter is required")
		return
	}

	// Validate role
	validRoles := []string{"student", "teacher", "admin"}
	isValidRole := false
	for _, validRole := range validRoles {
		if role == validRole {
			isValidRole = true
			break
		}
	}
	if !isValidRole {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid role. Must be one of: student, teacher, admin")
		return
	}

	// Parse pagination parameters
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	
	limit := int32(20) // default limit
	if limitStr != "" {
		if l, err := strconv.ParseInt(limitStr, 10, 32); err == nil && l > 0 {
			limit = int32(l)
		}
	}

	offset := int32(0)
	if offsetStr != "" {
		if o, err := strconv.ParseInt(offsetStr, 10, 32); err == nil && o >= 0 {
			offset = int32(o)
		}
	}

	// Get users by role using a custom query
	users, err := h.repo.GetQueries().ListUsersByRole(r.Context(), db.ListUsersByRoleParams{
		Role:   role,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve users by role")
		return
	}

	// Remove password hashes from response
	for i := range users {
		users[i].PasswordHash = ""
	}

	// Create response in the expected format
	meta := &models.ListMeta{
		Total:  int64(len(users)),
		Limit:  limit,
		Offset: offset,
	}

	response := models.NewListResponse(users, meta)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// AssignRole assigns a role to a user
func (h *UserHandler) AssignRole(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid user ID: must be a valid UUID")
		return
	}

	var req struct {
		Role string `json:"role" validate:"required"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate role
	validRoles := []string{"student", "teacher", "admin"}
	isValidRole := false
	for _, validRole := range validRoles {
		if req.Role == validRole {
			isValidRole = true
			break
		}
	}
	if !isValidRole {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid role. Must be one of: student, teacher, admin")
		return
	}

	// Check if user exists
	user, err := h.repo.GetQueries().GetUser(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			auth.WriteErrorResponse(w, http.StatusNotFound, "User not found")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve user")
		}
		return
	}

	// Update user role
	updatedUser, err := h.repo.GetQueries().UpdateUserRole(r.Context(), db.UpdateUserRoleParams{
		ID:   id,
		Role: req.Role,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to update user role")
		return
	}

	// Remove password hash from response
	updatedUser.PasswordHash = ""

	// Create response in the expected format
	message := fmt.Sprintf("Role updated successfully for user: %s", user.Email)
	response := models.NewMapResponseWithMessage(updatedUser, message)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
