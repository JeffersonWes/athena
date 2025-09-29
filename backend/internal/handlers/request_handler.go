package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/service"
)

// RequestHandler handles unified request endpoints (on-duty + leave)
type RequestHandler struct {
	onDutyService *service.OnDutyService
	leaveService  LeaveRequestService
}

// NewRequestHandler creates a new request handler
func NewRequestHandler(onDutyService *service.OnDutyService, leaveService LeaveRequestService) *RequestHandler {
	return &RequestHandler{
		onDutyService: onDutyService,
		leaveService:  leaveService,
	}
}

// UnifiedRequest represents a combined request (on-duty or leave)
type UnifiedRequest struct {
	ID            string    `json:"id"`
	Type          string    `json:"type"` // "on_duty" or "leave"
	StudentID     string    `json:"student_id"`
	TutorID       string    `json:"tutor_id"`
	HodID         *string   `json:"hod_id,omitempty"`         // Only for on-duty
	ParentContact *string   `json:"parent_contact,omitempty"` // Only for leave
	Reason        string    `json:"reason"`
	Status        string    `json:"status"`
	StartDate     string    `json:"start_date"`
	EndDate       string    `json:"end_date"`
	DocumentURL   *string   `json:"document_url,omitempty"` // Only for leave
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// GetMyRequests returns all requests (on-duty + leave) for the current user
// Supports filtering by type and status
func (h *RequestHandler) GetMyRequests(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get query parameters
	requestType := r.URL.Query().Get("type")   // "on_duty", "leave", or empty for all
	status := r.URL.Query().Get("status")      // "pending", "approved", "rejected", or empty for all
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	// Parse pagination
	limit := int32(50)
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = int32(l)
		}
	}

	offset := int32(0)
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = int32(o)
		}
	}

	var unifiedRequests []UnifiedRequest

	// Fetch on-duty requests if type is empty or "on_duty"
	if requestType == "" || requestType == "on_duty" {
		onDutyRequests, err := h.fetchOnDutyRequests(r, claims, limit, offset)
		if err != nil {
			http.Error(w, "Failed to fetch on-duty requests: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Convert to unified format and filter by status if needed
		for _, req := range onDutyRequests {
			reqStatus := req.Status.String
			if status == "" || reqStatus == status {
				hodID := req.HodID.String()
				unifiedRequests = append(unifiedRequests, UnifiedRequest{
					ID:        req.ID.String(),
					Type:      "on_duty",
					StudentID: req.StudentID.String(),
					TutorID:   req.TutorID.String(),
					HodID:     &hodID,
					Reason:    req.Reason.String,
					Status:    reqStatus,
					StartDate: req.StartDate.Time.Format("2006-01-02"),
					EndDate:   req.EndDate.Time.Format("2006-01-02"),
					CreatedAt: req.CreatedAt,
					UpdatedAt: req.UpdatedAt,
				})
			}
		}
	}

	// Fetch leave requests if type is empty or "leave"
	if requestType == "" || requestType == "leave" {
		leaveRequests, err := h.fetchLeaveRequests(r, claims, limit, offset)
		if err != nil {
			http.Error(w, "Failed to fetch leave requests: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Convert to unified format and filter by status if needed
		for _, req := range leaveRequests {
			reqStatus := req.Status.String
			if status == "" || reqStatus == status {
				parentContact := req.ParentContact
				var docURL *string
				if req.DocumentUrl.Valid {
					docURL = &req.DocumentUrl.String
				}

				unifiedRequests = append(unifiedRequests, UnifiedRequest{
					ID:            req.ID.String(),
					Type:          "leave",
					StudentID:     req.StudentID.String(),
					TutorID:       req.TutorID.String(),
					ParentContact: &parentContact,
					Reason:        req.Reason.String,
					Status:        reqStatus,
					StartDate:     req.StartDate.Time.Format("2006-01-02"),
					EndDate:       req.EndDate.Time.Format("2006-01-02"),
					DocumentURL:   docURL,
					CreatedAt:     req.CreatedAt,
					UpdatedAt:     req.UpdatedAt,
				})
			}
		}
	}

	// Sort by created_at descending (most recent first)
	// Simple bubble sort since we're dealing with small datasets
	for i := 0; i < len(unifiedRequests)-1; i++ {
		for j := 0; j < len(unifiedRequests)-i-1; j++ {
			if unifiedRequests[j].CreatedAt.Before(unifiedRequests[j+1].CreatedAt) {
				unifiedRequests[j], unifiedRequests[j+1] = unifiedRequests[j+1], unifiedRequests[j]
			}
		}
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"requests": unifiedRequests,
		"total":    len(unifiedRequests),
		"filters": map[string]interface{}{
			"type":   requestType,
			"status": status,
		},
	})
}

// fetchOnDutyRequests fetches on-duty requests based on user role
func (h *RequestHandler) fetchOnDutyRequests(r *http.Request, claims *auth.PasetoClaims, limit, offset int32) ([]db.OnDutyRequest, error) {
	// Students see only their own requests
	if claims.Role == "student" {
		return h.onDutyService.ListOnDutyRequestsByStudent(r.Context(), claims.UserID, limit, offset)
	}

	// Teachers and admins see all requests
	return h.onDutyService.ListAllOnDutyRequests(r.Context(), limit, offset)
}

// fetchLeaveRequests fetches leave requests based on user role
func (h *RequestHandler) fetchLeaveRequests(r *http.Request, claims *auth.PasetoClaims, limit, offset int32) ([]db.LeaveRequest, error) {
	// Students see only their own requests
	if claims.Role == "student" {
		return h.leaveService.ListLeaveRequestsByStudent(r.Context(), claims.UserID, limit, offset)
	}

	// Teachers and admins see all requests
	return h.leaveService.ListAllLeaveRequests(r.Context(), limit, offset)
}
