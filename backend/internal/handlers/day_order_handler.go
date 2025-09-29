package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/repository"
)

type DayOrderHandler struct {
	repo *repository.Repository
}

func NewDayOrderHandler(repo *repository.Repository) *DayOrderHandler {
	return &DayOrderHandler{repo: repo}
}

type CreateDayOrderRequest struct {
	Name string `json:"name" validate:"required"` // Day order name (e.g., "Monday", "Tuesday")
}

type UpdateDayOrderRequest struct {
	Name string `json:"name" validate:"required"` // Day order name
}

// CreateDayOrder creates a new day order
func (h *DayOrderHandler) CreateDayOrder(w http.ResponseWriter, r *http.Request) {
	var req CreateDayOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Day order creation failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate input
	if strings.TrimSpace(req.Name) == "" {
		log.Printf("Day order creation failed - Empty name")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Day order name is required")
		return
	}

	// Check if day order with this name already exists
	existingDayOrder, err := h.repo.GetQueries().GetDayOrderByName(r.Context(), req.Name)
	if err == nil {
		log.Printf("Day order creation failed - Day order already exists: %s (ID: %s)", req.Name, existingDayOrder.ID)
		auth.WriteErrorResponse(w, http.StatusConflict, fmt.Sprintf("Day order with name '%s' already exists", req.Name))
		return
	} else if err != pgx.ErrNoRows {
		log.Printf("Day order creation failed - Database error checking existing day order: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check existing day orders")
		return
	}

	dayOrder, err := h.repo.GetQueries().CreateDayOrder(r.Context(), req.Name)
	if err != nil {
		log.Printf("Day order creation failed - Database error: %v", err)
		if strings.Contains(err.Error(), "duplicate key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Day order with this name already exists")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create day order: database error")
		}
		return
	}

	log.Printf("Day order created successfully: %s (ID: %s)", dayOrder.Name, dayOrder.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dayOrder)
}

// GetDayOrder retrieves a day order by ID
func (h *DayOrderHandler) GetDayOrder(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Printf("Get day order failed - Invalid UUID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid day order ID: must be a valid UUID")
		return
	}

	dayOrder, err := h.repo.GetQueries().GetDayOrder(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Get day order failed - Day order not found: ID %s", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Day order with ID %s not found", id))
		} else {
			log.Printf("Get day order failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve day order: database error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dayOrder)
}

// ListDayOrders retrieves all day orders with pagination
func (h *DayOrderHandler) ListDayOrders(w http.ResponseWriter, r *http.Request) {
	// Simple pagination - could be enhanced with query parameters
	params := db.ListDayOrdersParams{
		Limit:  100, // Default limit
		Offset: 0,   // Default offset
	}

	dayOrders, err := h.repo.GetQueries().ListDayOrders(r.Context(), params)
	if err != nil {
		log.Printf("List day orders failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve day orders: database error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dayOrders)
}

// UpdateDayOrder updates an existing day order
func (h *DayOrderHandler) UpdateDayOrder(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Printf("Update day order failed - Invalid UUID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid day order ID: must be a valid UUID")
		return
	}

	var req UpdateDayOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Update day order failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate input
	if strings.TrimSpace(req.Name) == "" {
		log.Printf("Update day order failed - Empty name")
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Day order name is required")
		return
	}

	// Check if the day order exists
	_, err = h.repo.GetQueries().GetDayOrder(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Update day order failed - Day order not found: ID %s", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Day order with ID %s not found", id))
		} else {
			log.Printf("Update day order failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve day order: database error")
		}
		return
	}

	// Check if another day order with this name already exists
	existingDayOrder, err := h.repo.GetQueries().GetDayOrderByName(r.Context(), req.Name)
	if err == nil && existingDayOrder.ID != id {
		log.Printf("Update day order failed - Day order name already exists: %s (ID: %s)", req.Name, existingDayOrder.ID)
		auth.WriteErrorResponse(w, http.StatusConflict, fmt.Sprintf("Day order with name '%s' already exists", req.Name))
		return
	} else if err != nil && err != pgx.ErrNoRows {
		log.Printf("Update day order failed - Database error checking existing day order: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check existing day orders")
		return
	}

	params := db.UpdateDayOrderParams{
		ID:   id,
		Name: req.Name,
	}

	dayOrder, err := h.repo.GetQueries().UpdateDayOrder(r.Context(), params)
	if err != nil {
		log.Printf("Update day order failed - Database error: %v", err)
		if strings.Contains(err.Error(), "duplicate key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Day order with this name already exists")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to update day order: database error")
		}
		return
	}

	log.Printf("Day order updated successfully: %s (ID: %s)", dayOrder.Name, dayOrder.ID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dayOrder)
}

// DeleteDayOrder deletes a day order by ID
func (h *DayOrderHandler) DeleteDayOrder(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Printf("Delete day order failed - Invalid UUID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid day order ID: must be a valid UUID")
		return
	}

	dayOrder, err := h.repo.GetQueries().GetDayOrder(r.Context(), id)
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Delete day order failed - Day order not found: ID %s", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Day order with ID %s not found", id))
		} else {
			log.Printf("Delete day order failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve day order: database error")
		}
		return
	}

	if dayOrder.IsDeleted {
		log.Printf("Delete day order skipped - Already deleted: ID %s", id)
		auth.WriteErrorResponse(w, http.StatusGone, fmt.Sprintf("Day order with ID %s has been deleted", id))
		return
	}

	err = h.repo.GetQueries().DeleteDayOrder(r.Context(), id)
	if err != nil {
		log.Printf("Delete day order failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to delete day order: database error")
		return
	}

	log.Printf("Day order soft deleted successfully: ID %s", id)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": fmt.Sprintf("Day order '%s' deleted successfully", dayOrder.Name)})
}
