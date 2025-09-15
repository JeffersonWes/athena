package service

import (
	"context"
	"fmt"
	"mime"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type FileService struct {
	minioClient *minio.Client
	bucketName  string
}

type FileValidationConfig struct {
	MaxSizeBytes    int64
	AllowedMimeTypes []string
	AllowedExtensions []string
}

type PreSignedURLResponse struct {
	UploadURL string `json:"upload_url"`
	FileKey   string `json:"file_key"`
	ExpiresAt time.Time `json:"expires_at"`
}

var DefaultFileValidation = FileValidationConfig{
	MaxSizeBytes: 10 * 1024 * 1024, // 10MB
	AllowedMimeTypes: []string{
		"application/pdf",
		"image/jpeg",
		"image/png",
		"image/gif",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"text/plain",
	},
	AllowedExtensions: []string{
		".pdf", ".jpg", ".jpeg", ".png", ".gif", ".doc", ".docx", ".txt",
	},
}

func NewFileService(endpoint, accessKey, secretKey, bucketName string, useSSL bool) (*FileService, error) {
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
		Region: "us-east-1",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	return &FileService{
		minioClient: minioClient,
		bucketName:  bucketName,
	}, nil
}

// ValidateFile validates file based on extension and mime type
func (fs *FileService) ValidateFile(filename string, contentType string, size int64, config FileValidationConfig) error {
	// Check file size
	if size > config.MaxSizeBytes {
		return fmt.Errorf("file size %d bytes exceeds maximum allowed size %d bytes", size, config.MaxSizeBytes)
	}

	// Check file extension
	ext := strings.ToLower(filepath.Ext(filename))
	if !contains(config.AllowedExtensions, ext) {
		return fmt.Errorf("file extension %s is not allowed", ext)
	}

	// Check MIME type
	if contentType != "" && !contains(config.AllowedMimeTypes, contentType) {
		return fmt.Errorf("content type %s is not allowed", contentType)
	}

	// Additional validation: check if extension matches MIME type
	expectedMimeType := mime.TypeByExtension(ext)
	if expectedMimeType != "" && contentType != "" && !strings.HasPrefix(contentType, strings.Split(expectedMimeType, ";")[0]) {
		return fmt.Errorf("content type %s does not match file extension %s", contentType, ext)
	}

	return nil
}

// GeneratePreSignedUploadURL creates a pre-signed URL for direct upload to MinIO
func (fs *FileService) GeneratePreSignedUploadURL(ctx context.Context, filename string, contentType string, userID int64, category string) (*PreSignedURLResponse, error) {
	// Validate file
	if err := fs.ValidateFile(filename, contentType, 0, DefaultFileValidation); err != nil {
		return nil, fmt.Errorf("file validation failed: %w", err)
	}

	// Generate unique file key
	timestamp := time.Now().Unix()
	ext := filepath.Ext(filename)
	baseFilename := strings.TrimSuffix(filename, ext)
	fileKey := fmt.Sprintf("%s/%d/%d_%s%s", category, userID, timestamp, baseFilename, ext)

	// Set expiration time (15 minutes)
	expiration := 15 * time.Minute
	expiresAt := time.Now().Add(expiration)

	// Create pre-signed URL for PUT operation
	// Don't include Content-Type in signature to avoid header conflicts
	presignedURL, err := fs.minioClient.PresignedPutObject(ctx, fs.bucketName, fileKey, expiration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate pre-signed URL: %w", err)
	}

	return &PreSignedURLResponse{
		UploadURL: presignedURL.String(),
		FileKey:   fileKey,
		ExpiresAt: expiresAt,
	}, nil
}

// GeneratePreSignedDownloadURL creates a pre-signed URL for downloading files
func (fs *FileService) GeneratePreSignedDownloadURL(ctx context.Context, fileKey string, expiration time.Duration) (string, error) {
	// Check if object exists
	_, err := fs.minioClient.StatObject(ctx, fs.bucketName, fileKey, minio.StatObjectOptions{})
	if err != nil {
		return "", fmt.Errorf("file not found: %w", err)
	}

	// Generate pre-signed URL for GET operation
	presignedURL, err := fs.minioClient.PresignedGetObject(ctx, fs.bucketName, fileKey, expiration, url.Values{})
	if err != nil {
		return "", fmt.Errorf("failed to generate pre-signed download URL: %w", err)
	}

	return presignedURL.String(), nil
}

// DeleteFile removes a file from MinIO
func (fs *FileService) DeleteFile(ctx context.Context, fileKey string) error {
	err := fs.minioClient.RemoveObject(ctx, fs.bucketName, fileKey, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// ListUserFiles lists files for a specific user
func (fs *FileService) ListUserFiles(ctx context.Context, userID int64, category string) ([]minio.ObjectInfo, error) {
	prefix := fmt.Sprintf("%s/%d/", category, userID)
	
	objectCh := fs.minioClient.ListObjects(ctx, fs.bucketName, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	})

	var objects []minio.ObjectInfo
	for object := range objectCh {
		if object.Err != nil {
			return nil, fmt.Errorf("error listing objects: %w", object.Err)
		}
		objects = append(objects, object)
	}

	return objects, nil
}

// Helper function to check if slice contains string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
