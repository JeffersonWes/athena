package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pratikab/athena/backend/internal/auth"
	db "github.com/pratikab/athena/backend/db/sqlc"
)

type SubjectStore interface {
	CreateSubject(ctx context.Context, params db.CreateSubjectParams) (db.Subject, error)
	GetSubject(ctx context.Context, id uuid.UUID) (db.Subject, error)
	GetSubjectByCode(ctx context.Context, code string) (db.Subject, error)
	ListSubjects(ctx context.Context, params db.ListSubjectsParams) ([]db.Subject, error)
	CountSubjects(ctx context.Context) (int64, error)
	ListSubjectsByDepartment(ctx context.Context, params db.ListSubjectsByDepartmentParams) ([]db.Subject, error)
	ListSubjectsByYear(ctx context.Context, params db.ListSubjectsByYearParams) ([]db.Subject, error)
	UpdateSubject(ctx context.Context, params db.UpdateSubjectParams) (db.Subject, error)
	DeleteSubject(ctx context.Context, id uuid.UUID) error
}

type SubjectHandler struct {
	store SubjectStore
}

func NewSubjectHandler(store SubjectStore) *SubjectHandler {
	return &SubjectHandler{store: store}
}

type CreateSubjectRequest struct {
	Name         string `json:"name" validate:"required,min=1,max=100"`
	Code         string `json:"code" validate:"required,min=1,max=20"`
	DepartmentID string `json:"department_id" validate:"required"`
	Year         int    `json:"year" validate:"required,min=1,max=4"`
	Semester     int    `json:"semester" validate:"required,min=1,max=2"`
	Credits      int    `json:"credits" validate:"required,min=1,max=10"`
}

type UpdateSubjectRequest struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	DepartmentID string `json:"department_id"`
	Year         int    `json:"year"`
	Semester     int    `json:"semester"`
	Credits      int    `json:"credits"`
}

// CreateSubject creates a new subject
func (h *SubjectHandler) CreateSubject(w http.ResponseWriter, r *http.Request) {
	var req CreateSubjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Subject creation failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	if strings.TrimSpace(req.Code) == "" {
		log.Printf("Subject creation failed - Empty code provided")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject code is required and cannot be empty")
		return
	}
	if len(req.Code) > 20 {
		log.Printf("Subject creation failed - Code too long: %d characters", len(req.Code))
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject code must be 20 characters or less")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		log.Printf("Subject creation failed - Empty name provided")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject name is required and cannot be empty")
		return
	}
	if len(req.Name) > 100 {
		log.Printf("Subject creation failed - Name too long: %d characters", len(req.Name))
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject name must be 100 characters or less")
		return
	}
	if req.DepartmentID == "" {
		log.Printf("Subject creation failed - Empty department ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Department ID is required")
		return
	}

	departmentID, err := uuid.Parse(req.DepartmentID)
	if err != nil {
		log.Printf("Subject creation failed - Invalid department ID format: %s", req.DepartmentID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID: must be a valid UUID")
		return
	}
	if req.Year <= 0 || req.Year > 4 {
		log.Printf("Subject creation failed - Invalid year: %d", req.Year)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Year must be between 1 and 4")
		return
	}

	params := db.CreateSubjectParams{
		Name:     strings.TrimSpace(req.Name),
		Code:     strings.TrimSpace(req.Code),
		Column3:  departmentID,
		Year:     int32(req.Year),
		Semester: int32(req.Semester),
		Credits:  int32(req.Credits),
	}

	subject, err := h.store.CreateSubject(r.Context(), params)
	if err != nil {
		log.Printf("Subject creation failed - Database error: %v", err)
		if strings.Contains(err.Error(), "duplicate key") {
			if strings.Contains(err.Error(), "code") {
				auth.WriteErrorResponse(w, http.StatusConflict, "Subject with this code already exists")
			} else {
				auth.WriteErrorResponse(w, http.StatusConflict, "Subject already exists")
			}
		} else if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create subject: database error")
		}
		return
	}

	log.Printf("Subject created successfully: %s - %s (ID: %s)", subject.Code, subject.Name, subject.ID.String())
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(subject)
}

