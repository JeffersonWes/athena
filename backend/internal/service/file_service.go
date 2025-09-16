package service

import (
	"context"
	"fmt"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

type FileService struct {
	gcsClient  *storage.Client
	bucketName string
	bucket     *storage.BucketHandle
}

type FileValidationConfig struct {
	MaxSizeBytes      int64
	AllowedMimeTypes  []string
	AllowedExtensions []string
}

type PreSignedURLResponse struct {
	UploadURL string    `json:"upload_url"`
	FileKey   string    `json:"file_key"`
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

func NewFileService(ctx context.Context, bucketName, projectID, credentialsPath string) (*FileService, error) {
	var client *storage.Client
	var err error

	if credentialsPath != "" {
		client, err = storage.NewClient(ctx, option.WithCredentialsFile(credentialsPath))
	} else {
		// Use default credentials (for GCP environments)
		client, err = storage.NewClient(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create GCS client: %w", err)
	}

	bucket := client.Bucket(bucketName)

	// Check if bucket exists
	_, err = bucket.Attrs(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to access bucket %s: %w", bucketName, err)
	}

	return &FileService{
		gcsClient:  client,
		bucketName: bucketName,
		bucket:     bucket,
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

// GeneratePreSignedUploadURL creates a pre-signed URL for direct upload to GCS
func (fs *FileService) GeneratePreSignedUploadURL(ctx context.Context, filename string, contentType string, userID uuid.UUID, category string) (*PreSignedURLResponse, error) {
	// Validate file
	if err := fs.ValidateFile(filename, contentType, 0, DefaultFileValidation); err != nil {
		return nil, fmt.Errorf("file validation failed: %w", err)
	}

	timestamp := time.Now().Unix()
	ext := filepath.Ext(filename)
	baseFilename := strings.TrimSuffix(filename, ext)
	fileKey := fmt.Sprintf("%s/%s/%d_%s%s", category, userID.String(), timestamp, baseFilename, ext)

	expiration := 15 * time.Minute
	expiresAt := time.Now().Add(expiration)

	// Create pre-signed URL for PUT operation
	presignedURL, err := fs.bucket.SignedURL(fileKey, &storage.SignedURLOptions{
		Scheme:      storage.SigningSchemeV4,
		Method:      "PUT",
		Expires:     expiresAt,
		ContentType: contentType,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate pre-signed URL: %w", err)
	}

	return &PreSignedURLResponse{
		UploadURL: presignedURL,
		FileKey:   fileKey,
		ExpiresAt: expiresAt,
	}, nil
}

// GeneratePreSignedDownloadURL creates a pre-signed URL for direct download from GCS
func (fs *FileService) GeneratePreSignedDownloadURL(ctx context.Context, fileKey string, expiration time.Duration) (string, error) {
	if fileKey == "" {
		return "", fmt.Errorf("file key cannot be empty")
	}

	// Generate pre-signed URL for GET operation
	presignedURL, err := fs.bucket.SignedURL(fileKey, &storage.SignedURLOptions{
		Scheme:  storage.SigningSchemeV4,
		Method:  "GET",
		Expires: time.Now().Add(expiration),
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate pre-signed download URL: %w", err)
	}

	return presignedURL, nil
}

// DeleteFile removes a file from GCS
func (fs *FileService) DeleteFile(ctx context.Context, fileKey string) error {
	obj := fs.bucket.Object(fileKey)
	err := obj.Delete(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// ListUserFiles lists files for a specific user
func (fs *FileService) ListUserFiles(ctx context.Context, userID uuid.UUID, category string) ([]*storage.ObjectAttrs, error) {
	prefix := fmt.Sprintf("%s/%s/", category, userID.String())

	query := &storage.Query{Prefix: prefix}
	it := fs.bucket.Objects(ctx, query)

	var objects []*storage.ObjectAttrs
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error listing objects: %w", err)
		}
		objects = append(objects, attrs)
	}

	return objects, nil
}

// Close closes the GCS client
func (fs *FileService) Close() error {
	return fs.gcsClient.Close()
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
