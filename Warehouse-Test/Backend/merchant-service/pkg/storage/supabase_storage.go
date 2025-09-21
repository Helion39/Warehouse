package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	storage_go "github.com/supabase-community/storage-go"
)

// SupabaseInterface interface untuk upload file
type SupabaseInterface interface {
	UploadFile(path string, file io.Reader) (string, error)
}

type SupabaseStorage struct {
	client *storage_go.Client
	cfg    *SupabaseConfig
}

type SupabaseConfig struct {
	URL    string
	Key    string
	Bucket string
}

type UploadResult struct {
	URL      string `json:"url"`
	Path     string `json:"path"`
	Filename string `json:"filename"`
}

// NewSupabaseStorage creates a new Supabase storage instance
func NewSupabaseStorage(supabaseURL, supabaseKey string) (*SupabaseStorage, error) {
	client := storage_go.NewClient(supabaseURL, supabaseKey, nil)

	return &SupabaseStorage{
		client: client,
		cfg: &SupabaseConfig{
			URL:    supabaseURL,
			Key:    supabaseKey,
			Bucket: "", // Will be set per upload
		},
	}, nil
}

// UploadFile uploads a file to Supabase storage
func (s *SupabaseStorage) UploadFile(ctx context.Context, file *multipart.FileHeader, bucketName, folder string) (*UploadResult, error) {
	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Generate unique filename
	ext := filepath.Ext(file.Filename)
	timestamp := time.Now().Unix()
	filename := fmt.Sprintf("%s_%d%s", strings.TrimSuffix(file.Filename, ext), timestamp, ext)

	// Create file path
	filePath := fmt.Sprintf("%s/%s", folder, filename)

	// Use the simpler implementation with proper Content-Type
	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		// Set default content type based on file extension
		switch strings.ToLower(ext) {
		case ".jpg", ".jpeg":
			contentType = "image/jpeg"
		case ".png":
			contentType = "image/png"
		case ".webp":
			contentType = "image/webp"
		default:
			contentType = "application/octet-stream"
		}
	}

	// Create client with proper Content-Type
	client := storage_go.NewClient(s.cfg.URL, s.cfg.Key, map[string]string{
		"Content-Type": contentType,
	})

	// Upload file
	_, err = client.UploadFile(bucketName, filePath, src)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file to supabase: %w", err)
	}

	// Get public URL
	publicUrl := client.GetPublicUrl(bucketName, filePath)

	return &UploadResult{
		URL:      publicUrl.SignedURL,
		Path:     filePath,
		Filename: filename,
	}, nil
}

// UploadBytes uploads bytes data to Supabase storage
func (s *SupabaseStorage) UploadBytes(ctx context.Context, data []byte, filename, bucketName, folder string) (*UploadResult, error) {
	// Generate unique filename
	ext := filepath.Ext(filename)
	timestamp := time.Now().Unix()
	uniqueFilename := fmt.Sprintf("%s_%d%s", strings.TrimSuffix(filename, ext), timestamp, ext)

	// Create file path
	filePath := fmt.Sprintf("%s/%s", folder, uniqueFilename)

	// Create a new reader with known size for better Content-Length handling
	reader := bytes.NewReader(data)

	// Set content type based on file extension
	contentType := "application/octet-stream"
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".png":
		contentType = "image/png"
	case ".webp":
		contentType = "image/webp"
	}

	// Create client with proper Content-Type
	client := storage_go.NewClient(s.cfg.URL, s.cfg.Key, map[string]string{
		"Content-Type": contentType,
	})

	// Upload to Supabase storage
	_, err := client.UploadFile(bucketName, filePath, reader)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file to supabase: %w", err)
	}

	// Get public URL
	publicUrl := client.GetPublicUrl(bucketName, filePath)

	return &UploadResult{
		URL:      publicUrl.SignedURL,
		Path:     filePath,
		Filename: uniqueFilename,
	}, nil
}

// UploadFileStream uploads a file using streaming approach for large files
func (s *SupabaseStorage) UploadFileStream(ctx context.Context, file *multipart.FileHeader, bucketName, folder string) (*UploadResult, error) {
	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Generate unique filename
	ext := filepath.Ext(file.Filename)
	timestamp := time.Now().Unix()
	filename := fmt.Sprintf("%s_%d%s", strings.TrimSuffix(file.Filename, ext), timestamp, ext)

	// Create file path
	filePath := fmt.Sprintf("%s/%s", folder, filename)

	// Set content type based on file extension
	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		switch strings.ToLower(ext) {
		case ".jpg", ".jpeg":
			contentType = "image/jpeg"
		case ".png":
			contentType = "image/png"
		case ".webp":
			contentType = "image/webp"
		default:
			contentType = "application/octet-stream"
		}
	}

	// Create client with proper Content-Type
	client := storage_go.NewClient(s.cfg.URL, s.cfg.Key, map[string]string{
		"Content-Type": contentType,
	})

	// Upload to Supabase storage using streaming
	_, err = client.UploadFile(bucketName, filePath, src)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file to supabase: %w", err)
	}

	// Get public URL
	publicUrl := client.GetPublicUrl(bucketName, filePath)

	return &UploadResult{
		URL:      publicUrl.SignedURL,
		Path:     filePath,
		Filename: filename,
	}, nil
}

// DeleteFile deletes a file from Supabase storage
func (s *SupabaseStorage) DeleteFile(ctx context.Context, filePath, bucketName string) error {
	_, err := s.client.RemoveFile(bucketName, []string{filePath})
	if err != nil {
		return fmt.Errorf("failed to delete file from supabase: %w", err)
	}
	return nil
}

// GetFileURL returns the public URL of a file
func (s *SupabaseStorage) GetFileURL(filePath, bucketName string) string {
	publicUrl := s.client.GetPublicUrl(bucketName, filePath)
	return publicUrl.SignedURL
}

// ValidateFileType validates if the file type is allowed
func (s *SupabaseStorage) ValidateFileType(filename string, allowedTypes []string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	for _, allowedType := range allowedTypes {
		if ext == allowedType {
			return true
		}
	}
	return false
}

// ValidateFileSize validates if the file size is within limits
func (s *SupabaseStorage) ValidateFileSize(size int64, maxSize int64) bool {
	return size <= maxSize
}

// GetFileExtension returns the file extension
func (s *SupabaseStorage) GetFileExtension(filename string) string {
	return strings.ToLower(filepath.Ext(filename))
}
