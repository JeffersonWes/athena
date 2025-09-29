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

type SectionHandler struct {
	repo *repository.Repository
}

func NewSectionHandler(repo *repository.Repository) *SectionHandler {
	return &SectionHandler{repo: repo}
}

type CreateSectionRequest struct {
	DepartmentID string `json:"department_id"`
	Name         string `json:"name"`
	Year         int32  `json:"year"`
}

type UpdateSectionRequest struct {
	DepartmentID string `json:"department_id"`
	Name         string `json:"name"`
	Year         int32  `json:"year"`
}

// CreateSection creates a new section
func (h *SectionHandler) CreateSection(w http.ResponseWriter, r *http.Request) {
	var req CreateSectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Section creation failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate input
	if strings.TrimSpace(req.Name) == "" {
		log.Printf("Section creation failed - Empty name provided")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Section name is required and cannot be empty")
		return
	}

	if len(req.Name) > 50 {
		log.Printf("Section creation failed - Name too long: %s", req.Name)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Section name must be 50 characters or less")
		return
	}

	if req.DepartmentID == "" {
		log.Printf("Section creation failed - Empty department ID")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Department ID is required")
		return
	}

	departmentID, err := uuid.Parse(req.DepartmentID)
	if err != nil {
		log.Printf("Section creation failed - Invalid department ID format: %s", req.DepartmentID)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID: must be a valid UUID")
		return
	}

	if req.Year <= 0 {
		log.Printf("Section creation failed - Invalid year: %d", req.Year)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Year is required and must be positive")
		return
	}

	// Check if department exists
	department, err := h.repo.GetQueries().GetDepartment(r.Context(), departmentID)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Section creation failed - Department not found: ID %s", departmentID)
			auth.WriteErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Department with ID %s does not exist", departmentID))
		} else {
			log.Printf("Section creation failed - Database error checking department: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to validate department: database error")
		}
		return
	}

	params := db.CreateSectionParams{
		Column1: departmentID,
		Name:    req.Name,
		Year:    req.Year,
	}

	section, err := h.repo.GetQueries().CreateSection(r.Context(), params)
	if err != nil {
		log.Printf("Section creation failed - Database error: %v", err)
		if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department_id: department does not exist")
		} else if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Section with this name already exists in the department for this year")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create section: database error")
		}
		return
	}

	log.Printf("Section created successfully: %s in %s (ID: %d)", section.Name, department.Name, section.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(section)
}

