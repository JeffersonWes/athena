package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
)

type LeaveRequestService interface {
	CreateLeaveRequest(ctx context.Context, params db.CreateLeaveRequestParams) (db.LeaveRequest, error)
	UpdateLeaveRequestStatus(ctx context.Context, requestID uuid.UUID, status string, userID uuid.UUID, userRole string) (db.LeaveRequest, error)
	UpdateLeaveRequest(ctx context.Context, params db.UpdateLeaveRequestParams, userID uuid.UUID, userRole string) (db.LeaveRequest, error)
	ListAllLeaveRequests(ctx context.Context, limit, offset int32) ([]db.LeaveRequest, error)
	ListLeaveRequestsByStudent(ctx context.Context, studentID uuid.UUID, limit, offset int32) ([]db.LeaveRequest, error)
	DeleteLeaveRequest(ctx context.Context, requestID uuid.UUID, userID uuid.UUID, userRole string) error
}

type LeaveRequestHandler struct {
	service LeaveRequestService
}

func NewLeaveRequestHandler(service LeaveRequestService) *LeaveRequestHandler {
	return &LeaveRequestHandler{service: service}
}

func (h *LeaveRequestHandler) CreateLeaveRequest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TutorID       string `json:"tutor_id"`
		ParentContact string `json:"parent_contact"`
		Reason        string `json:"reason"`
		DocumentURL   string `json:"document_url"`
		StartDate     string `json:"start_date"` // YYYY-MM-DD format
		EndDate       string `json:"end_date"`   // YYYY-MM-DD format
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.TutorID == "" || req.ParentContact == "" || req.Reason == "" || req.StartDate == "" || req.EndDate == "" {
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

	tutorID, err := uuid.Parse(req.TutorID)
	if err != nil {
		log.Printf("Create leave request failed - Invalid tutor UUID: %s", req.TutorID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid tutor ID: must be a valid UUID")
		return
	}

	params := db.CreateLeaveRequestParams{
		StudentID:     userID,
		TutorID:       tutorID,
		ParentContact: req.ParentContact,
		Reason:        pgtype.Text{String: req.Reason, Valid: true},
		DocumentUrl:   pgtype.Text{String: req.DocumentURL, Valid: req.DocumentURL != ""},
		Status:        pgtype.Text{String: "pending", Valid: true},
		StartDate:     pgtype.Date{Time: startDate, Valid: true},
		EndDate:       pgtype.Date{Time: endDate, Valid: true},
	}

	leaveRequest, err := h.service.CreateLeaveRequest(r.Context(), params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(leaveRequest)
}

// UpdateLeaveRequestStatus updates the status of a leave request
func (h *LeaveRequestHandler) UpdateLeaveRequestStatus(w http.ResponseWriter, r *http.Request) {
	requestIDStr := chi.URLParam(r, "id")
	requestID, err := uuid.Parse(requestIDStr)
	if err != nil {
		http.Error(w, "Invalid request ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	var req struct {
		Status string `json:"status"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Status == "" {
		http.Error(w, "Status is required", http.StatusBadRequest)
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

	leaveRequest, err := h.service.UpdateLeaveRequestStatus(r.Context(), requestID, req.Status, userID, userRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(leaveRequest)
}

// UpdateLeaveRequest updates a leave request
func (h *LeaveRequestHandler) UpdateLeaveRequest(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid request ID: must be a valid UUID", http.StatusBadRequest)
		return
	}

	var req struct {
		TutorID       string `json:"tutor_id"`
		ParentContact string `json:"parent_contact"`
		Reason        string `json:"reason"`
		DocumentURL   string `json:"document_url"`
		Status        string `json:"status"`
		StartDate     string `json:"start_date"` // YYYY-MM-DD format
		EndDate       string `json:"end_date"`   // YYYY-MM-DD format
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.TutorID == "" || req.ParentContact == "" || req.Reason == "" || req.StartDate == "" || req.EndDate == "" {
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

	tutorID, err := uuid.Parse(req.TutorID)
	if err != nil {
		log.Printf("Update leave request failed - Invalid tutor UUID: %s", req.TutorID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid tutor ID: must be a valid UUID")
		return
	}

	params := db.UpdateLeaveRequestParams{
		ID:            id,
		TutorID:       tutorID,
		ParentContact: req.ParentContact,
		Reason:        pgtype.Text{String: req.Reason, Valid: true},
		DocumentUrl:   pgtype.Text{String: req.DocumentURL, Valid: req.DocumentURL != ""},
		Status:        pgtype.Text{String: req.Status, Valid: req.Status != ""},
		StartDate:     pgtype.Date{Time: startDate, Valid: true},
		EndDate:       pgtype.Date{Time: endDate, Valid: true},
	}

	leaveRequest, err := h.service.UpdateLeaveRequest(r.Context(), params, userID, userRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(leaveRequest)
}

// ListLeaveRequests lists leave requests with pagination
func (h *LeaveRequestHandler) ListLeaveRequests(w http.ResponseWriter, r *http.Request) {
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
	var requests []db.LeaveRequest
	if userRole == "student" {
		// Students can only see their own requests
		requests, err = h.service.ListLeaveRequestsByStudent(r.Context(), userID, limit, offset)
	} else {
		// Teachers and admins can see all requests
		requests, err = h.service.ListAllLeaveRequests(r.Context(), limit, offset)
	}

	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to fetch leave requests")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(requests)
}

// DeleteLeaveRequest deletes a leave request
func (h *LeaveRequestHandler) DeleteLeaveRequest(w http.ResponseWriter, r *http.Request) {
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
	err = h.service.DeleteLeaveRequest(r.Context(), id, userID, userRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Leave request deleted successfully"})
}
