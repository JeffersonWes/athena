package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/repository"
)

type ScheduleHandler struct {
	repo *repository.Repository
}

func NewScheduleHandler(repo *repository.Repository) *ScheduleHandler {
	return &ScheduleHandler{repo: repo}
}

type ScheduleResponse struct {
	ID           string  `json:"id"`
	SectionID    string  `json:"section_id"`
	SectionName  string  `json:"section_name"`
	SubjectID    string  `json:"subject_id"`
	SubjectName  string  `json:"subject_name"`
	SubjectCode  string  `json:"subject_code"`
	TeacherID    string  `json:"teacher_id"`
	TeacherName  string  `json:"teacher_name"`
	DayOrderID   string  `json:"day_order_id"`
	DayOrderName string  `json:"day_order_name"`
	PeriodNumber int32   `json:"period_number"`
	StartTime    *string `json:"start_time,omitempty"`
	EndTime      *string `json:"end_time,omitempty"`
	Venue        string  `json:"venue,omitempty"`
	CreatedAt    string  `json:"created_at"`
}

type TimetableResponse struct {
	SectionID   string                       `json:"section_id"`
	SectionName string                       `json:"section_name"`
	Schedule    map[string][]ScheduleResponse `json:"schedule"` // day_order -> periods
}

type CreateScheduleRequest struct {
	SectionID    string  `json:"section_id"`
	SubjectID    string  `json:"subject_id"`
	TeacherID    string  `json:"teacher_id"`
	DayOrderID   string  `json:"day_order_id"`
	PeriodNumber int32   `json:"period_number"`
	StartTime    *string `json:"start_time,omitempty"`
	EndTime      *string `json:"end_time,omitempty"`
	Venue        string  `json:"venue,omitempty"`
}

type UpdateScheduleRequest struct {
	SectionID    string  `json:"section_id"`
	SubjectID    string  `json:"subject_id"`
	TeacherID    string  `json:"teacher_id"`
	DayOrderID   string  `json:"day_order_id"`
	PeriodNumber int32   `json:"period_number"`
	StartTime    *string `json:"start_time,omitempty"`
	EndTime      *string `json:"end_time,omitempty"`
	Venue        string  `json:"venue,omitempty"`
}

type GenerateTimetableRequest struct {
	SectionID string                 `json:"section_id"`
	Settings  map[string]interface{} `json:"settings,omitempty"`
}

type BulkUpdateSchedulesRequest struct {
	Schedules []UpdateScheduleRequest `json:"schedules"`
}

// GetSchedules retrieves schedules with optional filters
func (h *ScheduleHandler) GetSchedules(w http.ResponseWriter, r *http.Request) {
	sectionID := r.URL.Query().Get("section_id")
	teacherID := r.URL.Query().Get("teacher_id")
	dayOrder := r.URL.Query().Get("day_order")
	_ = r.URL.Query().Get("date") // dateStr not used yet

	// For now, delegate to period handler logic
	// This would need to be implemented with proper schedule queries
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := int32(20)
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

	// Get periods (which represent schedule items)
	periods, err := h.repo.GetQueries().ListPeriods(r.Context(), db.ListPeriodsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to fetch schedules")
		return
	}

	schedules := make([]ScheduleResponse, 0, len(periods))
	for _, period := range periods {
		schedule := h.convertPeriodToSchedule(period)
		
		// Apply filters
		if sectionID != "" && schedule.SectionID != sectionID {
			continue
		}
		if teacherID != "" && schedule.TeacherID != teacherID {
			continue
		}
		if dayOrder != "" && schedule.DayOrderName != dayOrder {
			continue
		}
		
		schedules = append(schedules, schedule)
	}

	auth.WriteJSONResponse(w, http.StatusOK, schedules)
}

// GetTodaySchedule retrieves today's schedule
func (h *ScheduleHandler) GetTodaySchedule(w http.ResponseWriter, r *http.Request) {
	sectionID := r.URL.Query().Get("section_id")
	teacherID := r.URL.Query().Get("teacher_id")

	// Get current day order (this would need to be implemented)
	// For now, return empty schedule
	schedules := []ScheduleResponse{}

	// Apply filters if provided
	if sectionID != "" || teacherID != "" {
		// Filter logic would go here
	}

	auth.WriteJSONResponse(w, http.StatusOK, schedules)
}

