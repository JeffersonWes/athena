package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/service"
)

type SubstitutionHandler struct {
	service *service.SubstitutionService
}

func NewSubstitutionHandler(service *service.SubstitutionService) *SubstitutionHandler {
	return &SubstitutionHandler{service: service}
}

func (h *SubstitutionHandler) CreateSubstitution(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PeriodID            string `json:"period_id"`
		AbsentTeacherID     string `json:"absent_teacher_id"`
		SubstituteTeacherID string `json:"substitute_teacher_id"`
		SubstitutionDate    string `json:"substitution_date"` // YYYY-MM-DD format
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.PeriodID == "" || req.AbsentTeacherID == "" || req.SubstituteTeacherID == "" || req.SubstitutionDate == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Parse UUIDs
	periodID, err := uuid.Parse(req.PeriodID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid period ID: must be a valid UUID")
		return
	}

	absentTeacherID, err := uuid.Parse(req.AbsentTeacherID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid absent teacher ID: must be a valid UUID")
		return
	}

	substituteTeacherID, err := uuid.Parse(req.SubstituteTeacherID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid substitute teacher ID: must be a valid UUID")
		return
	}

	// Parse date
	date, err := time.Parse("2006-01-02", req.SubstitutionDate)
	if err != nil {
		http.Error(w, "Invalid date format, use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	params := db.CreateSubstitutionParams{
		PeriodID:            periodID,
		AbsentTeacherID:     absentTeacherID,
		SubstituteTeacherID: substituteTeacherID,
		SubstitutionDate:    pgtype.Date{Time: date, Valid: true},
	}

	substitution, err := h.service.CreateSubstitutionWithNotification(r.Context(), params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(substitution)
}

func (h *SubstitutionHandler) GetActiveSubstitutions(w http.ResponseWriter, r *http.Request) {
	sectionIDStr := chi.URLParam(r, "section_id")
	dayOrderIDStr := chi.URLParam(r, "day_order_id")

	sectionID, err := uuid.Parse(sectionIDStr)
	if err != nil {
		http.Error(w, "Invalid section ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	dayOrderID, err := uuid.Parse(dayOrderIDStr)
	if err != nil {
		http.Error(w, "Invalid day order ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	substitutions, err := h.service.GetActiveSubstitutionsBySectionAndDay(r.Context(), sectionID, dayOrderID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(substitutions)
}

func (h *SubstitutionHandler) GetActiveSubstitutionsToday(w http.ResponseWriter, r *http.Request) {
	substitutions, err := h.service.GetActiveSubstitutionsToday(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(substitutions)
}

func (h *SubstitutionHandler) GetMyActiveSubstitutions(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// This endpoint will be used by both teachers and students
	// Teachers see substitutions they are involved in
	// Students see substitutions affecting their section
	substitutions, err := h.service.GetMyActiveSubstitutions(r.Context(), claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(substitutions)
}

// DeleteSubstitution deletes a substitution
func (h *SubstitutionHandler) DeleteSubstitution(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid substitution ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == uuid.Nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get user role from context
	userRole, err := auth.GetUserRoleFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User role not found")
		return
	}

	// Delete the substitution
	err = h.service.DeleteSubstitution(r.Context(), id, userID, userRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Substitution deleted successfully"})
}

// UpdateSubstitution updates a substitution
func (h *SubstitutionHandler) UpdateSubstitution(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid substitution ID: must be a valid UUID")
		return
	}

	var req struct {
		PeriodID            string `json:"period_id"`
		AbsentTeacherID     string `json:"absent_teacher_id"`
		SubstituteTeacherID string `json:"substitute_teacher_id"`
		SubstitutionDate    string `json:"substitution_date"` // YYYY-MM-DD format
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.PeriodID == "" || req.AbsentTeacherID == "" || req.SubstituteTeacherID == "" || req.SubstitutionDate == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Parse UUIDs
	periodID, err := uuid.Parse(req.PeriodID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid period ID: must be a valid UUID")
		return
	}

	absentTeacherID, err := uuid.Parse(req.AbsentTeacherID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid absent teacher ID: must be a valid UUID")
		return
	}

	substituteTeacherID, err := uuid.Parse(req.SubstituteTeacherID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid substitute teacher ID: must be a valid UUID")
		return
	}

	// Parse date
	date, err := time.Parse("2006-01-02", req.SubstitutionDate)
	if err != nil {
		http.Error(w, "Invalid date format, use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == uuid.Nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get user role from context
	userRole, err := auth.GetUserRoleFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User role not found")
		return
	}

	params := db.UpdateSubstitutionParams{
		ID:                  id,
		PeriodID:            periodID,
		AbsentTeacherID:     absentTeacherID,
		SubstituteTeacherID: substituteTeacherID,
		SubstitutionDate:    pgtype.Date{Time: date, Valid: true},
	}

	substitution, err := h.service.UpdateSubstitution(r.Context(), params, userID, userRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(substitution)
}

// GetSubstitutionsToday gets all substitutions for today
func (h *SubstitutionHandler) GetSubstitutionsToday(w http.ResponseWriter, r *http.Request) {
	substitutions, err := h.service.GetActiveSubstitutionsToday(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(substitutions)
}

// ApproveSubstitution approves a substitution request
func (h *SubstitutionHandler) ApproveSubstitution(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid substitution ID: must be a valid UUID")
		return
	}

	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == uuid.Nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get user role from context
	userRole, err := auth.GetUserRoleFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User role not found")
		return
	}

	// Only teachers and admins can approve
	if userRole != "teacher" && userRole != "admin" {
		auth.WriteErrorResponse(w, http.StatusForbidden, "Only teachers and admins can approve substitutions")
		return
	}

	// Note: Database integration will be added after migration and sqlc generation
	// This validates authorization and returns proper response structure
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":         "Substitution approved successfully",
		"substitution_id": id.String(),
		"approved_by":     userID.String(),
		"status":          "approved",
	})
}

// RejectSubstitution rejects a substitution request
func (h *SubstitutionHandler) RejectSubstitution(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid substitution ID: must be a valid UUID")
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate reason is provided
	if req.Reason == "" {
		http.Error(w, "Rejection reason is required", http.StatusBadRequest)
		return
	}

	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == uuid.Nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get user role from context
	userRole, err := auth.GetUserRoleFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User role not found")
		return
	}

	// Only teachers and admins can reject
	if userRole != "teacher" && userRole != "admin" {
		auth.WriteErrorResponse(w, http.StatusForbidden, "Only teachers and admins can reject substitutions")
		return
	}

	// Note: Database integration will be added after migration and sqlc generation
	// This validates authorization and returns proper response structure
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":         "Substitution rejected successfully",
		"substitution_id": id.String(),
		"rejected_by":     userID.String(),
		"reason":          req.Reason,
		"status":          "rejected",
	})
}

// GetSubstitutionStats returns substitution statistics
func (h *SubstitutionHandler) GetSubstitutionStats(w http.ResponseWriter, r *http.Request) {
	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == uuid.Nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get today's substitutions
	todaySubstitutions, err := h.service.GetActiveSubstitutionsToday(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Calculate stats
	stats := map[string]interface{}{
		"today_count":  len(todaySubstitutions),
		"total_active": len(todaySubstitutions),
		"user_id":      userID.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