// GetSection retrieves a section by ID
func (h *SectionHandler) GetSection(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := auth.ParseIDFromURL(idStr)
	if err != nil {
		log.Printf("Get section failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section ID: must be a positive integer")
		return
	}

	section, err := h.repo.GetQueries().GetSection(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Get section failed - Section not found: ID %d", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Section with ID %d not found", id))
		} else {
			log.Printf("Get section failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve section: database error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(section)
}

// ListSections retrieves sections with pagination and optional filters
func (h *SectionHandler) ListSections(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limitStr = "10"
	}
	offsetStr := r.URL.Query().Get("offset")
	if offsetStr == "" {
		offsetStr = "0"
	}
	departmentIDStr := r.URL.Query().Get("department_id")
	yearStr := r.URL.Query().Get("year")

	limit, err := strconv.ParseInt(limitStr, 10, 32)
	if err != nil || limit <= 0 || limit > 100 {
		log.Printf("List sections failed - Invalid limit: %s", limitStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid limit: must be a positive integer between 1 and 100")
		return
	}

	offset, err := strconv.ParseInt(offsetStr, 10, 32)
	if err != nil || offset < 0 {
		log.Printf("List sections failed - Invalid offset: %s", offsetStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid offset: must be a non-negative integer")
		return
	}

	// Handle filtering by department
	if departmentIDStr != "" {
		departmentID, err := uuid.Parse(departmentIDStr)
		if err != nil {
			log.Printf("List sections failed - Invalid department_id format: %s", departmentIDStr)
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department_id: must be a valid UUID")
			return
		}

		// Check if department exists
		_, err = h.repo.GetQueries().GetDepartment(r.Context(), departmentID)
		if err != nil {
			if err == pgx.ErrNoRows {
				log.Printf("List sections failed - Department not found: ID %s", departmentID)
				auth.WriteErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Department with ID %s does not exist", departmentID))
			} else {
				log.Printf("List sections failed - Database error checking department: %v", err)
				auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to validate department: database error")
			}
			return
		}

		params := db.ListSectionsByDepartmentParams{
			Column1: departmentID,
			Limit:   int32(limit),
			Offset:  int32(offset),
		}

		sections, err := h.repo.GetQueries().ListSectionsByDepartment(r.Context(), params)
		if err != nil {
			log.Printf("List sections by department failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve sections: database error")
			return
		}

		response := map[string]interface{}{
			"sections": sections,
			"pagination": map[string]interface{}{
				"limit":         limit,
				"offset":        offset,
				"department_id": departmentID,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Handle filtering by year
	if yearStr != "" {
		year, err := strconv.ParseInt(yearStr, 10, 32)
		if err != nil || year < 2000 || year > 2100 {
			log.Printf("List sections failed - Invalid year: %s", yearStr)
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid year: must be between 2000 and 2100")
			return
		}

		params := db.ListSectionsByYearParams{
			Year:   int32(year),
			Limit:  int32(limit),
			Offset: int32(offset),
		}

		sections, err := h.repo.GetQueries().ListSectionsByYear(r.Context(), params)
		if err != nil {
			log.Printf("List sections by year failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve sections: database error")
			return
		}

		response := map[string]interface{}{
			"sections": sections,
			"pagination": map[string]interface{}{
				"limit":  limit,
				"offset": offset,
				"year":   year,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Default: list all sections
	params := db.ListSectionsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	}

	sections, err := h.repo.GetQueries().ListSections(r.Context(), params)
	if err != nil {
		log.Printf("List sections failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve sections: database error")
		return
	}

	// Get total count for pagination info
	totalCount, err := h.repo.GetQueries().CountSections(r.Context())
	if err != nil {
		log.Printf("List sections failed - Count error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to count sections: database error")
		return
	}

	response := map[string]interface{}{
		"sections": sections,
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

// UpdateSection updates an existing section
func (h *SectionHandler) UpdateSection(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := auth.ParseIDFromURL(idStr)
	if err != nil {
		log.Printf("Update section failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section ID: must be a positive integer")
		return
	}

	var req UpdateSectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Update section failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate input
	if strings.TrimSpace(req.Name) == "" {
		log.Printf("Update section failed - Empty name provided for ID %d", id)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Section name is required and cannot be empty")
		return
	}

	if len(req.Name) > 50 {
		log.Printf("Update section failed - Name too long: %d characters for ID %d", len(req.Name), id)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Section name must be 50 characters or less")
		return
	}

	if req.DepartmentID == "" {
		log.Printf("Update section failed - Empty department ID for ID %s", id)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Department ID is required")
		return
	}

	departmentID, err := uuid.Parse(req.DepartmentID)
	if err != nil {
		log.Printf("Update section failed - Invalid department ID format: %s for ID %s", req.DepartmentID, id)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID: must be a valid UUID")
		return
	}

	if req.Year < 2000 || req.Year > 2100 {
		log.Printf("Update section failed - Invalid year: %d for ID %s", req.Year, id)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Year must be between 2000 and 2100")
		return
	}

	// Check if section exists
	_, err = h.repo.GetQueries().GetSection(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Update section failed - Section not found: ID %s", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Section with ID %s not found", id))
		} else {
			log.Printf("Update section failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check section existence: database error")
		}
		return
	}

	// Check if department exists
	department, err := h.repo.GetQueries().GetDepartment(r.Context(), departmentID)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Update section failed - Department not found: ID %s", departmentID)
			auth.WriteErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Department with ID %s does not exist", departmentID))
		} else {
			log.Printf("Update section failed - Database error checking department: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to validate department: database error")
		}
		return
	}

	params := db.UpdateSectionParams{
		Column1: id,
		Column2: departmentID,
		Name:    req.Name,
		Year:    req.Year,
	}

	section, err := h.repo.GetQueries().UpdateSection(r.Context(), params)
	if err != nil {
		log.Printf("Update section failed - Database error: %v", err)
		if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department_id: department does not exist")
		} else if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Section with this name already exists in the department for this year")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to update section: database error")
		}
		return
	}

	log.Printf("Section updated successfully: %s in %s (ID: %d)", section.Name, department.Name, section.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(section)
}

// DeleteSection deletes a section
func (h *SectionHandler) DeleteSection(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := auth.ParseIDFromURL(idStr)
	if err != nil {
		log.Printf("Delete section failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid section ID: must be a positive integer")
		return
	}

	section, err := h.repo.GetQueries().GetSection(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Delete section failed - Section not found: ID %d", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Section with ID %d not found", id))
		} else {
			log.Printf("Delete section failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check section existence: database error")
		}
		return
	}

	if section.IsDeleted {
		log.Printf("Delete section skipped - Already deleted: ID %d", id)
		auth.WriteErrorResponse(w, http.StatusGone, fmt.Sprintf("Section with ID %d has already been deleted", id))
		return
	}

	if err := h.repo.GetQueries().DeleteSection(r.Context(), id); err != nil {
		log.Printf("Delete section failed - Database error: %v", err)
		if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Cannot delete section: it has associated users or other records. Delete them first.")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to delete section: database error")
		}
		return
	}

	log.Printf("Section soft deleted successfully: %s (ID: %d)", section.Name, id)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": fmt.Sprintf("Section '%s' deleted successfully", section.Name),
	})
}

