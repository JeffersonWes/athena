package storage

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIOClient struct {
	client *minio.Client
	bucket string
}

func NewMinIOClient(endpoint, accessKey, secretKey, bucket string, useSSL bool) (*MinIOClient, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	// Check if bucket exists and create if not
	ctx := context.Background()
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		err = client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
	}

	return &MinIOClient{
		client: client,
		bucket: bucket,
	}, nil
}

func (m *MinIOClient) UploadFile(ctx context.Context, file multipart.File, header *multipart.FileHeader, folder string) (string, error) {
	// Generate unique filename
	timestamp := time.Now().Unix()
	extension := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%s/%d_%s%s", folder, timestamp, sanitizeFilename(header.Filename), extension)

	// Get file size
	file.Seek(0, io.SeekStart)

	// Upload file
	_, err := m.client.PutObject(ctx, m.bucket, filename, file, header.Size, minio.PutObjectOptions{
		ContentType: header.Header.Get("Content-Type"),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	// Return file URL
	return fmt.Sprintf("/%s/%s", m.bucket, filename), nil
}

func (m *MinIOClient) DeleteFile(ctx context.Context, filename string) error {
	// Remove bucket prefix if present
	filename = strings.TrimPrefix(filename, "/"+m.bucket+"/")
	
	err := m.client.RemoveObject(ctx, m.bucket, filename, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

func (m *MinIOClient) GetFileURL(filename string) string {
	// Remove bucket prefix if present
	filename = strings.TrimPrefix(filename, "/"+m.bucket+"/")
	return fmt.Sprintf("/%s/%s", m.bucket, filename)
}

func (m *MinIOClient) GetPresignedURL(ctx context.Context, filename string, expiry time.Duration) (string, error) {
	// Remove bucket prefix if present
	filename = strings.TrimPrefix(filename, "/"+m.bucket+"/")
	
	url, err := m.client.PresignedGetObject(ctx, m.bucket, filename, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}
	return url.String(), nil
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
