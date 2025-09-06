package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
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
		TutorID int64  `json:"tutor_id"`
		HodID   int64  `json:"hod_id"`
		Reason  string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.TutorID == 0 || req.HodID == 0 || req.Reason == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Get current user from context (set by JWT middleware)
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	params := db.CreateOnDutyRequestParams{
		StudentID:   userID,
		TutorID:     req.TutorID,
		HodID:       req.HodID,
		DocumentUrl: pgtype.Text{String: "", Valid: false},
		Reason:      pgtype.Text{String: req.Reason, Valid: true},
		Status:      pgtype.Text{String: "pending", Valid: true},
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
	requestID, err := strconv.ParseInt(requestIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid request ID", http.StatusBadRequest)
		return
	}

	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == 0 {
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
	requestID, err := strconv.ParseInt(requestIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid request ID", http.StatusBadRequest)
		return
	}

	// Get current user from context
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil || userID == 0 {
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
	requestID, err := strconv.ParseInt(requestIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid request ID", http.StatusBadRequest)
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
	if err != nil || userID == 0 {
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
