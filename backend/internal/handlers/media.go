package handlers

import (
	"net/http"
	"time"

	"love-notes-backend/internal/services"

	"github.com/gin-gonic/gin"
)

// MediaHandler handles media-related HTTP requests
type MediaHandler struct {
	service *services.MediaService
}

// NewMediaHandler creates a new media handler
func NewMediaHandler(service *services.MediaService) *MediaHandler {
	return &MediaHandler{service: service}
}

// UploadMedia handles file upload
// POST /api/media/upload
func (h *MediaHandler) UploadMedia(c *gin.Context) {
	// Parse multipart form
	err := c.Request.ParseMultipartForm(10 << 20) // 10MB max
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to parse multipart form",
		})
		return
	}

	// Get file from form
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No file provided",
		})
		return
	}
	defer file.Close()

	// Get design ID (optional)
	designID := c.PostForm("design_id")

	// Upload file
	media, err := h.service.UploadMedia(c.Request.Context(), file, header, designID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"media_id":  media.ID,
		"url":       media.URL,
		"file_name": media.FileName,
		"size":      media.Size,
		"message":   "File uploaded successfully",
	})
}

// GetMedia retrieves media information
// GET /api/media/:id
func (h *MediaHandler) GetMedia(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Media ID is required",
		})
		return
	}

	media, err := h.service.GetMedia(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Media not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"media": media,
	})
}

// DeleteMedia deletes a media file
// DELETE /api/media/:id
func (h *MediaHandler) DeleteMedia(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Media ID is required",
		})
		return
	}

	// First get media to get bucket path
	media, err := h.service.GetMedia(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Media not found",
		})
		return
	}

	// Delete media
	err = h.service.DeleteMedia(c.Request.Context(), id, media.BucketPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete media",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Media deleted successfully",
	})
}

// GenerateSignedURL generates a temporary URL for media access
// POST /api/media/:id/signed-url
func (h *MediaHandler) GenerateSignedURL(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Media ID is required",
		})
		return
	}

	// Get duration from request (optional, default to 1 hour)
	var request struct {
		DurationHours int `json:"duration_hours"`
	}

	// Set default duration
	durationHours := 1
	if err := c.ShouldBindJSON(&request); err == nil && request.DurationHours > 0 {
		durationHours = request.DurationHours
	}

	// Get media to get bucket path
	media, err := h.service.GetMedia(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Media not found",
		})
		return
	}

	// Generate signed URL
	duration := time.Duration(durationHours) * time.Hour
	signedURL, err := h.service.GenerateSignedURL(c.Request.Context(), media.BucketPath, duration)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate signed URL",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"signed_url": signedURL,
		"expires_in": durationHours * 3600, // seconds
	})
}

// GetMediaStats returns media usage statistics
// GET /api/media/stats
func (h *MediaHandler) GetMediaStats(c *gin.Context) {
	stats, err := h.service.GetMediaStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get media statistics",
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// UploadMultipleFiles handles multiple file uploads
// POST /api/media/upload-multiple
func (h *MediaHandler) UploadMultipleFiles(c *gin.Context) {
	// Parse multipart form
	err := c.Request.ParseMultipartForm(50 << 20) // 50MB max for multiple files
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to parse multipart form",
		})
		return
	}

	form, ok := c.Request.MultipartForm.File["files"]
	if !ok || len(form) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No files provided",
		})
		return
	}

	// Get design ID (optional)
	designID := c.PostForm("design_id")

	var uploadResults []map[string]interface{}
	var errors []string

	// Process each file
	for _, fileHeader := range form {
		file, err := fileHeader.Open()
		if err != nil {
			errors = append(errors, "Failed to open file: "+fileHeader.Filename)
			continue
		}

		// Upload file
		media, err := h.service.UploadMedia(c.Request.Context(), file, fileHeader, designID)
		file.Close()

		if err != nil {
			errors = append(errors, "Failed to upload "+fileHeader.Filename+": "+err.Error())
			continue
		}

		uploadResults = append(uploadResults, map[string]interface{}{
			"media_id":  media.ID,
			"url":       media.URL,
			"file_name": media.FileName,
			"size":      media.Size,
		})
	}

	response := gin.H{
		"uploaded_count": len(uploadResults),
		"error_count":    len(errors),
		"uploads":        uploadResults,
	}

	if len(errors) > 0 {
		response["errors"] = errors
	}

	c.JSON(http.StatusOK, response)
}

// ValidateFile validates a file without uploading it
// POST /api/media/validate
func (h *MediaHandler) ValidateFile(c *gin.Context) {
	// Get file from form
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No file provided",
		})
		return
	}
	defer file.Close()

	// Validate file (this would use the same validation logic as upload)
	// For now, we'll do basic validation
	const maxFileSize = 10 * 1024 * 1024 // 10MB
	if header.Size > maxFileSize {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid": false,
			"error": "File size exceeds maximum limit",
		})
		return
	}

	// Check file type
	contentType := header.Header.Get("Content-Type")
	allowedTypes := []string{
		"image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp",
	}

	isValidType := false
	for _, allowedType := range allowedTypes {
		if contentType == allowedType {
			isValidType = true
			break
		}
	}

	if !isValidType {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid":     false,
			"error":     "Unsupported file type",
			"file_type": contentType,
			"allowed":   allowedTypes,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":     true,
		"file_name": header.Filename,
		"file_size": header.Size,
		"file_type": contentType,
		"message":   "File is valid for upload",
	})
}
