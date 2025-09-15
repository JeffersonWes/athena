package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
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
	userIDStr := strconv.FormatInt(claims.UserID, 10)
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
	userIDStr := strconv.FormatInt(claims.UserID, 10)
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
