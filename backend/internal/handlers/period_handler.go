package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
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
	SectionID    string `json:"section_id"`
	DayOrderID   string `json:"day_order_id"`
	PeriodNumber int32  `json:"period_number"`
	SubjectID    string `json:"subject_id"`
	TeacherID    string `json:"teacher_id"`
	Venue        string `json:"venue"`
	StartTime    *string `json:"start_time,omitempty"`
	EndTime      *string `json:"end_time,omitempty"`
}

type UpdatePeriodRequest struct {
	SectionID    string `json:"section_id"`
	DayOrderID   string `json:"day_order_id"`
	PeriodNumber int32  `json:"period_number"`
	SubjectID    string `json:"subject_id"`
	TeacherID    string `json:"teacher_id"`
	Venue        string `json:"venue"`
	StartTime    *string `json:"start_time,omitempty"`
	EndTime      *string `json:"end_time,omitempty"`
}

// CreatePeriod creates a new period
func (h *PeriodHandler) CreatePeriod(w http.ResponseWriter, r *http.Request) {
	var req CreatePeriodRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Period creation failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate and parse UUIDs
	if req.SectionID == "" {
		log.Printf("Period creation failed - Empty section ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Section ID is required")
		return
	}

	sectionID, err := uuid.Parse(req.SectionID)
	if err != nil {
		log.Printf("Period creation failed - Invalid section ID format: %s", req.SectionID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section ID: must be a valid UUID")
		return
	}

	if req.DayOrderID == "" {
		log.Printf("Period creation failed - Empty day order ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Day order ID is required")
		return
	}

	dayOrderID, err := uuid.Parse(req.DayOrderID)
	if err != nil {
		log.Printf("Period creation failed - Invalid day order ID format: %s", req.DayOrderID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid day order ID: must be a valid UUID")
		return
	}

	if req.PeriodNumber <= 0 {
		log.Printf("Period creation failed - Invalid period number: %d", req.PeriodNumber)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid period number: must be a positive integer")
		return
	}

	if req.SubjectID == "" {
		log.Printf("Period creation failed - Empty subject ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject ID is required")
		return
	}

	subjectID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		log.Printf("Period creation failed - Invalid subject ID format: %s", req.SubjectID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid subject ID: must be a valid UUID")
		return
	}

	if req.TeacherID == "" {
		log.Printf("Period creation failed - Empty teacher ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Teacher ID is required")
		return
	}

	_, err = uuid.Parse(req.TeacherID)
	if err != nil {
		log.Printf("Period creation failed - Invalid teacher ID format: %s", req.TeacherID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid teacher ID: must be a valid UUID")
		return
	}

	if req.Venue == "" {
		log.Printf("Period creation failed - Empty venue")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Venue is required")
		return
	}

	if len(req.Venue) > 100 {
		log.Printf("Period creation failed - Venue too long: %s", req.Venue)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Venue must be 100 characters or less")
		return
	}

	// Parse optional time fields
	var startTimePg, endTimePg pgtype.Time
	
	if req.StartTime != nil && *req.StartTime != "" {
		startTime, err := time.Parse("15:04", *req.StartTime)
		if err != nil {
			log.Printf("Period creation failed - Invalid start time format: %s", *req.StartTime)
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid start time format: use HH:MM")
			return
		}
		startTimePg = pgtype.Time{Microseconds: int64(startTime.Hour()*3600+startTime.Minute()*60) * 1000000, Valid: true}
	} else {
		startTimePg = pgtype.Time{Valid: false}
	}

	if req.EndTime != nil && *req.EndTime != "" {
		endTime, err := time.Parse("15:04", *req.EndTime)
		if err != nil {
			log.Printf("Period creation failed - Invalid end time format: %s", *req.EndTime)
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid end time format: use HH:MM")
			return
		}
		endTimePg = pgtype.Time{Microseconds: int64(endTime.Hour()*3600+endTime.Minute()*60) * 1000000, Valid: true}
	} else {
		endTimePg = pgtype.Time{Valid: false}
	}

	params := db.CreatePeriodParams{
		SectionID:    sectionID,
		DayOrderID:   dayOrderID,
		PeriodNumber: req.PeriodNumber,
		SubjectID:    subjectID,
		StartTime:    startTimePg,
		EndTime:      endTimePg,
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

	if sectionIDStr == "" {
		log.Printf("Get schedule failed - Empty section ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Section ID is required")
		return
	}

	sectionID, err := uuid.Parse(sectionIDStr)
	if err != nil {
		log.Printf("Get schedule failed - Invalid section ID format: %s", sectionIDStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section ID: must be a valid UUID")
		return
	}

	if dayOrderIDStr == "" {
		log.Printf("Get schedule failed - Empty day order ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Day order ID is required")
		return
	}

	dayOrderID, err := uuid.Parse(dayOrderIDStr)
	if err != nil {
		log.Printf("Get schedule failed - Invalid day order ID format: %s", dayOrderIDStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid day order ID: must be a valid UUID")
		return
	}

	params := db.GetScheduleByDayOrderParams{
		SectionID:  sectionID,
		DayOrderID: dayOrderID,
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
	if idStr == "" {
		log.Printf("Update period failed - Empty period ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Period ID is required")
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Printf("Update period failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid period ID: must be a valid UUID")
		return
	}

	var req UpdatePeriodRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Update period failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate and parse UUIDs (same as create)
	if req.SectionID == "" {
		log.Printf("Update period failed - Empty section ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Section ID is required")
		return
	}

	sectionID, err := uuid.Parse(req.SectionID)
	if err != nil {
		log.Printf("Update period failed - Invalid section ID format: %s", req.SectionID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section ID: must be a valid UUID")
		return
	}

	if req.DayOrderID == "" {
		log.Printf("Update period failed - Empty day order ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Day order ID is required")
		return
	}

	dayOrderID, err := uuid.Parse(req.DayOrderID)
	if err != nil {
		log.Printf("Update period failed - Invalid day order ID format: %s", req.DayOrderID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid day order ID: must be a valid UUID")
		return
	}

	if req.PeriodNumber <= 0 {
		log.Printf("Update period failed - Invalid period number: %d", req.PeriodNumber)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid period number: must be a positive integer")
		return
	}

	if req.SubjectID == "" {
		log.Printf("Update period failed - Empty subject ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject ID is required")
		return
	}

	subjectID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		log.Printf("Update period failed - Invalid subject ID format: %s", req.SubjectID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid subject ID: must be a valid UUID")
		return
	}

	if req.TeacherID == "" {
		log.Printf("Update period failed - Empty teacher ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Teacher ID is required")
		return
	}

	// Parse optional time fields
	var startTimePg, endTimePg pgtype.Time
	
	if req.StartTime != nil && *req.StartTime != "" {
		startTime, err := time.Parse("15:04", *req.StartTime)
		if err != nil {
			log.Printf("Update period failed - Invalid start time format: %s", *req.StartTime)
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid start time format: use HH:MM")
			return
		}
		startTimePg = pgtype.Time{Microseconds: int64(startTime.Hour()*3600+startTime.Minute()*60) * 1000000, Valid: true}
	} else {
		startTimePg = pgtype.Time{Valid: false}
	}

	if req.EndTime != nil && *req.EndTime != "" {
		endTime, err := time.Parse("15:04", *req.EndTime)
		if err != nil {
			log.Printf("Update period failed - Invalid end time format: %s", *req.EndTime)
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid end time format: use HH:MM")
			return
		}
		endTimePg = pgtype.Time{Microseconds: int64(endTime.Hour()*3600+endTime.Minute()*60) * 1000000, Valid: true}
	} else {
		endTimePg = pgtype.Time{Valid: false}
	}

	// Check if period exists
	_, err = h.repo.GetQueries().GetPeriod(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Update period failed - Period not found: ID %s", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Period with ID %s not found", id))
		} else {
			log.Printf("Update period failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check period existence: database error")
		}
		return
	}

	params := db.UpdatePeriodParams{
		ID:           id,
		SectionID:    sectionID,
		DayOrderID:   dayOrderID,
		PeriodNumber: int32(req.PeriodNumber),
		SubjectID:    subjectID,
		StartTime:    startTimePg,
		EndTime:      endTimePg,
	}

	period, err := h.repo.GetQueries().UpdatePeriod(r.Context(), params)
	if err != nil {
		log.Printf("Update period failed - Database error: %v", err)
		if strings.Contains(err.Error(), "duplicate key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Period already exists for this section, day order, and period number")
		} else if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section, day order, or subject ID")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to update period: database error")
		}
		return
	}

	log.Printf("Period updated successfully: Section %s, Day %s, Period %d (ID: %s)", period.SectionID, period.DayOrderID, period.PeriodNumber, period.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(period)
}

// DeletePeriod deletes a period
func (h *PeriodHandler) DeletePeriod(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		log.Printf("Delete period failed - Empty period ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Period ID is required")
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Printf("Delete period failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid period ID: must be a valid UUID")
		return
	}

	// Check if period exists
	period, err := h.repo.GetQueries().GetPeriod(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Delete period failed - Period not found: ID %s", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Period with ID %s not found", id))
		} else {
			log.Printf("Delete period failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check period existence: database error")
		}
		return
	}

	if period.IsDeleted {
		log.Printf("Delete period skipped - Already deleted: ID %s", id)
		auth.WriteErrorResponse(w, http.StatusGone, fmt.Sprintf("Period with ID %s has already been deleted", id))
		return
	}

	if err := h.repo.GetQueries().DeletePeriod(r.Context(), id); err != nil {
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
		"message": "Period deleted successfully",
	})
}
