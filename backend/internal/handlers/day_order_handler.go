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
	"github.com/jackc/pgx/v5/pgtype"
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
	OrderNumber int32  `json:"order_number"`
	Name        string `json:"name,omitempty"` // Optional descriptive name
}

type UpdateDayOrderRequest struct {
	OrderNumber int32  `json:"order_number"`
	Name        string `json:"name,omitempty"` // Optional descriptive name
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
	if req.OrderNumber <= 0 {
		log.Printf("Day order creation failed - Invalid order number: %d", req.OrderNumber)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Day order order number must be a positive integer")
		return
	}

	// Check if day order with this order number already exists
	existingDayOrder, err := h.repo.GetQueries().GetDayOrderByOrderNumber(r.Context(), req.OrderNumber)
	if err == nil {
		log.Printf("Day order creation failed - Day order already exists: %d (ID: %d)", req.OrderNumber, existingDayOrder.ID)
		auth.WriteErrorResponse(w, http.StatusConflict, fmt.Sprintf("Day order with order number %d already exists", req.OrderNumber))
		return
	} else if err != pgx.ErrNoRows {
		log.Printf("Day order creation failed - Database error checking existing day order: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check existing day orders")
		return
	}

	dayOrder, err := h.repo.GetQueries().CreateDayOrder(r.Context(), db.CreateDayOrderParams{
		OrderNumber: req.OrderNumber,
		Name:        pgtype.Text{String: req.Name, Valid: req.Name != ""},
	})
	if err != nil {
		log.Printf("Day order creation failed - Database error: %v", err)
		if strings.Contains(err.Error(), "duplicate key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Day order with this order number already exists")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create day order: database error")
		}
		return
	}

	log.Printf("Day order created successfully: %d (ID: %d)", dayOrder.OrderNumber, dayOrder.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dayOrder)
}

// GetDayOrder retrieves a day order by ID
func (h *DayOrderHandler) GetDayOrder(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil || id <= 0 {
		log.Printf("Get day order failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid day order ID: must be a positive integer")
		return
	}

	dayOrder, err := h.repo.GetQueries().GetDayOrder(r.Context(), int32(id))
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Get day order failed - Day order not found: ID %d", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Day order with ID %d not found", id))
		} else {
			log.Printf("Get day order failed - Database error: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve day order: database error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dayOrder)
}

// ListDayOrders retrieves all day orders
func (h *DayOrderHandler) ListDayOrders(w http.ResponseWriter, r *http.Request) {
	dayOrders, err := h.repo.GetQueries().ListDayOrders(r.Context())
	if err != nil {
		log.Printf("List day orders failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve day orders: database error")
		return
	}

	// Get total count for pagination info
	totalCount, err := h.repo.GetQueries().CountDayOrders(r.Context())
	if err != nil {
		log.Printf("List day orders failed - Count error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to count day orders: database error")
		return
	}

	response := map[string]interface{}{
		"day_orders": dayOrders,
		"pagination": map[string]interface{}{
			"total_count": totalCount,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// UpdateDayOrder updates an existing day order
func (h *DayOrderHandler) UpdateDayOrder(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil || id <= 0 {
		log.Printf("Update day order failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid day order ID: must be a positive integer")
		return
	}

	var req UpdateDayOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Update day order failed - Invalid JSON: %v", err)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body: JSON parsing failed")
		return
	}

	// Validate input
	if req.OrderNumber <= 0 {
		log.Printf("Update day order failed - Invalid order number: %d for ID %d", req.OrderNumber, id)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Day order order number must be a positive integer")
		return
	}

	// Check if day order exists
	_, err = h.repo.GetQueries().GetDayOrder(r.Context(), int32(id))
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Update day order failed - Day order not found: ID %d", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Day order with ID %d not found", id))
		} else {
			log.Printf("Update day order failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check day order existence: database error")
		}
		return
	}

	// Check if another day order with the same order number exists
	existingDayOrder, err := h.repo.GetQueries().GetDayOrderByOrderNumber(r.Context(), req.OrderNumber)
	if err == nil && existingDayOrder.ID != int32(id) {
		log.Printf("Update day order failed - Order number conflict: %d already exists (ID: %d)", req.OrderNumber, existingDayOrder.ID)
		auth.WriteErrorResponse(w, http.StatusConflict, fmt.Sprintf("Another day order with order number %d already exists", req.OrderNumber))
		return
	} else if err != nil && err != pgx.ErrNoRows {
		log.Printf("Update day order failed - Database error checking order number conflict: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check day order order number uniqueness")
		return
	}

	params := db.UpdateDayOrderParams{
		ID:          int32(id),
		OrderNumber: req.OrderNumber,
		Name:        pgtype.Text{String: req.Name, Valid: req.Name != ""},
	}

	dayOrder, err := h.repo.GetQueries().UpdateDayOrder(r.Context(), params)
	if err != nil {
		log.Printf("Update day order failed - Database error: %v", err)
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to update day order: database error")
		return
	}

	log.Printf("Day order updated successfully: %d (ID: %d)", dayOrder.OrderNumber, dayOrder.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dayOrder)
}

// DeleteDayOrder deletes a day order
func (h *DayOrderHandler) DeleteDayOrder(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil || id <= 0 {
		log.Printf("Delete day order failed - Invalid ID format: %s", idStr)
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid day order ID: must be a positive integer")
		return
	}

	// Check if day order exists
	dayOrder, err := h.repo.GetQueries().GetDayOrder(r.Context(), int32(id))
	if err != nil {
		if err == pgx.ErrNoRows {
			log.Printf("Delete day order failed - Day order not found: ID %d", id)
			auth.WriteErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Day order with ID %d not found", id))
		} else {
			log.Printf("Delete day order failed - Database error checking existence: %v", err)
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to check day order existence: database error")
		}
		return
	}

	err = h.repo.GetQueries().DeleteDayOrder(r.Context(), int32(id))
	if err != nil {
		log.Printf("Delete day order failed - Database error: %v", err)
		if strings.Contains(err.Error(), "foreign key") {
			auth.WriteErrorResponse(w, http.StatusConflict, "Cannot delete day order: it has associated periods. Delete them first.")
		} else {
			auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to delete day order: database error")
		}
		return
	}

	log.Printf("Day order deleted successfully: %s (ID: %d)", dayOrder.Name, id)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": fmt.Sprintf("Day order '%s' deleted successfully", dayOrder.Name),
	})
}
