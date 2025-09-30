package handlers

import (
	"net/http"

	"love-notes-backend/internal/services"

	"github.com/gin-gonic/gin"
)

// CardHandler handles card viewing and download requests
type CardHandler struct {
	service *services.CardService
}

// NewCardHandler creates a new card handler
func NewCardHandler(service *services.CardService) *CardHandler {
	return &CardHandler{service: service}
}

// GetCard retrieves a card by barcode for viewing
// GET /api/card/:barcode
func (h *CardHandler) GetCard(c *gin.Context) {
	barcode := c.Param("barcode")
	if barcode == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode is required",
		})
		return
	}

	card, err := h.service.GetCard(c.Request.Context(), barcode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"card": card,
	})
}

// DownloadCard handles card download with tracking
// POST /api/card/:barcode/download
func (h *CardHandler) DownloadCard(c *gin.Context) {
	barcode := c.Param("barcode")
	if barcode == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode is required",
		})
		return
	}

	// Get client information for tracking
	clientIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	downloadResponse, err := h.service.DownloadCard(c.Request.Context(), barcode, clientIP, userAgent)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, downloadResponse)
}

// GetDownloadStatus checks the download status of a card
// GET /api/card/:barcode/download-status
func (h *CardHandler) GetDownloadStatus(c *gin.Context) {
	barcode := c.Param("barcode")
	if barcode == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode is required",
		})
		return
	}

	status, err := h.service.GetDownloadStatus(c.Request.Context(), barcode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, status)
}

// PreviewCard returns card information for preview (without tracking)
// GET /api/card/:barcode/preview
func (h *CardHandler) PreviewCard(c *gin.Context) {
	barcode := c.Param("barcode")
	if barcode == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode is required",
		})
		return
	}

	preview, err := h.service.PreviewCard(c.Request.Context(), barcode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, preview)
}

// GetCardStats returns card statistics (admin only)
// GET /api/card/stats
func (h *CardHandler) GetCardStats(c *gin.Context) {
	stats, err := h.service.GetCardStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get card statistics",
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// RefreshCardURLs refreshes signed URLs for a card (admin only)
// POST /api/card/:barcode/refresh-urls
func (h *CardHandler) RefreshCardURLs(c *gin.Context) {
	barcode := c.Param("barcode")
	if barcode == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode is required",
		})
		return
	}

	// First get the card to get its ID
	card, err := h.service.GetCard(c.Request.Context(), barcode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Refresh URLs
	updatedCard, err := h.service.RefreshCardURLs(c.Request.Context(), card.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to refresh URLs",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"card":    updatedCard,
		"message": "URLs refreshed successfully",
	})
}

// ExtendCardExpiry extends the expiry date of a card (admin only)
// POST /api/card/:barcode/extend
func (h *CardHandler) ExtendCardExpiry(c *gin.Context) {
	barcode := c.Param("barcode")
	if barcode == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode is required",
		})
		return
	}

	var request struct {
		AdditionalDays int `json:"additional_days" binding:"required,min=1,max=365"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid additional days (must be between 1 and 365)",
		})
		return
	}

	// First get the card to get its ID
	card, err := h.service.GetCard(c.Request.Context(), barcode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Extend expiry
	updatedCard, err := h.service.ExtendCardExpiry(c.Request.Context(), card.ID, request.AdditionalDays)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to extend card expiry",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"card":           updatedCard,
		"new_expiry":     updatedCard.ExpiresAt,
		"extended_days":  request.AdditionalDays,
		"message":        "Card expiry extended successfully",
	})
}

// IncrementDownloadLimit increases the download limit for a card (admin only)
// POST /api/card/:barcode/increment-downloads
func (h *CardHandler) IncrementDownloadLimit(c *gin.Context) {
	barcode := c.Param("barcode")
	if barcode == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode is required",
		})
		return
	}

	var request struct {
		AdditionalDownloads int `json:"additional_downloads" binding:"required,min=1,max=10"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid additional downloads (must be between 1 and 10)",
		})
		return
	}

	// First get the card to get its ID
	card, err := h.service.GetCard(c.Request.Context(), barcode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Increment download limit
	updatedCard, err := h.service.IncrementDownloadLimit(c.Request.Context(), card.ID, request.AdditionalDownloads)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to increment download limit",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"card":                 updatedCard,
		"new_max_downloads":    updatedCard.MaxDownloads,
		"additional_downloads": request.AdditionalDownloads,
		"message":              "Download limit increased successfully",
	})
}

// CheckCardHealth verifies that a card's resources are accessible (admin only)
// GET /api/card/:barcode/health
func (h *CardHandler) CheckCardHealth(c *gin.Context) {
	barcode := c.Param("barcode")
	if barcode == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode is required",
		})
		return
	}

	// First get the card to get its ID
	card, err := h.service.GetCard(c.Request.Context(), barcode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Check health
	health, err := h.service.CheckCardHealth(c.Request.Context(), card.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to check card health",
		})
		return
	}

	c.JSON(http.StatusOK, health)
}




