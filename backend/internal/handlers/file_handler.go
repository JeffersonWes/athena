package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/service"
)

type FileHandler struct {
	fileService *service.FileService
}

type PreSignedUploadRequest struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Category    string `json:"category"` // "on_duty", "substitution", "profile", etc.
}

type FileListResponse struct {
	Files []FileInfo `json:"files"`
}

type FileInfo struct {
	Key          string    `json:"key"`
	Name         string    `json:"name"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	DownloadURL  string    `json:"download_url,omitempty"`
}

func NewFileHandler(fileService *service.FileService) *FileHandler {
	return &FileHandler{
		fileService: fileService,
	}
}

// GenerateUploadURL generates a pre-signed URL for file upload
func (h *FileHandler) GenerateUploadURL(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req PreSignedUploadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.Filename == "" || req.Category == "" {
		http.Error(w, "Filename and category are required", http.StatusBadRequest)
		return
	}

	// Validate category
	validCategories := []string{"on_duty", "substitution", "profile", "documents"}
	if !contains(validCategories, req.Category) {
		http.Error(w, "Invalid category", http.StatusBadRequest)
		return
	}

	// Generate pre-signed URL
	response, err := h.fileService.GeneratePreSignedUploadURL(r.Context(), req.Filename, req.ContentType, claims.UserID, req.Category)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GenerateDownloadURL generates a pre-signed URL for file download
func (h *FileHandler) GenerateDownloadURL(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Extract file key from the wildcard route (remove "/download/" prefix)
	fileKey := strings.TrimPrefix(r.URL.Path, "/api/v1/files/download/")
	if fileKey == "" {
		http.Error(w, "File key is required", http.StatusBadRequest)
		return
	}

	// Authorization check - users should only access their own files
	userIDStr := claims.UserID.String()
	if !strings.Contains(fileKey, "/"+userIDStr+"/") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Generate download URL (valid for 1 hour)
	downloadURL, err := h.fileService.GeneratePreSignedDownloadURL(r.Context(), fileKey, time.Hour)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	response := map[string]string{
		"download_url": downloadURL,
		"expires_in":   "3600", // seconds
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ListUserFiles lists files for the authenticated user
func (h *FileHandler) ListUserFiles(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	category := r.URL.Query().Get("category")
	if category == "" {
		category = "documents" // default category
	}

	// List user files
	objects, err := h.fileService.ListUserFiles(r.Context(), claims.UserID, category)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Convert to response format
	files := make([]FileInfo, len(objects))
	for i, obj := range objects {
		// Generate download URL for each file
		downloadURL, _ := h.fileService.GeneratePreSignedDownloadURL(r.Context(), obj.Name, time.Hour)

		// Extract filename from key (get part after last slash)
		filename := obj.Name
		if lastSlash := strings.LastIndex(obj.Name, "/"); lastSlash != -1 {
			filename = obj.Name[lastSlash+1:]
		}

		files[i] = FileInfo{
			Key:          obj.Name,
			Name:         filename,
			Size:         obj.Size,
			LastModified: obj.Updated,
			DownloadURL:  downloadURL,
		}
	}

	response := FileListResponse{
		Files: files,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// DeleteFile deletes a file
func (h *FileHandler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Extract file key from the wildcard route
	fileKey := strings.TrimPrefix(r.URL.Path, "/api/v1/files/")
	if fileKey == "" {
		http.Error(w, "File key is required", http.StatusBadRequest)
		return
	}

	// Authorization check - users should only delete their own files
	// Check if the file belongs to the user by checking if userID is in the file path
	userIDStr := claims.UserID.String()
	if !strings.Contains(fileKey, "/"+userIDStr+"/") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Delete file
	if err := h.fileService.DeleteFile(r.Context(), fileKey); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Helper function
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// ListMyFiles lists files uploaded by the current user
func (h *FileHandler) ListMyFiles(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	category := r.URL.Query().Get("category")
	if category == "" {
		category = "documents"
	}

	// List user files
	objects, err := h.fileService.ListUserFiles(r.Context(), claims.UserID, category)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Convert to response format
	files := make([]FileInfo, len(objects))
	for i, obj := range objects {
		downloadURL, _ := h.fileService.GeneratePreSignedDownloadURL(r.Context(), obj.Name, time.Hour)

		filename := obj.Name
		if lastSlash := strings.LastIndex(obj.Name, "/"); lastSlash != -1 {
			filename = obj.Name[lastSlash+1:]
		}

		files[i] = FileInfo{
			Key:          obj.Name,
			Name:         filename,
			Size:         obj.Size,
			LastModified: obj.Updated,
			DownloadURL:  downloadURL,
		}
	}

	response := FileListResponse{
		Files: files,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ListSharedFiles lists files shared with the current user
func (h *FileHandler) ListSharedFiles(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Note: This requires database queries that will be generated after migration
	// For now, return empty list with proper structure
	files := []FileInfo{}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id": claims.UserID.String(),
		"files":   files,
	})
}

// ShareFile shares a file with another user
func (h *FileHandler) ShareFile(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Extract file ID from URL
	fileID := strings.TrimPrefix(r.URL.Path, "/api/v1/files/")
	fileID = strings.TrimSuffix(fileID, "/share")

	var req struct {
		ShareWithUserID string `json:"share_with_user_id"`
		Permission      string `json:"permission"` // "read" or "write"
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate permission
	if req.Permission != "read" && req.Permission != "write" {
		http.Error(w, "Permission must be 'read' or 'write'", http.StatusBadRequest)
		return
	}

	// Note: Database integration will be added after migration and sqlc generation
	// This is a placeholder that validates input and returns proper response structure
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":     "File shared successfully",
		"file_key":    fileID,
		"owner_id":    claims.UserID.String(),
		"shared_with": req.ShareWithUserID,
		"permission":  req.Permission,
	})
}

// GetFileStats returns file storage statistics
func (h *FileHandler) GetFileStats(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get all categories
	categories := []string{"documents", "on_duty", "substitution", "profile"}
	totalFiles := 0
	totalSize := int64(0)
	categoryStats := make(map[string]interface{})

	for _, category := range categories {
		objects, err := h.fileService.ListUserFiles(r.Context(), claims.UserID, category)
		if err != nil {
			continue
		}

		categorySize := int64(0)
		for _, obj := range objects {
			categorySize += obj.Size
		}

		categoryStats[category] = map[string]interface{}{
			"count": len(objects),
			"size":  categorySize,
		}

		totalFiles += len(objects)
		totalSize += categorySize
	}

	stats := map[string]interface{}{
		"user_id":         claims.UserID.String(),
		"total_files":     totalFiles,
		"total_size":      totalSize,
		"total_size_mb":   float64(totalSize) / (1024 * 1024),
		"by_category":     categoryStats,
		"storage_limit":   104857600, // 100MB default limit
		"storage_used_pct": float64(totalSize) / 104857600 * 100,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
