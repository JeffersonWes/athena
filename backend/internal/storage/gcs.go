package storage

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

type GCSClient struct {
	client       *storage.Client
	bucket       string
	bucketHandle *storage.BucketHandle
}

func NewGCSClient(ctx context.Context, bucketName, projectID, credentialsPath string) (*GCSClient, error) {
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

	bucketHandle := client.Bucket(bucketName)

	// Check if bucket exists
	_, err = bucketHandle.Attrs(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to access bucket %s: %w", bucketName, err)
	}

	return &GCSClient{
		client:       client,
		bucket:       bucketName,
		bucketHandle: bucketHandle,
	}, nil
}

func (g *GCSClient) UploadFile(ctx context.Context, file multipart.File, header *multipart.FileHeader, folder string) (string, error) {
	// Generate unique filename
	timestamp := time.Now().Unix()
	extension := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%s/%d_%s%s", folder, timestamp, sanitizeFilename(header.Filename), extension)

	// Create object writer
	obj := g.bucketHandle.Object(filename)
	writer := obj.NewWriter(ctx)

	// Set content type
	if contentType := header.Header.Get("Content-Type"); contentType != "" {
		writer.ContentType = contentType
	}

	// Reset file pointer
	file.Seek(0, io.SeekStart)

	// Copy file content
	_, err := io.Copy(writer, file)
	if err != nil {
		writer.Close()
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	// Close writer
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("failed to close writer: %w", err)
	}

	// Return file path
	return filename, nil
}

func (g *GCSClient) DeleteFile(ctx context.Context, filename string) error {
	obj := g.bucketHandle.Object(filename)
	if err := obj.Delete(ctx); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

func (g *GCSClient) GetFileURL(filename string) string {
	return fmt.Sprintf("gs://%s/%s", g.bucket, filename)
}

func (g *GCSClient) GetPresignedURL(ctx context.Context, filename string, expiry time.Duration) (string, error) {
	// Generate signed URL for GET operation
	url, err := g.bucketHandle.SignedURL(filename, &storage.SignedURLOptions{
		Scheme:  storage.SigningSchemeV4,
		Method:  "GET",
		Expires: time.Now().Add(expiry),
	})

	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return url, nil
}

func (g *GCSClient) GeneratePresignedUploadURL(ctx context.Context, filename string, contentType string, expiry time.Duration) (string, error) {
	// Generate signed URL for PUT operation
	url, err := g.bucketHandle.SignedURL(filename, &storage.SignedURLOptions{
		Scheme:      storage.SigningSchemeV4,
		Method:      "PUT",
		Expires:     time.Now().Add(expiry),
		ContentType: contentType,
	})

	if err != nil {
		return "", fmt.Errorf("failed to generate presigned upload URL: %w", err)
	}

	return url, nil
}

func (g *GCSClient) ListFiles(ctx context.Context, prefix string) ([]*storage.ObjectAttrs, error) {
	query := &storage.Query{Prefix: prefix}
	it := g.bucketHandle.Objects(ctx, query)

	var objects []*storage.ObjectAttrs
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to list objects: %w", err)
		}
		objects = append(objects, attrs)
	}

	return objects, nil
}

func (g *GCSClient) Close() error {
	return g.client.Close()
}

func sanitizeFilename(filename string) string {
	// Remove file extension for processing
	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)

	// Replace spaces and special characters
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "(", "")
	name = strings.ReplaceAll(name, ")", "")
	name = strings.ReplaceAll(name, "[", "")
	name = strings.ReplaceAll(name, "]", "")

	// Remove any remaining special characters except underscore and dash
	var result strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			result.WriteRune(r)
		}
	}

	return result.String()
}