// GetWeekSchedule retrieves week schedule
func (h *ScheduleHandler) GetWeekSchedule(w http.ResponseWriter, r *http.Request) {
	_ = r.URL.Query().Get("section_id")   // sectionID not used yet
	_ = r.URL.Query().Get("teacher_id")   // teacherID not used yet
	_ = r.URL.Query().Get("start_date")   // startDate not used yet

	// This would need proper implementation with week logic
	weekSchedule := map[string][]ScheduleResponse{
		"monday":    {},
		"tuesday":   {},
		"wednesday": {},
		"thursday":  {},
		"friday":    {},
		"saturday":  {},
	}

	auth.WriteJSONResponse(w, http.StatusOK, weekSchedule)
}

// GetScheduleById retrieves a specific schedule by ID
func (h *ScheduleHandler) GetScheduleById(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid schedule ID")
		return
	}

	period, err := h.repo.GetQueries().GetPeriod(r.Context(), id)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "Schedule not found")
		return
	}

	schedule := h.convertPeriodToSchedule(period)
	auth.WriteJSONResponse(w, http.StatusOK, schedule)
}

// CreateSchedule creates a new schedule entry
func (h *ScheduleHandler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	var req CreateScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate required fields
	if req.SectionID == "" || req.SubjectID == "" || req.DayOrderID == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "section_id, subject_id, and day_order_id are required")
		return
	}

	sectionID, err := uuid.Parse(req.SectionID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section_id format")
		return
	}

	subjectID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid subject_id format")
		return
	}

	dayOrderID, err := uuid.Parse(req.DayOrderID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid day_order_id format")
		return
	}

	// Parse start and end times if provided
	var startTime, endTime pgtype.Time
	if req.StartTime != nil {
		if t, err := time.Parse("15:04", *req.StartTime); err == nil {
			startTime = pgtype.Time{Microseconds: int64(t.Hour()*3600+t.Minute()*60) * 1000000, Valid: true}
		}
	}
	if req.EndTime != nil {
		if t, err := time.Parse("15:04", *req.EndTime); err == nil {
			endTime = pgtype.Time{Microseconds: int64(t.Hour()*3600+t.Minute()*60) * 1000000, Valid: true}
		}
	}

	period, err := h.repo.GetQueries().CreatePeriod(r.Context(), db.CreatePeriodParams{
		SectionID:    sectionID,
		SubjectID:    subjectID,
		DayOrderID:   dayOrderID,
		PeriodNumber: req.PeriodNumber,
		StartTime:    startTime,
		EndTime:      endTime,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create schedule")
		return
	}

	schedule := h.convertPeriodToSchedule(period)
	auth.WriteJSONResponse(w, http.StatusCreated, schedule)
}

// UpdateSchedule updates an existing schedule
func (h *ScheduleHandler) UpdateSchedule(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	_, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid schedule ID")
		return
	}

	var req UpdateScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// This would need proper update implementation
	auth.WriteErrorResponse(w, http.StatusNotImplemented, "Schedule update not implemented yet")
}

// DeleteSchedule deletes a schedule
func (h *ScheduleHandler) DeleteSchedule(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid schedule ID")
		return
	}

	err = h.repo.GetQueries().DeletePeriod(r.Context(), id)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "Schedule not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetTimetable retrieves complete timetable for a section or teacher
func (h *ScheduleHandler) GetTimetable(w http.ResponseWriter, r *http.Request) {
	sectionID := r.URL.Query().Get("section_id")
	teacherID := r.URL.Query().Get("teacher_id")

	if sectionID == "" && teacherID == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Either section_id or teacher_id is required")
		return
	}

	// This would need proper timetable implementation
	timetable := TimetableResponse{
		SectionID:   sectionID,
		SectionName: "Sample Section",
		Schedule: map[string][]ScheduleResponse{
			"Day 1": {},
			"Day 2": {},
			"Day 3": {},
			"Day 4": {},
			"Day 5": {},
		},
	}

	auth.WriteJSONResponse(w, http.StatusOK, timetable)
}

// GenerateTimetable generates a new timetable
func (h *ScheduleHandler) GenerateTimetable(w http.ResponseWriter, r *http.Request) {
	var req GenerateTimetableRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.SectionID == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "section_id is required")
		return
	}

	// This would need proper timetable generation logic
	timetable := TimetableResponse{
		SectionID:   req.SectionID,
		SectionName: "Generated Section",
		Schedule: map[string][]ScheduleResponse{
			"Day 1": {},
			"Day 2": {},
			"Day 3": {},
			"Day 4": {},
			"Day 5": {},
		},
	}

	auth.WriteJSONResponse(w, http.StatusCreated, timetable)
}

