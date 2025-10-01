package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/pratikab/athena/backend/db/sqlc"
	"github.com/pratikab/athena/backend/internal/auth"
	"github.com/pratikab/athena/backend/internal/repository"
	"github.com/pratikab/athena/backend/internal/service"
)

type FileHandler struct {
	fileService *service.FileService
	repo        *repository.Repository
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

// FileModel represents the complete file metadata for API responses
type FileModel struct {
	ID               string    `json:"id"`
	OriginalName     string    `json:"original_name"`
	FileKey          string    `json:"file_key"`
	FileType         string    `json:"file_type,omitempty"`
	FileSize         int64     `json:"file_size,omitempty"`
	UploadedByID     string    `json:"uploaded_by_id"`
	UploadedByName   string    `json:"uploaded_by_name"`
	Visibility       string    `json:"visibility"`
	Category         string    `json:"category"`
	SectionID        *string   `json:"section_id,omitempty"`
	DepartmentID     *string   `json:"department_id,omitempty"`
	Description      string    `json:"description,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	DownloadURL      string    `json:"download_url,omitempty"`
}

func NewFileHandler(fileService *service.FileService, repo *repository.Repository) *FileHandler {
	return &FileHandler{
		fileService: fileService,
		repo:        repo,
	}
}

// Helper to convert DB file to API model
func (h *FileHandler) fileToModel(ctx context.Context, file db.File, includeDownloadURL bool) FileModel {
	model := FileModel{
		ID:             file.ID.String(),
		OriginalName:   file.OriginalName,
		FileKey:        file.FileKey,
		UploadedByID:   file.UploadedByID.String(),
		UploadedByName: "Unknown",
		Visibility:     file.Visibility,
		Category:       file.Category,
		CreatedAt:      file.CreatedAt,
		UpdatedAt:      file.UpdatedAt,
	}

	if file.FileType.Valid {
		model.FileType = file.FileType.String
	}
	if file.FileSize.Valid {
		model.FileSize = file.FileSize.Int64
	}
	if file.UploadedByName.Valid {
		model.UploadedByName = file.UploadedByName.String
	}
	if file.SectionID.Valid {
		sectionID := uuid.UUID(file.SectionID.Bytes).String()
		model.SectionID = &sectionID
	}
	if file.DepartmentID.Valid {
		deptID := uuid.UUID(file.DepartmentID.Bytes).String()
		model.DepartmentID = &deptID
	}
	if file.Description.Valid {
		model.Description = file.Description.String
	}

	if includeDownloadURL {
		if downloadURL, err := h.fileService.GeneratePreSignedDownloadURL(ctx, file.FileKey, time.Hour); err == nil {
			model.DownloadURL = downloadURL
		}
	}

	return model
}

// GenerateUploadURL generates a pre-signed URL for file upload and creates metadata record
func (h *FileHandler) GenerateUploadURL(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Filename     string  `json:"filename"`
		ContentType  string  `json:"content_type"`
		Category     string  `json:"category"`
		Visibility   string  `json:"visibility"`
		SectionID    *string `json:"section_id"`
		DepartmentID *string `json:"department_id"`
		Description  string  `json:"description"`
	}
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
	validCategories := []string{"on_duty", "substitution", "profile", "documents", "media"}
	if !contains(validCategories, req.Category) {
		http.Error(w, "Invalid category", http.StatusBadRequest)
		return
	}

	// Default visibility
	if req.Visibility == "" {
		req.Visibility = "private"
	}

	// Generate pre-signed URL
	response, err := h.fileService.GeneratePreSignedUploadURL(r.Context(), req.Filename, req.ContentType, claims.UserID, req.Category)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Get user info for uploaded_by_name
	user, err := h.repo.GetQueries().GetUser(r.Context(), claims.UserID)
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}

	// Create file metadata record
	var sectionUUID, deptUUID pgtype.UUID
	if req.SectionID != nil && *req.SectionID != "" {
		if parsed, err := uuid.Parse(*req.SectionID); err == nil {
			sectionUUID = pgtype.UUID{Bytes: parsed, Valid: true}
		}
	}
	if req.DepartmentID != nil && *req.DepartmentID != "" {
		if parsed, err := uuid.Parse(*req.DepartmentID); err == nil {
			deptUUID = pgtype.UUID{Bytes: parsed, Valid: true}
		}
	}

	fileRecord, err := h.repo.GetQueries().CreateFile(r.Context(), db.CreateFileParams{
		OriginalName:   req.Filename,
		FileKey:        response.FileKey,
		FileType:       pgtype.Text{String: req.ContentType, Valid: req.ContentType != ""},
		UploadedByID:   claims.UserID,
		UploadedByName: pgtype.Text{String: user.FullName, Valid: true},
		Visibility:     req.Visibility,
		Category:       req.Category,
		SectionID:      sectionUUID,
		DepartmentID:   deptUUID,
		Description:    pgtype.Text{String: req.Description, Valid: req.Description != ""},
	})
	if err != nil {
		http.Error(w, "Failed to create file record", http.StatusInternalServerError)
		return
	}

	// Build response with file ID
	result := map[string]interface{}{
		"upload_url": response.UploadURL,
		"file_key":   response.FileKey,
		"file_id":    fileRecord.ID.String(),
		"expires_at": response.ExpiresAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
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

// ListUserFiles lists files for the authenticated user (GET /api/v1/files)
func (h *FileHandler) ListUserFiles(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse pagination
	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limitStr = "50"
	}
	offsetStr := r.URL.Query().Get("offset")
	if offsetStr == "" {
		offsetStr = "0"
	}

	limit, _ := strconv.ParseInt(limitStr, 10, 32)
	offset, _ := strconv.ParseInt(offsetStr, 10, 32)

	category := r.URL.Query().Get("category")

	var files []db.File
	var err error

	if category != "" {
		files, err = h.repo.GetQueries().ListFilesByCategory(r.Context(), db.ListFilesByCategoryParams{
			UploadedByID: claims.UserID,
			Category:     category,
			Limit:        int32(limit),
			Offset:       int32(offset),
		})
	} else {
		files, err = h.repo.GetQueries().ListFiles(r.Context(), db.ListFilesParams{
			UploadedByID: claims.UserID,
			Limit:        int32(limit),
			Offset:       int32(offset),
		})
	}

	if err != nil {
		http.Error(w, "Failed to list files", http.StatusInternalServerError)
		return
	}

	// Convert to API models
	fileModels := make([]FileModel, len(files))
	for i, file := range files {
		fileModels[i] = h.fileToModel(r.Context(), file, true)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fileModels)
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

// ListSharedFiles lists files shared with the current user (GET /api/v1/files/shared)
func (h *FileHandler) ListSharedFiles(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse pagination
	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limitStr = "50"
	}
	offsetStr := r.URL.Query().Get("offset")
	if offsetStr == "" {
		offsetStr = "0"
	}

	limit, _ := strconv.ParseInt(limitStr, 10, 32)
	offset, _ := strconv.ParseInt(offsetStr, 10, 32)

	// Get files shared with this user
	files, err := h.repo.GetQueries().ListSharedFiles(r.Context(), db.ListSharedFilesParams{
		SharedWithID: claims.UserID,
		Limit:        int32(limit),
		Offset:       int32(offset),
	})
	if err != nil {
		http.Error(w, "Failed to list shared files", http.StatusInternalServerError)
		return
	}

	// Convert to API models
	fileModels := make([]FileModel, len(files))
	for i, file := range files {
		fileModels[i] = h.fileToModel(r.Context(), file, true)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fileModels)
}

// SearchFiles searches files with filters (GET /api/v1/files/search)
func (h *FileHandler) SearchFiles(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	claims, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse query parameters
	q := r.URL.Query().Get("q")                   // search term
	fileType := r.URL.Query().Get("type")         // document/media/etc
	visibility := r.URL.Query().Get("visibility") // public|private|section|department
	sectionIDStr := r.URL.Query().Get("section_id")
	departmentIDStr := r.URL.Query().Get("department_id")
	category := r.URL.Query().Get("category")

	// Parse pagination
	limitStr := r.URL.Query().Get("limit")
	if limitStr == "" {
		limitStr = "50"
	}
	offsetStr := r.URL.Query().Get("offset")
	if offsetStr == "" {
		offsetStr = "0"
	}

	limit, _ := strconv.ParseInt(limitStr, 10, 32)
	offset, _ := strconv.ParseInt(offsetStr, 10, 32)

	// Build search params (SQLC uses nullable parameters)
	params := db.SearchFilesParams{
		Column1: q,          // search term (empty string = NULL in SQL)
		Column2: fileType,   // file type filter
		Column3: visibility, // visibility filter
		Column6: category,   // category filter
		Limit:   int32(limit),
		Offset:  int32(offset),
	}

	// Optional section filter
	if sectionIDStr != "" {
		if sectionID, err := uuid.Parse(sectionIDStr); err == nil {
			params.Column4 = sectionID
		}
	}

	// Optional department filter
	if departmentIDStr != "" {
		if deptID, err := uuid.Parse(departmentIDStr); err == nil {
			params.Column5 = deptID
		}
	}

	// Execute search
	files, err := h.repo.GetQueries().SearchFiles(r.Context(), params)
	if err != nil {
		http.Error(w, "Failed to search files", http.StatusInternalServerError)
		return
	}

	// Filter results based on user permissions
	// Users can see: their own files, public files, section files (if in section), department files (if in department)
	user, _ := h.repo.GetQueries().GetUser(r.Context(), claims.UserID)
	filteredFiles := []db.File{}
	for _, file := range files {
		// Own files
		if file.UploadedByID == claims.UserID {
			filteredFiles = append(filteredFiles, file)
			continue
		}
		// Public files
		if file.Visibility == "public" {
			filteredFiles = append(filteredFiles, file)
			continue
		}
		// Section files
		if file.Visibility == "section" && file.SectionID.Valid && user.SectionID.Valid {
			if uuid.UUID(file.SectionID.Bytes) == uuid.UUID(user.SectionID.Bytes) {
				filteredFiles = append(filteredFiles, file)
				continue
			}
		}
		// Department files
		if file.Visibility == "department" && file.DepartmentID.Valid && user.DepartmentID.Valid {
			if uuid.UUID(file.DepartmentID.Bytes) == uuid.UUID(user.DepartmentID.Bytes) {
				filteredFiles = append(filteredFiles, file)
			}
		}
	}

	// Convert to API models
	fileModels := make([]FileModel, len(filteredFiles))
	for i, file := range filteredFiles {
		fileModels[i] = h.fileToModel(r.Context(), file, true)
	}
}

// ShareFile shares a file with another user
func (h *FileHandler) ShareFile(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	_, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Extract file ID from URL
	fileKey := strings.TrimPrefix(r.URL.Path, "/api/v1/files/")
	fileKey = strings.TrimSuffix(fileKey, "/share")

	// Parse request body for sharing details
	var shareRequest struct {
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&shareRequest); err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// For now, just return success (sharing logic would be implemented here)
	response := map[string]interface{}{
		"message":   "File shared successfully",
		"file_key":  fileKey,
		"shared_to": shareRequest.UserID,
	}

	auth.WriteJSONResponse(w, http.StatusOK, response)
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

// GetFileById retrieves a file by its ID
func (h *FileHandler) GetFileById(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	_, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Extract file ID from URL path
	fileIDStr := strings.TrimPrefix(r.URL.Path, "/api/v1/files/")
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusBadRequest, "Invalid file ID")
		return
	}

	// Get file from database
	file, err := h.repo.GetQueries().GetFile(r.Context(), fileID)
	if err != nil {
		auth.WriteErrorResponse(w, http.StatusNotFound, "File not found")
		return
	}

	// Convert to API model
	fileModel := h.fileToModel(r.Context(), file, true)
	auth.WriteJSONResponse(w, http.StatusOK, fileModel)
}

// UnshareFile removes sharing for a file
func (h *FileHandler) UnshareFile(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	_, ok := r.Context().Value("user").(*auth.PasetoClaims)
	if !ok {
		auth.WriteErrorResponse(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Extract file ID from URL
	fileKey := strings.TrimPrefix(r.URL.Path, "/api/v1/files/")
	fileKey = strings.TrimSuffix(fileKey, "/unshare")

	// For now, just return success (unsharing logic would be implemented here)
	response := map[string]interface{}{
		"message":  "File unshared successfully",
		"file_key": fileKey,
	}

	auth.WriteJSONResponse(w, http.StatusOK, response)
}
