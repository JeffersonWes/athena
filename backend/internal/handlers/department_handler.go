package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/repository"
)

type DepartmentHandler struct {
	repo *repository.Repository
}

func NewDepartmentHandler(repo *repository.Repository) *DepartmentHandler {
	return &DepartmentHandler{repo: repo}
}

type CreateDepartmentRequest struct {
	Name string `json:"name"`
}

type UpdateDepartmentRequest struct {
	Name string `json:"name"`
}

// CreateDepartment creates a new department
func (h *DepartmentHandler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	var req CreateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Department creation failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate input
	if strings.TrimSpace(req.Name) == "" {
		log.Printf("Department creation failed - Empty name provided")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Department name is required and cannot be empty")
		return
	}

	if len(req.Name) > 100 {
		log.Printf("Department creation failed - Name too long: %d characters", len(req.Name))
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Department name must be 100 characters or less")
		return
	}

	// Check if department already exists
	existingDept, err := h.repo.GetQueries().GetDepartmentByName(r.Context(), req.Name)
	if err == nil {
		log.Printf("Department creation failed - Department already exists: %s (ID: %s)", req.Name, existingDept.ID)
		auth.WriteErrorResponse(w, http.StatusConflict, fmt.Sprintf("Department '%s' already exists", req.Name))
		return
	} else if err != pgx.ErrNoRows {
		log.Printf("Department creation failed - Database error checking existing department: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check existing departments")
		return
	}

	department, err := h.repo.GetQueries().CreateDepartment(r.Context(), req.Name)
	if err != nil {
		log.Printf("Department creation failed - Database error: %v", err)
		if strings.Contains(err.Error(), "duplicate key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Department with this name already exists")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create department: database error")
		}
		return
	}

	log.Printf("Department created successfully: %s (ID: %s)", department.Name, department.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(department)
}

// GetDepartment retrieves a department by ID
func (h *DepartmentHandler) GetDepartment(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		http.Error(w, "Invalid department ID", http.StatusBadRequest)
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Printf("Get department failed - Invalid UUID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID: must be a valid UUID")
		return
	}

	department, err := h.repo.GetQueries().GetDepartment(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Get department failed - Department not found: ID %s", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Department with ID %s not found", id))
		} else {
			log.Printf("Get department failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve department: database error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(department)
}

// ListDepartments retrieves departments with pagination
func (h *DepartmentHandler) ListDepartments(w http.ResponseWriter, r *http.Request) {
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
		log.Printf("List departments failed - Invalid limit: %s", limitStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid limit: must be a positive integer between 1 and 100")
		return
	}

	offset, err := strconv.ParseInt(offsetStr, 10, 32)
	if err != nil || offset < 0 {
		log.Printf("List departments failed - Invalid offset: %s", offsetStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid offset: must be a non-negative integer")
		return
	}

	params := db.ListDepartmentsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	}

	departments, err := h.repo.GetQueries().ListDepartments(r.Context(), params)
	if err != nil {
		log.Printf("List departments failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve departments: database error")
		return
	}

	// Get total count for pagination info
	totalCount, err := h.repo.GetQueries().CountDepartments(r.Context())
	if err != nil {
		log.Printf("List departments failed - Count error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to count departments: database error")
		return
	}

	response := map[string]interface{}{
		"departments": departments,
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

// ListDepartmentsPublic retrieves departments for public use (registration)
func (h *DepartmentHandler) ListDepartmentsPublic(w http.ResponseWriter, r *http.Request) {
	params := db.ListDepartmentsParams{
		Limit:  100, // Get all departments for dropdown
		Offset: 0,
	}

	departments, err := h.repo.GetQueries().ListDepartments(r.Context(), params)
	if err != nil {
		log.Printf("List departments public failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve departments")
		return
	}

	// Return simplified response for public use
	response := map[string]interface{}{
		"departments": departments,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// UpdateDepartment updates an existing department
func (h *DepartmentHandler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Printf("Update department failed - Invalid UUID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID: must be a valid UUID")
		return
	}

	var req UpdateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Update department failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate input
	if strings.TrimSpace(req.Name) == "" {
		log.Printf("Update department failed - Empty name provided for ID %s", id)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Department name is required and cannot be empty")
		return
	}

	if len(req.Name) > 100 {
		log.Printf("Update department failed - Name too long: %d characters for ID %s", len(req.Name), id)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Department name must be 100 characters or less")
		return
	}

	// Check if department exists
	_, err = h.repo.GetQueries().GetDepartment(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Update department failed - Department not found: ID %s", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Department with ID %s not found", id))
		} else {
			log.Printf("Update department failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check department existence: database error")
		}
		return
	}

	// Check if another department with the same name exists
	existingDept, err := h.repo.GetQueries().GetDepartmentByName(r.Context(), req.Name)
	if err == nil && existingDept.ID != id {
		log.Printf("Update department failed - Name conflict: %s already exists (ID: %s)", req.Name, existingDept.ID)
		auth.WriteErrorResponse(w, http.StatusConflict, fmt.Sprintf("Another department with name '%s' already exists", req.Name))
		return
	} else if err != nil && err != pgx.ErrNoRows {
		log.Printf("Update department failed - Database error checking name conflict: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check department name uniqueness")
		return
	}

	params := db.UpdateDepartmentParams{
		Column1: id,
		Name:    req.Name,
	}

	department, err := h.repo.GetQueries().UpdateDepartment(r.Context(), params)
	if err != nil {
		log.Printf("Update department failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to update department: database error")
		return
	}

	log.Printf("Department updated successfully: %s (ID: %s)", department.Name, department.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(department)
}

// DeleteDepartment deletes a department
func (h *DepartmentHandler) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Printf("Delete department failed - Invalid UUID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID: must be a valid UUID")
		return
	}

	department, err := h.repo.GetQueries().GetDepartment(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Delete department failed - Department not found: ID %s", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Department with ID %s not found", id))
		} else {
			log.Printf("Delete department failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check department existence: database error")
		}
		return
	}

	if department.IsDeleted {
		log.Printf("Delete department skipped - Already deleted: ID %s", id)
		auth.WriteErrorResponse(w, http.StatusGone, fmt.Sprintf("Department with ID %s has already been deleted", id))
		return
	}

	if err := h.repo.GetQueries().DeleteDepartment(r.Context(), id); err != nil {
		log.Printf("Delete department failed - Database error: %v", err)
		if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Cannot delete department: it has associated sections or users. Delete them first.")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to delete department: database error")
		}
		return
	}

	log.Printf("Department soft deleted successfully: %s (ID: %s)", department.Name, id)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": fmt.Sprintf("Department '%s' deleted successfully", department.Name),
	})
}
