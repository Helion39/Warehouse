package storage

import (
	"context"
	"fmt"
	"mime/multipart"
	"strings"
)

const (
	// File size limits (in bytes)
	MaxImageSize = 2 * 1024 * 1024 // 2MB

	// Allowed file types
	AllowedImageTypes = ".jpg,.jpeg,.png,.webp,.svg"
)

type FileUploadHelper struct {
	storage *SupabaseStorage
	bucket  string
}

// NewFileUploadHelper creates a new file upload helper
func NewFileUploadHelper(storage *SupabaseStorage, bucket string) *FileUploadHelper {
	return &FileUploadHelper{
		storage: storage,
		bucket:  bucket,
	}
}

// UploadPhoto uploads a user photo to Supabase storage
func (h *FileUploadHelper) UploadPhoto(ctx context.Context, file *multipart.FileHeader) (*UploadResult, error) {
	// Validate file
	if err := h.validateImageFile(file, MaxImageSize); err != nil {
		return nil, err
	}

	// Try normal upload first, if it fails, try streaming approach
	result, err := h.storage.UploadFile(ctx, file, h.bucket, "warehouses")
	if err != nil {
		// If normal upload fails with Content-Length error, try streaming
		if strings.Contains(err.Error(), "Content-Length") || strings.Contains(err.Error(), "body size") {
			result, err = h.storage.UploadFileStream(ctx, file, h.bucket, "warehouses")
			if err != nil {
				return nil, fmt.Errorf("failed to upload photo (streaming): %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to upload photo: %w", err)
		}
	}

	return result, nil
}

// DeleteProductImage deletes a product image from Supabase storage
func (h *FileUploadHelper) DeletePhoto(ctx context.Context, filePath string) error {
	return h.storage.DeleteFile(ctx, filePath, h.bucket)
}

// validateImageFile validates the uploaded image file
func (h *FileUploadHelper) validateImageFile(file *multipart.FileHeader, maxSize int64) error {
	// Check file size
	if !h.storage.ValidateFileSize(file.Size, maxSize) {
		return fmt.Errorf("file size exceeds maximum limit of %d bytes", maxSize)
	}

	// Check file type
	allowedTypes := strings.Split(AllowedImageTypes, ",")
	if !h.storage.ValidateFileType(file.Filename, allowedTypes) {
		return fmt.Errorf("file type not allowed. Allowed types: %s", AllowedImageTypes)
	}

	return nil
}

// ExtractFilePathFromURL extracts the file path from a Supabase storage URL
func (h *FileUploadHelper) ExtractFilePathFromURL(url string) string {
	// Remove the base URL to get the file path
	// Example: https://xxx.supabase.co/storage/v1/object/public/bucket/products/image.jpg
	// Result: products/image.jpg
	parts := strings.Split(url, "/")
	if len(parts) >= 2 {
		return strings.Join(parts[len(parts)-2:], "/")
	}
	return ""
}

// IsValidImageFile checks if the file is a valid image
func (h *FileUploadHelper) IsValidImageFile(filename string) bool {
	allowedTypes := strings.Split(AllowedImageTypes, ",")
	return h.storage.ValidateFileType(filename, allowedTypes)
}