// BulkUpdateSchedules updates multiple schedules at once
func (h *ScheduleHandler) BulkUpdateSchedules(w http.ResponseWriter, r *http.Request) {
	var req BulkUpdateSchedulesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if len(req.Schedules) == 0 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "schedules array is required")
		return
	}

	// This would need proper bulk update implementation
	updatedSchedules := make([]ScheduleResponse, 0, len(req.Schedules))

	auth.WriteJSONResponse(w, http.StatusOK, updatedSchedules)
}

// GetCurrentDayOrder retrieves the current day order
func (h *ScheduleHandler) GetCurrentDayOrder(w http.ResponseWriter, r *http.Request) {
	// This would need proper day order logic
	dayOrder := map[string]interface{}{
		"id":           "day-1",
		"name":         "Day 1",
		"current_date": time.Now().Format("2006-01-02"),
		"is_active":    true,
	}

	auth.WriteJSONResponse(w, http.StatusOK, dayOrder)
}

// SetDayOrder sets the current day order
func (h *ScheduleHandler) SetDayOrder(w http.ResponseWriter, r *http.Request) {
	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	dayOrderID, ok := req["day_order_id"].(string)
	if !ok || dayOrderID == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "day_order_id is required")
		return
	}

	// This would need proper day order setting logic
	dayOrder := map[string]interface{}{
		"id":           dayOrderID,
		"name":         "Day Order",
		"current_date": time.Now().Format("2006-01-02"),
		"is_active":    true,
	}

	auth.WriteJSONResponse(w, http.StatusOK, dayOrder)
}

// GetPeriodConfiguration retrieves period configuration
func (h *ScheduleHandler) GetPeriodConfiguration(w http.ResponseWriter, r *http.Request) {
	// This would return period timings configuration
	periods := []map[string]interface{}{
		{"period": 1, "start_time": "09:00", "end_time": "09:50"},
		{"period": 2, "start_time": "09:50", "end_time": "10:40"},
		{"period": 3, "start_time": "11:00", "end_time": "11:50"},
		{"period": 4, "start_time": "11:50", "end_time": "12:40"},
		{"period": 5, "start_time": "13:30", "end_time": "14:20"},
		{"period": 6, "start_time": "14:20", "end_time": "15:10"},
		{"period": 7, "start_time": "15:10", "end_time": "16:00"},
		{"period": 8, "start_time": "16:00", "end_time": "16:50"},
	}

	response := map[string]interface{}{
		"periods": periods,
		"total":   len(periods),
	}

	auth.WriteJSONResponse(w, http.StatusOK, response)
}

// UpdatePeriodConfiguration updates period configuration
func (h *ScheduleHandler) UpdatePeriodConfiguration(w http.ResponseWriter, r *http.Request) {
	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// This would need proper period configuration update logic
	auth.WriteJSONResponse(w, http.StatusOK, req)
}

// Helper function to convert period to schedule response
func (h *ScheduleHandler) convertPeriodToSchedule(period db.Period) ScheduleResponse {
	schedule := ScheduleResponse{
		ID:           period.ID.String(),
		SectionID:    period.SectionID.String(),
		SubjectID:    period.SubjectID.String(),
		DayOrderID:   period.DayOrderID.String(),
		PeriodNumber: period.PeriodNumber,
		CreatedAt:    period.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
	}

	if period.StartTime.Valid {
		// Convert microseconds to time
		totalSeconds := period.StartTime.Microseconds / 1000000
		hours := totalSeconds / 3600
		minutes := (totalSeconds % 3600) / 60
		startTime := fmt.Sprintf("%02d:%02d", hours, minutes)
		schedule.StartTime = &startTime
	}

	if period.EndTime.Valid {
		// Convert microseconds to time
		totalSeconds := period.EndTime.Microseconds / 1000000
		hours := totalSeconds / 3600
		minutes := (totalSeconds % 3600) / 60
		endTime := fmt.Sprintf("%02d:%02d", hours, minutes)
		schedule.EndTime = &endTime
	}

	// These would need to be fetched from related tables
	schedule.SectionName = "Section Name"
	schedule.SubjectName = "Subject Name"
	schedule.SubjectCode = "SUB001"
	schedule.TeacherName = "Teacher Name"
	schedule.DayOrderName = "Day Order"

	return schedule
}
