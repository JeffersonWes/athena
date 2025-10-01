package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/repository"
)

type NotificationHandler struct {
	repo *repository.Repository
}

func NewNotificationHandler(repo *repository.Repository) *NotificationHandler {
	return &NotificationHandler{repo: repo}
}

type CreateNotificationRequest struct {
	UserID   string                 `json:"user_id"`
	Title    string                 `json:"title"`
	Message  string                 `json:"message"`
	Type     string                 `json:"type"`
	Priority string                 `json:"priority"`
	Data     map[string]interface{} `json:"data,omitempty"`
}

type NotificationResponse struct {
	ID         string                 `json:"id"`
	UserID     string                 `json:"user_id"`
	Title      string                 `json:"title"`
	Message    string                 `json:"message"`
	Type       string                 `json:"type"`
	Priority   string                 `json:"priority"`
	IsRead     bool                   `json:"is_read"`
	IsArchived bool                   `json:"is_archived"`
	Data       map[string]interface{} `json:"data,omitempty"`
	CreatedAt  string                 `json:"created_at"`
	UpdatedAt  string                 `json:"updated_at"`
	ReadAt     *string                `json:"read_at,omitempty"`
	ArchivedAt *string                `json:"archived_at,omitempty"`
}

type NotificationStatsResponse struct {
	Total              int64 `json:"total"`
	Unread             int64 `json:"unread"`
	Archived           int64 `json:"archived"`
	SubstitutionCount  int64 `json:"substitution_count"`
	RequestCount       int64 `json:"request_count"`
	HighPriority       int64 `json:"high_priority"`
	UrgentPriority     int64 `json:"urgent_priority"`
}

type BulkOperationRequest struct {
	NotificationIDs []string `json:"notification_ids"`
}

type DeviceRegistrationRequest struct {
	DeviceToken string `json:"device_token"`
	Platform    string `json:"platform"`
	DeviceID    string `json:"device_id"`
}

func (h *NotificationHandler) CreateNotification(w http.ResponseWriter, r *http.Request) {
	var req CreateNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate required fields
	if req.UserID == "" || req.Title == "" || req.Message == "" {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "user_id, title, and message are required")
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid user_id format")
		return
	}

	// Set defaults
	if req.Type == "" {
		req.Type = "info"
	}
	if req.Priority == "" {
		req.Priority = "normal"
	}

	// Convert data to JSON
	var dataJSON []byte
	if req.Data != nil {
		dataJSON, err = json.Marshal(req.Data)
		if err != nil {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid data format")
			return
		}
	}

	notification, err := h.repo.GetQueries().CreateNotification(r.Context(), db.CreateNotificationParams{
		UserID:   userID,
		Title:    req.Title,
		Message:  req.Message,
		Type:     req.Type,
		Priority: req.Priority,
		Data:     dataJSON,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to create notification")
		return
	}

	response := h.convertToResponse(notification)
	auth.WriteJSONResponse(w, http.StatusCreated, response)
}

func (h *NotificationHandler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Parse query parameters
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	typeFilter := r.URL.Query().Get("type")
	priorityFilter := r.URL.Query().Get("priority")
	isReadStr := r.URL.Query().Get("is_read")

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

	var notifications []db.Notification
	
	if typeFilter != "" {
		notifications, err = h.repo.GetQueries().GetNotificationsByType(r.Context(), db.GetNotificationsByTypeParams{
			UserID: userID,
			Type:   typeFilter,
			Limit:  limit,
			Offset: offset,
		})
	} else if priorityFilter != "" {
		notifications, err = h.repo.GetQueries().GetNotificationsByPriority(r.Context(), db.GetNotificationsByPriorityParams{
			UserID:   userID,
			Priority: priorityFilter,
			Limit:    limit,
			Offset:   offset,
		})
	} else if isReadStr == "false" {
		notifications, err = h.repo.GetQueries().GetUnreadNotifications(r.Context(), userID)
	} else {
		notifications, err = h.repo.GetQueries().GetNotificationsByUser(r.Context(), db.GetNotificationsByUserParams{
			UserID: userID,
			Limit:  limit,
			Offset: offset,
		})
	}

	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to fetch notifications")
		return
	}

	response := make([]NotificationResponse, len(notifications))
	for i, notification := range notifications {
		response[i] = h.convertToResponse(notification)
	}

	auth.WriteJSONResponse(w, http.StatusOK, response)
}

func (h *NotificationHandler) GetUnreadNotifications(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	notifications, err := h.repo.GetQueries().GetUnreadNotifications(r.Context(), userID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to fetch unread notifications")
		return
	}

	response := make([]NotificationResponse, len(notifications))
	for i, notification := range notifications {
		response[i] = h.convertToResponse(notification)
	}

	auth.WriteJSONResponse(w, http.StatusOK, response)
}

func (h *NotificationHandler) GetNotificationCounts(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	stats, err := h.repo.GetQueries().GetNotificationStats(r.Context(), userID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to fetch notification counts")
		return
	}

	response := map[string]int64{
		"total":              stats.Total,
		"unread":             stats.Unread,
		"archived":           stats.Archived,
		"substitution_count": stats.SubstitutionCount,
		"request_count":      stats.RequestCount,
		"high_priority":      stats.HighPriority,
		"urgent_priority":    stats.UrgentPriority,
	}

	auth.WriteJSONResponse(w, http.StatusOK, response)
}

