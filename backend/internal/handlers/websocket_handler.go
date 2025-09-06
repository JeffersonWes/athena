package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/service"
)

type WebSocketHandler struct {
	wsService *service.WebSocketService
}

func NewWebSocketHandler(wsService *service.WebSocketService) *WebSocketHandler {
	return &WebSocketHandler{
		wsService: wsService,
	}
}

// HandleWebSocket handles WebSocket connections
func (h *WebSocketHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Handle WebSocket connection
	h.wsService.HandleWebSocket(w, r, claims.UserID)
}

// GetStats returns WebSocket connection statistics
func (h *WebSocketHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	// Only allow admins to view stats
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok || claims.Role != "admin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	stats := map[string]interface{}{
		"connected_users":    h.wsService.GetConnectedUsers(),
		"connection_count":   h.wsService.GetConnectionCount(),
		"total_users_online": len(h.wsService.GetConnectedUsers()),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	// Use json.NewEncoder to encode the response
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}
