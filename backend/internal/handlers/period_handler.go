package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/repository"
)

type PeriodHandler struct {
	repo *repository.Repository
}

func NewPeriodHandler(repo *repository.Repository) *PeriodHandler {
	return &PeriodHandler{repo: repo}
}

type CreatePeriodRequest struct {
	SectionID    int64  `json:"section_id"`
	DayOrderID   int32  `json:"day_order_id"`
	PeriodNumber int32  `json:"period_number"`
	SubjectID    int64  `json:"subject_id"`
	TeacherID    int64  `json:"teacher_id"`
	Venue        string `json:"venue"`
}

type UpdatePeriodRequest struct {
	SectionID    int64  `json:"section_id"`
	DayOrderID   int32  `json:"day_order_id"`
	PeriodNumber int32  `json:"period_number"`
	SubjectID    int64  `json:"subject_id"`
	TeacherID    int64  `json:"teacher_id"`
	Venue        string `json:"venue"`
}

// CreatePeriod creates a new period
func (h *PeriodHandler) CreatePeriod(w http.ResponseWriter, r *http.Request) {
	var req CreatePeriodRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Period creation failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate input
	if req.SectionID <= 0 {
		log.Printf("Period creation failed - Invalid section ID: %d", req.SectionID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Section ID is required and must be positive")
		return
	}

	if req.DayOrderID <= 0 {
		log.Printf("Period creation failed - Invalid day order ID: %d", req.DayOrderID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Day order ID is required and must be positive")
		return
	}

	if req.PeriodNumber <= 0 || req.PeriodNumber > 8 {
		log.Printf("Period creation failed - Invalid period number: %d", req.PeriodNumber)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Period number must be between 1 and 8")
		return
	}

	if req.SubjectID <= 0 {
		log.Printf("Period creation failed - Invalid subject ID: %d", req.SubjectID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject ID is required and must be positive")
		return
	}

	if req.TeacherID <= 0 {
		log.Printf("Period creation failed - Invalid teacher ID: %d", req.TeacherID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Teacher ID is required and must be positive")
		return
	}

	if strings.TrimSpace(req.Venue) == "" {
		log.Printf("Period creation failed - Empty venue provided")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Venue is required and cannot be empty")
		return
	}

	if len(req.Venue) > 100 {
		log.Printf("Period creation failed - Venue too long: %d characters", len(req.Venue))
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Venue must be 100 characters or less")
		return
	}

	params := db.CreatePeriodParams{
		SectionID:    req.SectionID,
		DayOrderID:   req.DayOrderID,
		PeriodNumber: req.PeriodNumber,
		SubjectID:    req.SubjectID,
		TeacherID:    req.TeacherID,
		Venue:        req.Venue,
	}

	period, err := h.repo.GetQueries().CreatePeriod(r.Context(), params)
	if err != nil {
		log.Printf("Period creation failed - Database error: %v", err)
		if strings.Contains(err.Error(), "duplicate key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Period already exists for this section, day order, and period number")
		} else if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section, day order, subject, or teacher ID")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create period: database error")
		}
		return
	}

	log.Printf("Period created successfully: Section %d, Day %d, Period %d (ID: %d)", period.SectionID, period.DayOrderID, period.PeriodNumber, period.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(period)
}

// GetPeriod retrieves a period by ID
func (h *PeriodHandler) GetPeriod(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := auth.ParseIDFromURL(idStr)
	if err != nil {
		log.Printf("Get period failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid period ID: must be a positive integer")
		return
	}

	period, err := h.repo.GetQueries().GetPeriod(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Get period failed - Period not found: ID %d", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Period with ID %d not found", id))
		} else {
			log.Printf("Get period failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve period: database error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(period)
}

// ListPeriods retrieves periods with pagination
func (h *PeriodHandler) ListPeriods(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limitStr = "10"
	}
	offsetStr := r.URL.Query().Get("offset")
	if offsetStr == "" {
		offsetStr = "0"
	}

	limit, err := strconv.ParseInt(limitStr, 10, 32)
	if err != nil || limit <= 0 || limit > 100 {
		log.Printf("List periods failed - Invalid limit: %s", limitStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid limit: must be a positive integer between 1 and 100")
		return
	}

	offset, err := strconv.ParseInt(offsetStr, 10, 32)
	if err != nil || offset < 0 {
		log.Printf("List periods failed - Invalid offset: %s", offsetStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid offset: must be a non-negative integer")
		return
	}

	params := db.ListPeriodsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	}

	periods, err := h.repo.GetQueries().ListPeriods(r.Context(), params)
	if err != nil {
		log.Printf("List periods failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve periods: database error")
		return
	}

	// Get total count for pagination info
	totalCount, err := h.repo.GetQueries().CountPeriods(r.Context())
	if err != nil {
		log.Printf("List periods failed - Count error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to count periods: database error")
		return
	}

	response := map[string]interface{}{
		"periods": periods,
		"pagination": map[string]interface{}{
			"limit":       limit,
			"offset":      offset,
			"total_count": totalCount,
			"has_more":    int64(offset)+int64(limit) < totalCount,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// GetScheduleByDayOrder retrieves timetable for a section and day order
func (h *PeriodHandler) GetScheduleByDayOrder(w http.ResponseWriter, r *http.Request) {
	sectionIDStr := chi.URLParam(r, "section_id")
	dayOrderIDStr := chi.URLParam(r, "day_order_id")

	sectionID, err := strconv.ParseInt(sectionIDStr, 10, 64)
	if err != nil || sectionID <= 0 {
		log.Printf("Get schedule failed - Invalid section ID: %s", sectionIDStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section ID: must be a positive integer")
		return
	}

	dayOrderID, err := strconv.ParseInt(dayOrderIDStr, 10, 32)
	if err != nil || dayOrderID <= 0 {
		log.Printf("Get schedule failed - Invalid day order ID: %s", dayOrderIDStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid day order ID: must be a positive integer")
		return
	}

	params := db.GetScheduleByDayOrderParams{
		SectionID:  sectionID,
		DayOrderID: int32(dayOrderID),
	}

	schedule, err := h.repo.GetQueries().GetScheduleByDayOrder(r.Context(), params)
	if err != nil {
		log.Printf("Get schedule failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve schedule: database error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"section_id":   sectionID,
		"day_order_id": dayOrderID,
		"periods":      schedule,
	})
}

// UpdatePeriod updates an existing period
func (h *PeriodHandler) UpdatePeriod(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := auth.ParseIDFromURL(idStr)
	if err != nil {
		log.Printf("Update period failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid period ID: must be a positive integer")
		return
	}

	var req UpdatePeriodRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Update period failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate input (same as create)
	if req.SectionID <= 0 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Section ID is required and must be positive")
		return
	}

	if req.DayOrderID <= 0 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Day order ID is required and must be positive")
		return
	}

	if req.PeriodNumber <= 0 || req.PeriodNumber > 8 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Period number must be between 1 and 8")
		return
	}

	if req.SubjectID <= 0 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject ID is required and must be positive")
		return
	}

	if req.TeacherID <= 0 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Teacher ID is required and must be positive")
		return
	}

	if strings.TrimSpace(req.Venue) == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Venue is required and cannot be empty")
		return
	}

	if len(req.Venue) > 100 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Venue must be 100 characters or less")
		return
	}

	// Check if period exists
	_, err = h.repo.GetQueries().GetPeriod(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Update period failed - Period not found: ID %d", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Period with ID %d not found", id))
		} else {
			log.Printf("Update period failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check period existence: database error")
		}
		return
	}

	params := db.UpdatePeriodParams{
		ID:           id,
		SectionID:    req.SectionID,
		DayOrderID:   req.DayOrderID,
		PeriodNumber: req.PeriodNumber,
		SubjectID:    req.SubjectID,
		TeacherID:    req.TeacherID,
		Venue:        req.Venue,
	}

	period, err := h.repo.GetQueries().UpdatePeriod(r.Context(), params)
	if err != nil {
		log.Printf("Update period failed - Database error: %v", err)
		if strings.Contains(err.Error(), "duplicate key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Period already exists for this section, day order, and period number")
		} else if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section, day order, subject, or teacher ID")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to update period: database error")
		}
		return
	}

	log.Printf("Period updated successfully: Section %d, Day %d, Period %d (ID: %d)", period.SectionID, period.DayOrderID, period.PeriodNumber, period.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(period)
}

// DeletePeriod deletes a period
func (h *PeriodHandler) DeletePeriod(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := auth.ParseIDFromURL(idStr)
	if err != nil {
		log.Printf("Delete period failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid period ID: must be a positive integer")
		return
	}

	// Check if period exists
	period, err := h.repo.GetQueries().GetPeriod(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Delete period failed - Period not found: ID %d", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Period with ID %d not found", id))
		} else {
			log.Printf("Delete period failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check period existence: database error")
		}
		return
	}

	err = h.repo.GetQueries().DeletePeriod(r.Context(), id)
	if err != nil {
		log.Printf("Delete period failed - Database error: %v", err)
		if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Cannot delete period: it has associated substitutions. Delete them first.")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to delete period: database error")
		}
		return
	}

	log.Printf("Period deleted successfully: Section %d, Day %d, Period %d (ID: %d)", period.SectionID, period.DayOrderID, period.PeriodNumber, id)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": fmt.Sprintf("Period deleted successfully"),
	})
}