// GetSubject retrieves a subject by ID
func (h *SubjectHandler) GetSubject(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := auth.ParseIDFromURL(idStr)
	if err != nil {
		log.Printf("Get subject failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid subject ID: must be a valid UUID")
		return
	}

	subject, err := h.store.GetSubject(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Get subject failed - Subject not found: ID %s", id.String())
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Subject with ID %s not found", id.String()))
		} else {
			log.Printf("Get subject failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve subject: database error")
		}
		return
	}

	if subject.IsDeleted {
		log.Printf("Get subject failed - Subject already deleted: ID %s", id.String())
		auth.WriteErrorResponse(w, http.StatusGone, fmt.Sprintf("Subject with ID %s has already been deleted", id.String()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(subject)
}

// GetSubjectByCode retrieves a subject by code
func (h *SubjectHandler) GetSubjectByCode(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if strings.TrimSpace(code) == "" {
		log.Printf("Get subject by code failed - Empty code provided")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject code is required")
		return
	}

	subject, err := h.store.GetSubjectByCode(r.Context(), code)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Get subject by code failed - Subject not found: Code %s", code)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Subject with code %s not found", code))
		} else {
			log.Printf("Get subject by code failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve subject: database error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(subject)
}

// ListSubjects retrieves subjects with pagination
func (h *SubjectHandler) ListSubjects(w http.ResponseWriter, r *http.Request) {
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
		log.Printf("List subjects failed - Invalid limit: %s", limitStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid limit: must be a positive integer between 1 and 100")
		return
	}

	offset, err := strconv.ParseInt(offsetStr, 10, 32)
	if err != nil || offset < 0 {
		log.Printf("List subjects failed - Invalid offset: %s", offsetStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid offset: must be a non-negative integer")
		return
	}

	params := db.ListSubjectsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	}

	subjects, err := h.store.ListSubjects(r.Context(), params)
	if err != nil {
		log.Printf("List subjects failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve subjects: database error")
		return
	}

	totalCount, err := h.store.CountSubjects(r.Context())
	if err != nil {
		log.Printf("List subjects failed - Count error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to count subjects: database error")
		return
	}

	response := map[string]interface{}{
		"subjects": subjects,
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

// ListSubjectsByDepartment retrieves subjects by department with pagination
func (h *SubjectHandler) ListSubjectsByDepartment(w http.ResponseWriter, r *http.Request) {
	departmentIDStr := chi.URLParam(r, "department_id")
	departmentID, err := uuid.Parse(departmentIDStr)
	if err != nil {
		log.Printf("List subjects by department failed - Invalid department ID format: %s", departmentIDStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID: must be a valid UUID")
		return
	}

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
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid limit: must be a positive integer between 1 and 100")
		return
	}

	offset, err := strconv.ParseInt(offsetStr, 10, 32)
	if err != nil || offset < 0 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid offset: must be a non-negative integer")
		return
	}

	params := db.ListSubjectsByDepartmentParams{
		Column1: departmentID,
		Limit:   int32(limit),
		Offset:  int32(offset),
	}

	subjects, err := h.store.ListSubjectsByDepartment(r.Context(), params)
	if err != nil {
		log.Printf("List subjects by department failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve subjects: database error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"department_id": departmentID,
		"subjects":      subjects,
	})
}

// ListSubjectsByYear retrieves subjects by year with pagination
func (h *SubjectHandler) ListSubjectsByYear(w http.ResponseWriter, r *http.Request) {
	yearStr := chi.URLParam(r, "year")
	year, err := strconv.ParseInt(yearStr, 10, 32)
	if err != nil || year <= 0 || year > 4 {
		log.Printf("List subjects by year failed - Invalid year: %s", yearStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid year: must be between 1 and 4")
		return
	}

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
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid limit: must be a positive integer between 1 and 100")
		return
	}

	offset, err := strconv.ParseInt(offsetStr, 10, 32)
	if err != nil || offset < 0 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid offset: must be a non-negative integer")
		return
	}

	params := db.ListSubjectsByYearParams{
		Year:   int32(year),
		Limit:  int32(limit),
		Offset: int32(offset),
	}

	subjects, err := h.store.ListSubjectsByYear(r.Context(), params)
	if err != nil {
		log.Printf("List subjects by year failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve subjects: database error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"year":     year,
		"subjects": subjects,
	})
}

// UpdateSubject updates an existing subject
func (h *SubjectHandler) UpdateSubject(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := auth.ParseIDFromURL(idStr)
	if err != nil {
		log.Printf("Update subject failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid subject ID: must be a valid UUID")
		return
	}

	var req UpdateSubjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Update subject failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate input (same as create)
	if strings.TrimSpace(req.Code) == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject code is required and cannot be empty")
		return
	}

	if len(req.Code) > 20 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject code must be 20 characters or less")
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject name is required and cannot be empty")
		return
	}

	if len(req.Name) > 100 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Subject name must be 100 characters or less")
		return
	}

	if req.DepartmentID == "" {
		log.Printf("Subject update failed - Empty department ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Department ID is required")
		return
	}

	departmentID, err := uuid.Parse(req.DepartmentID)
	if err != nil {
		log.Printf("Subject update failed - Invalid department ID format: %s", req.DepartmentID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID: must be a valid UUID")
		return
	}

	if req.Year <= 0 || req.Year > 4 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Year must be between 1 and 4")
		return
	}

	// Check if subject exists
	existing, err := h.store.GetSubject(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Update subject failed - Subject not found: ID %s", id.String())
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Subject with ID %s not found", id.String()))
		} else {
			log.Printf("Update subject failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check subject existence: database error")
		}
		return
	}

	if existing.IsDeleted {
		log.Printf("Update subject failed - Subject already deleted: ID %s", id.String())
		auth.WriteErrorResponse(w, http.StatusGone, fmt.Sprintf("Subject with ID %s has already been deleted", id.String()))
		return
	}

	params := db.UpdateSubjectParams{
		Column1:  id,
		Name:     strings.TrimSpace(req.Name),
		Code:     strings.TrimSpace(req.Code),
		Column4:  departmentID,
		Year:     int32(req.Year),
		Semester: int32(req.Semester),
		Credits:  int32(req.Credits),
	}

	subject, err := h.store.UpdateSubject(r.Context(), params)
	if err != nil {
		log.Printf("Update subject failed - Database error: %v", err)
		if strings.Contains(err.Error(), "duplicate key") {
			if strings.Contains(err.Error(), "code") {
				auth.WriteErrorResponse(w, http.StatusConflict, "Subject with this code already exists")
			} else {
				auth.WriteErrorResponse(w, http.StatusConflict, "Subject already exists")
			}
		} else if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to update subject: database error")
		}
		return
	}

	log.Printf("Subject updated successfully: %s - %s (ID: %s)", subject.Code, subject.Name, subject.ID.String())
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(subject)
}

// DeleteSubject deletes a subject
func (h *SubjectHandler) DeleteSubject(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := auth.ParseIDFromURL(idStr)
	if err != nil {
		log.Printf("Delete subject failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid subject ID: must be a valid UUID")
		return
	}

	subject, err := h.store.GetSubject(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Delete subject failed - Subject not found: ID %s", id.String())
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Subject with ID %s not found", id.String()))
		} else {
			log.Printf("Delete subject failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check subject existence: database error")
		}
		return
	}

	if subject.IsDeleted {
		log.Printf("Delete subject skipped - Already deleted: ID %s", id.String())
		auth.WriteErrorResponse(w, http.StatusGone, fmt.Sprintf("Subject with ID %s has already been deleted", id.String()))
		return
	}

	if err := h.store.DeleteSubject(r.Context(), id); err != nil {
		log.Printf("Delete subject failed - Database error: %v", err)
		if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Cannot delete subject: it has associated faculty assignments or periods. Remove them first.")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to delete subject: database error")
		}
		return
	}

	log.Printf("Subject soft deleted successfully: %s - %s (ID: %s)", subject.Code, subject.Name, id.String())
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Subject deleted successfully",
	})
}
