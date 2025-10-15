package gcs

import (
	"context"
	"fmt"
	"io"
	"time"

	"cloud.google.com/go/storage"
)

type GCS interface {
	WriteFile(ctx context.Context, fileID string, data []byte, contentType string) (string, error)
	WriteFileFromReader(ctx context.Context, fileID string, reader io.Reader, contentType string) (string, error)
	GetPresignedURL(ctx context.Context, fileID string, expiration time.Duration) (string, error)
	FileExists(ctx context.Context, fileID string) (bool, error)
	DeleteFile(ctx context.Context, fileID string) error
}

// GCSClient wraps the Google Cloud Storage client
type GCSClient struct {
	client     *storage.Client
	bucketName string
}

// NewGCSClientWithDefaultCredentials creates a new GCS client using default credentials
// This uses Application Default Credentials (ADC) - checks in order:
// 1. GOOGLE_APPLICATION_CREDENTIALS environment variable
// 2. User credentials from gcloud auth application-default login
// 3. Service account attached to the resource (GCE, Cloud Run, etc.)
func NewGCSClientWithDefaultCredentials(ctx context.Context, bucketName string) (*GCSClient, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create storage client: %v", err)
	}

	return &GCSClient{
		client:     client,
		bucketName: bucketName,
	}, nil
}

// Close closes the GCS client
func (g *GCSClient) Close() error {
	return g.client.Close()
}

// WriteFile uploads a file to GCS and returns its GCS file ID (object name)
// The file ID is the object name/path that can be used to reference this file later eg: folders/subfolder/filename.ext
func (g *GCSClient) WriteFile(ctx context.Context, fileID string, data []byte, contentType string) (string, error) {
	obj := g.client.Bucket(g.bucketName).Object(fileID)

	w := obj.NewWriter(ctx)
	if contentType != "" {
		w.ContentType = contentType
	}

	if _, err := w.Write(data); err != nil {
		w.Close()
		return "", fmt.Errorf("failed to write data for file ID %s: %v", fileID, err)
	}

	if err := w.Close(); err != nil {
		return "", fmt.Errorf("failed to close writer for file ID %s: %v", fileID, err)
	}

	return fileID, nil
}

// WriteFileFromReader uploads a file to GCS from an io.Reader and returns its GCS file ID
func (g *GCSClient) WriteFileFromReader(ctx context.Context, fileID string, reader io.Reader, contentType string) (string, error) {
	obj := g.client.Bucket(g.bucketName).Object(fileID)

	w := obj.NewWriter(ctx)
	if contentType != "" {
		w.ContentType = contentType
	}

	if _, err := io.Copy(w, reader); err != nil {
		w.Close()
		return "", fmt.Errorf("failed to copy data for file ID %s: %v", fileID, err)
	}

	if err := w.Close(); err != nil {
		return "", fmt.Errorf("failed to close writer for file ID %s: %v", fileID, err)
	}

	return fileID, nil
}

// GetPresignedURL generates a presigned URL for reading a file by its GCS ID (object name)
func (g *GCSClient) GetPresignedURL(ctx context.Context, fileID string, expiration time.Duration) (string, error) {
	opts := &storage.SignedURLOptions{
		Scheme:  storage.SigningSchemeV4,
		Method:  "GET",
		Expires: time.Now().Add(expiration),
	}

	url, err := g.client.Bucket(g.bucketName).SignedURL(fileID, opts)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL for file ID %s: %v", fileID, err)
	}

	return url, nil
}

// FileExists checks if a file exists in GCS by its GCS ID (object name)
func (g *GCSClient) FileExists(ctx context.Context, fileID string) (bool, error) {
	obj := g.client.Bucket(g.bucketName).Object(fileID)

	_, err := obj.Attrs(ctx)
	if err != nil {
		if err == storage.ErrObjectNotExist {
			return false, nil
		}
		return false, fmt.Errorf("failed to check file existence for file ID %s: %v", fileID, err)
	}

	return true, nil
}

// DeleteFile deletes a file from GCS by its GCS ID (object name)
func (g *GCSClient) DeleteFile(ctx context.Context, fileID string) error {
	obj := g.client.Bucket(g.bucketName).Object(fileID)

	if err := obj.Delete(ctx); err != nil {
		if err == storage.ErrObjectNotExist {
			return fmt.Errorf("file with ID %s does not exist", fileID)
		}
		return fmt.Errorf("failed to delete file with ID %s: %v", fileID, err)
	}

	return nil
}
