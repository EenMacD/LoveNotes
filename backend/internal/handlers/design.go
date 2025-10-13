package handlers

import (
	"net/http"

	"love-notes-backend/internal/models"
	"love-notes-backend/internal/services"

	"github.com/gin-gonic/gin"
)

// DesignHandler handles design-related HTTP requests
type DesignHandler struct {
	service *services.DesignService
}

// NewDesignHandler creates a new design handler
func NewDesignHandler(service *services.DesignService) *DesignHandler {
	return &DesignHandler{service: service}
}

// CreateDesign creates a new design
// POST /api/design
func (h *DesignHandler) CreateDesign(c *gin.Context) {
	var request models.CreateDesignRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}

	design, err := h.service.CreateDesign(c.Request.Context(), request.BarcodeID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"design":    design,
		"design_id": design.ID,
	})
}

// GetDesign retrieves a design by ID
// GET /api/design/:id
func (h *DesignHandler) GetDesign(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID is required",
		})
		return
	}

    // Try to get by design ID first
    design, err := h.service.GetDesign(c.Request.Context(), id)
    if err != nil {
        // If not found by ID, try to get by barcode ID
        design, err = h.service.GetDesignByBarcodeID(c.Request.Context(), id)
        if err != nil {
            c.JSON(http.StatusNotFound, gin.H{
                "error": "Design not found",
            })
            return
        }
    }

    // If the design is already minted, do not expose it
    if design.Metadata.Minted {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Design not found",
        })
        return
    }

	c.JSON(http.StatusOK, gin.H{
		"design": design,
	})
}

// UpdateDesign updates an existing design
// PUT /api/design/:id
func (h *DesignHandler) UpdateDesign(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID is required",
		})
		return
	}

	var request models.UpdateDesignRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}

	design, err := h.service.UpdateDesign(c.Request.Context(), id, &request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"design": design,
	})
}

// DeleteDesign deletes a design
// DELETE /api/design/:id
func (h *DesignHandler) DeleteDesign(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID is required",
		})
		return
	}

	err := h.service.DeleteDesign(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Design deleted successfully",
	})
}

// AddElement adds an element to a design
// POST /api/design/:id/elements
func (h *DesignHandler) AddElement(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID is required",
		})
		return
	}

	var element models.Element
	if err := c.ShouldBindJSON(&element); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid element data",
		})
		return
	}

	design, err := h.service.AddElement(c.Request.Context(), id, element)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"design": design,
	})
}

// UpdateElement updates a specific element in a design
// PUT /api/design/:id/elements/:elementId
func (h *DesignHandler) UpdateElement(c *gin.Context) {
	id := c.Param("id")
	elementID := c.Param("elementId")
	if id == "" || elementID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID and Element ID are required",
		})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid update data",
		})
		return
	}

	design, err := h.service.UpdateElement(c.Request.Context(), id, elementID, updates)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"design": design,
	})
}

// RemoveElement removes an element from a design
// DELETE /api/design/:id/elements/:elementId
func (h *DesignHandler) RemoveElement(c *gin.Context) {
	id := c.Param("id")
	elementID := c.Param("elementId")
	if id == "" || elementID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID and Element ID are required",
		})
		return
	}

	design, err := h.service.RemoveElement(c.Request.Context(), id, elementID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"design": design,
	})
}

// ValidateDesign validates a design for minting
// POST /api/design/:id/validate
func (h *DesignHandler) ValidateDesign(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID is required",
		})
		return
	}

	err := h.service.ValidateDesign(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid": false,
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":   true,
		"message": "Design is valid for minting",
	})
}

// CloneDesign creates a copy of an existing design
// POST /api/design/:id/clone
func (h *DesignHandler) CloneDesign(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Design ID is required",
		})
		return
	}

	var request struct {
		NewBarcodeID string `json:"new_barcode_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "New barcode ID is required",
		})
		return
	}

	newDesign, err := h.service.CloneDesign(c.Request.Context(), id, request.NewBarcodeID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"design":    newDesign,
		"design_id": newDesign.ID,
		"message":   "Design cloned successfully",
	})
}



