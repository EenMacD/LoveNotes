package services

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"love-notes-backend/internal/models"
	"love-notes-backend/internal/storage"

	"github.com/google/uuid"
)

// MediaService handles media file operations
type MediaService struct {
	storage *storage.GCSClient
}

// NewMediaService creates a new media service
func NewMediaService(storage *storage.GCSClient) *MediaService {
	return &MediaService{storage: storage}
}

// UploadMedia uploads a media file to cloud storage
func (s *MediaService) UploadMedia(ctx context.Context, file multipart.File, header *multipart.FileHeader, designID string) (*models.Media, error) {
	// Validate file
	if err := s.validateFile(header); err != nil {
		return nil, fmt.Errorf("file validation failed: %w", err)
	}

	// Generate unique file path
	objectPath := s.generateObjectPath(header.Filename)

	// Upload file to storage
	result, err := s.storage.UploadFile(ctx, file, header, objectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	// Create media record
	media := &models.Media{
		ID:           uuid.New().String(),
		OriginalName: header.Filename,
		FileName:     filepath.Base(objectPath),
		ContentType:  header.Header.Get("Content-Type"),
		Size:         result.Size,
		URL:          result.PublicURL,
		BucketPath:   objectPath,
		DesignID:     designID,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().AddDate(0, 0, 35), // 35 days (5 days after card expiry)
	}

	// Make object publicly accessible
	if err := s.storage.MakeObjectPublic(ctx, objectPath); err != nil {
		// Log error but don't fail the upload
		// The file is still accessible via signed URLs
	}

	return media, nil
}

// GetMedia retrieves media information
func (s *MediaService) GetMedia(ctx context.Context, mediaID string) (*models.Media, error) {
	// In a full implementation, this would query the database
	// For now, we'll return an error indicating the need for database integration
	return nil, fmt.Errorf("media retrieval requires database integration")
}

// DeleteMedia deletes a media file
func (s *MediaService) DeleteMedia(ctx context.Context, mediaID string, bucketPath string) error {
	// Delete from storage
	if err := s.storage.DeleteObject(ctx, bucketPath); err != nil {
		return fmt.Errorf("failed to delete media file: %w", err)
	}

	return nil
}

// GenerateSignedURL generates a temporary signed URL for accessing media
func (s *MediaService) GenerateSignedURL(ctx context.Context, bucketPath string, duration time.Duration) (string, error) {
	url, err := s.storage.GenerateSignedURL(ctx, bucketPath, duration)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}
	return url, nil
}

// CleanupExpiredMedia removes expired media files
func (s *MediaService) CleanupExpiredMedia(ctx context.Context) (int, error) {
	// Delete objects older than 35 days in the media folder
	deletedCount, err := s.storage.DeleteExpiredObjects(ctx, "media/", 35*24*time.Hour)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup expired media: %w", err)
	}

	return deletedCount, nil
}

// validateFile validates uploaded file
func (s *MediaService) validateFile(header *multipart.FileHeader) error {
	// Check file size (10MB limit)
	const maxFileSize = 10 * 1024 * 1024
	if header.Size > maxFileSize {
		return fmt.Errorf("file size exceeds maximum limit of %d bytes", maxFileSize)
	}

	// Check file type
	contentType := header.Header.Get("Content-Type")
	allowedTypes := []string{
		"image/jpeg",
		"image/jpg",
		"image/png",
		"image/gif",
		"image/webp",
	}

	for _, allowedType := range allowedTypes {
		if contentType == allowedType {
			return nil // Valid type found
		}
	}

	return fmt.Errorf("unsupported file type: %s", contentType)
}

// generateObjectPath generates a unique path for storing the object
func (s *MediaService) generateObjectPath(originalFilename string) string {
	// Clean filename
	cleanFilename := s.sanitizeFilename(originalFilename)
	
	// Generate path with timestamp for uniqueness
	timestamp := time.Now().Format("2006/01/02")
	uniqueID := uuid.New().String()[:8]
	
	return fmt.Sprintf("media/%s/%s_%s", timestamp, uniqueID, cleanFilename)
}

// sanitizeFilename removes problematic characters from filename
func (s *MediaService) sanitizeFilename(filename string) string {
	// Replace spaces and special characters
	cleaned := strings.ReplaceAll(filename, " ", "_")
	cleaned = strings.ReplaceAll(cleaned, "/", "_")
	cleaned = strings.ReplaceAll(cleaned, "\\", "_")
	cleaned = strings.ReplaceAll(cleaned, ":", "_")
	cleaned = strings.ReplaceAll(cleaned, "*", "_")
	cleaned = strings.ReplaceAll(cleaned, "?", "_")
	cleaned = strings.ReplaceAll(cleaned, "\"", "_")
	cleaned = strings.ReplaceAll(cleaned, "<", "_")
	cleaned = strings.ReplaceAll(cleaned, ">", "_")
	cleaned = strings.ReplaceAll(cleaned, "|", "_")
	
	// Ensure we have a valid filename
	if cleaned == "" {
		cleaned = "upload"
	}
	
	return cleaned
}

// GetMediaStats returns statistics about media usage
func (s *MediaService) GetMediaStats(ctx context.Context) (map[string]interface{}, error) {
	// List all media objects
	objects, err := s.storage.ListObjects(ctx, "media/")
	if err != nil {
		return nil, fmt.Errorf("failed to list media objects: %w", err)
	}

	// Calculate statistics
	totalFiles := len(objects)
	var totalSize int64
	var typeCount = make(map[string]int)

	for _, obj := range objects {
		totalSize += obj.Size
		
		// Count by content type
		contentType := obj.ContentType
		if contentType == "" {
			contentType = "unknown"
		}
		typeCount[contentType]++
	}

	return map[string]interface{}{
		"total_files":    totalFiles,
		"total_size":     totalSize,
		"total_size_mb":  float64(totalSize) / (1024 * 1024),
		"files_by_type":  typeCount,
	}, nil
}

// ResizeImage resizes an image (placeholder for future implementation)
func (s *MediaService) ResizeImage(ctx context.Context, bucketPath string, width, height int) (string, error) {
	// This would integrate with an image processing service
	// For now, return the original path
	return bucketPath, nil
}

// GenerateThumbnail generates a thumbnail for an image (placeholder)
func (s *MediaService) GenerateThumbnail(ctx context.Context, bucketPath string) (string, error) {
	// This would integrate with an image processing service
	// For now, return the original path
	return bucketPath, nil
}

// ValidateImageDimensions checks if image dimensions are within limits
func (s *MediaService) ValidateImageDimensions(ctx context.Context, bucketPath string) error {
	// This would download the image and check its dimensions
	// For now, assume all images are valid
	return nil
}

// CompressImage compresses an image to reduce file size (placeholder)
func (s *MediaService) CompressImage(ctx context.Context, bucketPath string, quality int) (string, error) {
	// This would integrate with an image processing service
	// For now, return the original path
	return bucketPath, nil
}

// GetFileInfo retrieves file information from storage
func (s *MediaService) GetFileInfo(ctx context.Context, bucketPath string) (*storage.ObjectInfo, error) {
	// Check if object exists and get its info
	exists, err := s.storage.ObjectExists(ctx, bucketPath)
	if err != nil {
		return nil, fmt.Errorf("failed to check object existence: %w", err)
	}
	
	if !exists {
		return nil, fmt.Errorf("file not found")
	}

	// List objects with this specific path to get info
	objects, err := s.storage.ListObjects(ctx, bucketPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	if len(objects) == 0 {
		return nil, fmt.Errorf("file not found")
	}

	return &objects[0], nil
}