func (h *NotificationHandler) GetNotificationById(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid notification ID")
		return
	}

	notification, err := h.repo.GetQueries().GetNotification(r.Context(), id)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "Notification not found")
		return
	}

	// Check if user owns this notification
	if notification.UserID != userID {
		auth.WriteErrorResponse(w, http.StatusForbidden, "Access denied")
		return
	}

	response := h.convertToResponse(notification)
	auth.WriteJSONResponse(w, http.StatusOK, response)
}

func (h *NotificationHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid notification ID")
		return
	}

	notification, err := h.repo.GetQueries().MarkNotificationAsRead(r.Context(), db.MarkNotificationAsReadParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "Notification not found")
		return
	}

	response := h.convertToResponse(notification)
	auth.WriteJSONResponse(w, http.StatusOK, response)
}

func (h *NotificationHandler) MarkAsUnread(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid notification ID")
		return
	}

	notification, err := h.repo.GetQueries().MarkNotificationAsUnread(r.Context(), db.MarkNotificationAsUnreadParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "Notification not found")
		return
	}

	response := h.convertToResponse(notification)
	auth.WriteJSONResponse(w, http.StatusOK, response)
}

func (h *NotificationHandler) MarkAllAsRead(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	err = h.repo.GetQueries().MarkAllNotificationsAsRead(r.Context(), userID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to mark all notifications as read")
		return
	}

	auth.WriteJSONResponse(w, http.StatusOK, map[string]string{"message": "All notifications marked as read"})
}

func (h *NotificationHandler) ArchiveNotification(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid notification ID")
		return
	}

	notification, err := h.repo.GetQueries().ArchiveNotification(r.Context(), db.ArchiveNotificationParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "Notification not found")
		return
	}

	response := h.convertToResponse(notification)
	auth.WriteJSONResponse(w, http.StatusOK, response)
}

func (h *NotificationHandler) DeleteNotification(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid notification ID")
		return
	}

	err = h.repo.GetQueries().DeleteNotification(r.Context(), db.DeleteNotificationParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "Notification not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *NotificationHandler) BulkMarkAsRead(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var req BulkOperationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if len(req.NotificationIDs) == 0 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "notification_ids is required")
		return
	}

	// Convert string IDs to UUIDs
	uuids := make([]uuid.UUID, len(req.NotificationIDs))
	for i, idStr := range req.NotificationIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid notification ID format")
			return
		}
		uuids[i] = id
	}

	err = h.repo.GetQueries().BulkMarkAsRead(r.Context(), db.BulkMarkAsReadParams{
		Column1: uuids,
		UserID:  userID,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to mark notifications as read")
		return
	}

	auth.WriteJSONResponse(w, http.StatusOK, map[string]interface{}{
		"message": "Notifications marked as read",
		"count":   len(req.NotificationIDs),
	})
}

func (h *NotificationHandler) BulkDeleteNotifications(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.GetUserIDFromContext(r.Context())
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var req BulkOperationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if len(req.NotificationIDs) == 0 {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "notification_ids is required")
		return
	}

	// Convert string IDs to UUIDs
	uuids := make([]uuid.UUID, len(req.NotificationIDs))
	for i, idStr := range req.NotificationIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid notification ID format")
			return
		}
		uuids[i] = id
	}

	err = h.repo.GetQueries().BulkDeleteNotifications(r.Context(), db.BulkDeleteNotificationsParams{
		Column1: uuids,
		UserID:  userID,
	})
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusInternalServerError, "Failed to delete notifications")
		return
	}

	auth.WriteJSONResponse(w, http.StatusOK, map[string]interface{}{
		"message": "Notifications deleted",
		"count":   len(req.NotificationIDs),
	})
}

// Placeholder methods for notification settings and device registration
func (h *NotificationHandler) GetNotificationSettings(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement notification settings
	settings := map[string]interface{}{
		"push_enabled":           true,
		"email_enabled":          true,
		"substitution_alerts":    true,
		"request_alerts":         true,
		"system_alerts":          true,
		"quiet_hours_enabled":    false,
		"quiet_hours_start":      "22:00",
		"quiet_hours_end":        "08:00",
	}
	auth.WriteJSONResponse(w, http.StatusOK, settings)
}

func (h *NotificationHandler) UpdateNotificationSettings(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement notification settings update
	var settings map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	auth.WriteJSONResponse(w, http.StatusOK, settings)
}

func (h *NotificationHandler) RegisterDevice(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement device registration for push notifications
	var req DeviceRegistrationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	auth.WriteJSONResponse(w, http.StatusOK, map[string]string{"message": "Device registered successfully"})
}

func (h *NotificationHandler) UnregisterDevice(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement device unregistration
	var req DeviceRegistrationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *NotificationHandler) convertToResponse(notification db.Notification) NotificationResponse {
	response := NotificationResponse{
		ID:         notification.ID.String(),
		UserID:     notification.UserID.String(),
		Title:      notification.Title,
		Message:    notification.Message,
		Type:       notification.Type,
		Priority:   notification.Priority,
		IsRead:     notification.IsRead,
		IsArchived: notification.IsArchived,
		CreatedAt:  notification.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  notification.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if notification.ReadAt.Valid {
		readAt := notification.ReadAt.Time.Format("2006-01-02T15:04:05Z07:00")
		response.ReadAt = &readAt
	}

	if notification.ArchivedAt.Valid {
		archivedAt := notification.ArchivedAt.Time.Format("2006-01-02T15:04:05Z07:00")
		response.ArchivedAt = &archivedAt
	}

	if len(notification.Data) > 0 {
		var data map[string]interface{}
		if err := json.Unmarshal(notification.Data, &data); err == nil {
			response.Data = data
		}
	}

	return response
}