// ListSectionsPublic retrieves sections for public use (registration)
func (h *SectionHandler) ListSectionsPublic(w http.ResponseWriter, r *http.Request) {
	// Get query parameters for filtering
	departmentIDStr := r.URL.Query().Get("department_id")
	yearStr := r.URL.Query().Get("year")

	params := db.ListSectionsParams{
		Limit:  100, // Get all sections for dropdown
		Offset: 0,
	}

	var sections []db.Section
	var err error

	// If both department and year are provided, filter by department first then filter by year
	if departmentIDStr != "" && yearStr != "" {
		departmentID, parseErr := uuid.Parse(departmentIDStr)
		if parseErr != nil {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID format")
			return
		}

		year, parseErr := strconv.ParseInt(yearStr, 10, 32)
		if parseErr != nil || year < 1 || year > 4 {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid year: must be between 1 and 4")
			return
		}

		// Get sections by department first
		filterParams := db.ListSectionsByDepartmentParams{
			Column1: departmentID,
			Limit:   100,
			Offset:  0,
		}

		allSections, err := h.repo.GetQueries().ListSectionsByDepartment(r.Context(), filterParams)
		if err != nil {
			log.Printf("List sections public failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve sections")
			return
		}

		// Filter by year
		for _, section := range allSections {
			if section.Year == int32(year) {
				sections = append(sections, section)
			}
		}
	} else if departmentIDStr != "" {
		// Filter by department only
		departmentID, parseErr := uuid.Parse(departmentIDStr)
		if parseErr != nil {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid department ID format")
			return
		}

		filterParams := db.ListSectionsByDepartmentParams{
			Column1: departmentID,
			Limit:   100,
			Offset:  0,
		}

		sections, err = h.repo.GetQueries().ListSectionsByDepartment(r.Context(), filterParams)
	} else if yearStr != "" {
		// Filter by year only
		year, parseErr := strconv.ParseInt(yearStr, 10, 32)
		if parseErr != nil || year < 1 || year > 4 {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid year: must be between 1 and 4")
			return
		}

		filterParams := db.ListSectionsByYearParams{
			Year:   int32(year),
			Limit:  100,
			Offset: 0,
		}

		sections, err = h.repo.GetQueries().ListSectionsByYear(r.Context(), filterParams)
	} else {
		// Get all sections
		sections, err = h.repo.GetQueries().ListSections(r.Context(), params)
	}

	if err != nil {
		log.Printf("List sections public failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve sections")
		return
	}

	// Return simplified response for public use
	response := map[string]interface{}{
		"sections": sections,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
