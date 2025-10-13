package handlers

import (
	"net/http"

	"love-notes-backend/internal/services"

	"github.com/gin-gonic/gin"
)

// MintHandler handles minting-related HTTP requests
type MintHandler struct {
    service *services.MintService
}

// NewMintHandler creates a new mint handler
func NewMintHandler(service *services.MintService) *MintHandler {
	return &MintHandler{service: service}
}

// MintCard mints a card from a design
// POST /api/mint/:designId
func (h *MintHandler) MintCard(c *gin.Context) {
    designID := c.Param("designId")
    if designID == "" {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Design ID is required",
        })
        return
    }

    // Optional client-provided preview (data URL)
    var request struct {
        ClientPreview string `json:"client_preview"`
    }
    // Ignore bind error if body is empty or invalid JSON; preview is optional
    _ = c.ShouldBindJSON(&request)

    card, err := h.service.MintCardWithPreview(c.Request.Context(), designID, request.ClientPreview)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

	c.JSON(http.StatusCreated, gin.H{
		"card_id":     card.ID,
		"preview_url": card.PreviewURL,
		"barcode_id":  card.BarcodeID,
		"expires_at":  card.ExpiresAt,
		"message":     "Card minted successfully",
	})
}

// GetPreview generates a preview of the design
// GET /api/mint/preview/:designId
func (h *MintHandler) GetPreview(c *gin.Context) {
	designID := c.Param("designId")
	if designID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID is required",
		})
		return
	}

	preview, err := h.service.GetPreview(c.Request.Context(), designID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, preview)
}

// GenerateHighResImage generates a high-resolution version of the card
// POST /api/mint/:designId/high-res
func (h *MintHandler) GenerateHighResImage(c *gin.Context) {
	designID := c.Param("designId")
	if designID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID is required",
		})
		return
	}

	var request struct {
		Scale float64 `json:"scale" binding:"required,min=1,max=5"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid scale value (must be between 1 and 5)",
		})
		return
	}

	highResURL, err := h.service.GenerateHighResImage(c.Request.Context(), designID, request.Scale)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate high-resolution image",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"high_res_url": highResURL,
		"scale":        request.Scale,
		"message":      "High-resolution image generated successfully",
	})
}

// ExportDesignData exports design data as JSON
// GET /api/mint/:designId/export
func (h *MintHandler) ExportDesignData(c *gin.Context) {
	designID := c.Param("designId")
	if designID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID is required",
		})
		return
	}

	jsonData, err := h.service.ExportDesignData(c.Request.Context(), designID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Set headers for file download
	c.Header("Content-Type", "application/json")
	c.Header("Content-Disposition", "attachment; filename=design_"+designID+".json")
	c.Data(http.StatusOK, "application/json", jsonData)
}

// GetMintStats returns minting statistics
// GET /api/mint/stats
func (h *MintHandler) GetMintStats(c *gin.Context) {
	stats, err := h.service.GetMintStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get minting statistics",
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// ValidateDesignForMinting validates if a design is ready for minting
// POST /api/mint/:designId/validate
func (h *MintHandler) ValidateDesignForMinting(c *gin.Context) {
	designID := c.Param("designId")
	if designID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID is required",
		})
		return
	}

	// This would use a validation method in the mint service
	// For now, we'll call the preview method to check if the design exists
	_, err := h.service.GetPreview(c.Request.Context(), designID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid": false,
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":   true,
		"message": "Design is ready for minting",
	})
}



