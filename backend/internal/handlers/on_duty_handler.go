package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/service"
)

type OnDutyHandler struct {
	service *service.OnDutyService
}

func NewOnDutyHandler(service *service.OnDutyService) *OnDutyHandler {
	return &OnDutyHandler{service: service}
}

func (h *OnDutyHandler) CreateOnDutyRequest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TutorID   string `json:"tutor_id"`
		HodID     string `json:"hod_id"`
		Reason    string `json:"reason"`
		StartDate string `json:"start_date"` // YYYY-MM-DD format
		EndDate   string `json:"end_date"`   // YYYY-MM-DD format
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.TutorID == "" || req.HodID == "" || req.Reason == "" || req.StartDate == "" || req.EndDate == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		http.Error(w, "Invalid start date format, use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		http.Error(w, "Invalid end date format, use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	// Validate date range
	if endDate.Before(startDate) {
		http.Error(w, "End date cannot be before start date", http.StatusBadRequest)
		return
	}

	// Get current user from context (set by Paseto middleware)
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated: "+err.Error())
		return
	}
	if userID == uuid.Nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User ID is zero")
		return
	}

	// Parse UUID strings
	tutorID, err := uuid.Parse(req.TutorID)
	if err != nil {
		http.Error(w, "Invalid tutor ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	hodID, err := uuid.Parse(req.HodID)
	if err != nil {
		http.Error(w, "Invalid HOD ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	params := db.CreateOnDutyRequestParams{
		StudentID:   userID,
		TutorID:     tutorID,
		HodID:       hodID,
		DocumentUrl: pgtype.Text{String: "", Valid: false},
		Reason:      pgtype.Text{String: req.Reason, Valid: true},
		Status:      pgtype.Text{String: "pending", Valid: true},
		StartDate:   pgtype.Date{Time: startDate, Valid: true},
		EndDate:     pgtype.Date{Time: endDate, Valid: true},
	}

	onDutyRequest, err := h.service.CreateOnDutyRequestWithValidation(r.Context(), params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(onDutyRequest)
}

// ApproveByTutor approves an on-duty request by tutor
func (h *OnDutyHandler) ApproveByTutor(w http.ResponseWriter, r *http.Request) {
	requestIDStr := chi.URLParam(r, "id")
	requestID, err := uuid.Parse(requestIDStr)
	if err != nil {
		http.Error(w, "Invalid request ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == uuid.Nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	_, err = h.service.ApproveByTutor(r.Context(), requestID, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Request approved by tutor"})
}

// ApproveByHOD approves an on-duty request by HOD
func (h *OnDutyHandler) ApproveByHOD(w http.ResponseWriter, r *http.Request) {
	requestIDStr := chi.URLParam(r, "id")
	requestID, err := uuid.Parse(requestIDStr)
	if err != nil {
		http.Error(w, "Invalid request ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == uuid.Nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	_, err = h.service.ApproveByHOD(r.Context(), requestID, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Request approved by HOD"})
}

// RejectRequest rejects an on-duty request
func (h *OnDutyHandler) RejectRequest(w http.ResponseWriter, r *http.Request) {
	requestIDStr := chi.URLParam(r, "id")
	requestID, err := uuid.Parse(requestIDStr)
	if err != nil {
		http.Error(w, "Invalid request ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Reason == "" {
		http.Error(w, "Reason is required", http.StatusBadRequest)
		return
	}

	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == uuid.Nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user role from context
	userRole, err := auth.GetUserRoleFromContext(r.Context())
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	_, err = h.service.RejectRequest(r.Context(), requestID, userID, userRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Request rejected successfully"})
}

// ListOnDutyRequests lists on-duty requests with pagination
func (h *OnDutyHandler) ListOnDutyRequests(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := int32(10) // default
	if limitStr != "" {
		if parsedLimit, err := strconv.ParseInt(limitStr, 10, 32); err == nil {
			limit = int32(parsedLimit)
		}
	}

	offset := int32(0) // default
	if offsetStr != "" {
		if parsedOffset, err := strconv.ParseInt(offsetStr, 10, 32); err == nil {
			offset = int32(parsedOffset)
		}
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

	// List requests based on user role
	var requests []db.OnDutyRequest
	if userRole == "student" {
		// Students can only see their own requests
		requests, err = h.service.ListOnDutyRequestsByStudent(r.Context(), userID, limit, offset)
	} else {
		// Teachers and admins can see all requests
		requests, err = h.service.ListAllOnDutyRequests(r.Context(), limit, offset)
	}

	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to fetch on-duty requests")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(requests)
}

// DeleteOnDutyRequest deletes an on-duty request
func (h *OnDutyHandler) DeleteOnDutyRequest(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid request ID: must be a valid UUID", http.StatusBadRequest)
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

	// Check if user has permission to delete this request
	err = h.service.DeleteOnDutyRequest(r.Context(), id, userID, userRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "On-duty request deleted successfully"})
}

// UpdateOnDutyRequest updates an on-duty request
func (h *OnDutyHandler) UpdateOnDutyRequest(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid request ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	var req struct {
		TutorID   string `json:"tutor_id"`
		HodID     string `json:"hod_id"`
		Reason    string `json:"reason"`
		StartDate string `json:"start_date"` // YYYY-MM-DD format
		EndDate   string `json:"end_date"`   // YYYY-MM-DD format
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.TutorID == "" || req.HodID == "" || req.Reason == "" || req.StartDate == "" || req.EndDate == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		http.Error(w, "Invalid start date format, use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		http.Error(w, "Invalid end date format, use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	// Validate date range
	if endDate.Before(startDate) {
		http.Error(w, "End date cannot be before start date", http.StatusBadRequest)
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

	// Parse UUID strings
	tutorID, err := uuid.Parse(req.TutorID)
	if err != nil {
		http.Error(w, "Invalid tutor ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	hodID, err := uuid.Parse(req.HodID)
	if err != nil {
		http.Error(w, "Invalid HOD ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	// Create update parameters
	updateParams := db.UpdateOnDutyRequestParams{
		ID:          id,
		TutorID:     tutorID,
		HodID:       hodID,
		DocumentUrl: pgtype.Text{String: "", Valid: false}, // Keep existing document URL
		Reason:      pgtype.Text{String: req.Reason, Valid: true},
		Status:      pgtype.Text{String: "pending", Valid: true}, // Default status
		StartDate:   pgtype.Date{Time: startDate, Valid: true},
		EndDate:     pgtype.Date{Time: endDate, Valid: true},
	}

	// Update the request
	onDutyRequest, err := h.service.UpdateOnDutyRequest(r.Context(), updateParams, userID, userRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(onDutyRequest)
}
