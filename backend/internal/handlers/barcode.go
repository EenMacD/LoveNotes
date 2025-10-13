package handlers

import (
	"fmt"
	"net/http"

	"love-notes-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
)

// BarcodeHandler handles barcode-related HTTP requests
type BarcodeHandler struct {
	service *services.BarcodeService
}

// NewBarcodeHandler creates a new barcode handler
func NewBarcodeHandler(service *services.BarcodeService) *BarcodeHandler {
	return &BarcodeHandler{service: service}
}

// ValidateBarcode validates a barcode
// GET /api/barcode/validate/:code
func (h *BarcodeHandler) ValidateBarcode(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode is required",
		})
		return
	}

	response, err := h.service.ValidateBarcode(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to validate barcode",
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// MarkBarcodeUsed marks a barcode as used
// POST /api/barcode/mark-used/:code
func (h *BarcodeHandler) MarkBarcodeUsed(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode is required",
		})
		return
	}

	err := h.service.MarkBarcodeUsed(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Barcode marked as used",
	})
}

// GenerateBarcode generates a new barcode (admin only)
// POST /api/barcode/generate
func (h *BarcodeHandler) GenerateBarcode(c *gin.Context) {
	barcode, err := h.service.GenerateBarcode(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate barcode",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"barcode": barcode,
	})
}

// BatchGenerateBarcodes generates multiple barcodes (admin only)
// POST /api/barcode/generate-batch
func (h *BarcodeHandler) BatchGenerateBarcodes(c *gin.Context) {
	var request struct {
		Count int `json:"count" binding:"required,min=1,max=1000"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}

	barcodes, err := h.service.BatchGenerateBarcodes(c.Request.Context(), request.Count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate barcodes",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"barcodes": barcodes,
		"count":    len(barcodes),
	})
}

// GetBarcodeStats returns barcode statistics (admin only)
// GET /api/barcode/stats
func (h *BarcodeHandler) GetBarcodeStats(c *gin.Context) {
	stats, err := h.service.GetBarcodeStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get barcode statistics",
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GenerateQRCode generates a QR code directly from a barcode
// GET /api/barcode/qr/:code
func (h *BarcodeHandler) GenerateQRCode(c *gin.Context) {
    code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode code is required",
		})
		return
	}

    // Validate that the barcode exists
    bc, err := h.service.GetBarcodeByCode(c.Request.Context(), code)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Barcode not found",
        })
        return
    }

    // Resolve target URL: viewer if minted, designer otherwise
    targetURL := h.service.DesignURL(code)
    if bc != nil && bc.IsMinted {
        targetURL = h.service.FrontendBaseURL() + "/view/" + code
    }

    // Generate QR code as PNG with the full URL
    qrCode, err := qrcode.Encode(targetURL, qrcode.Medium, 256)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to generate QR code",
        })
        return
    }

	// Set headers for PNG response
	c.Header("Content-Type", "image/png")
	c.Header("Content-Disposition", "inline; filename=\"qr-code.png\"")
	c.Data(http.StatusOK, "image/png", qrCode)
}

// GenerateQRCodeWithBarcode generates a barcode and returns both the barcode and QR code
// POST /api/barcode/generate-with-qr
func (h *BarcodeHandler) GenerateQRCodeWithBarcode(c *gin.Context) {
	// Generate a new barcode (now includes QR code)
	barcode, err := h.service.GenerateBarcode(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate barcode",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"barcode": barcode,
		"message": "Barcode and QR code generated successfully",
	})
}

// DisplayQRCode displays a QR code for a barcode
// GET /api/barcode/display/:code
func (h *BarcodeHandler) DisplayQRCode(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Barcode code is required",
		})
		return
	}

    // Validate barcode exists
    if _, err := h.service.GetBarcodeByCode(c.Request.Context(), code); err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Barcode not found",
        })
        return
    }

	// Return HTML page with QR code
	frontendBase := h.service.FrontendBaseURL()

    html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>QR Code - %s</title>
    <style>
        body { 
            font-family: Arial, sans-serif; 
            text-align: center; 
            padding: 50px;
            background: linear-gradient(135deg, #667eea 0%%, #764ba2 100%%);
            color: white;
            margin: 0;
        }
        .container {
            background: rgba(255, 255, 255, 0.1);
            backdrop-filter: blur(10px);
            border-radius: 20px;
            padding: 40px;
            max-width: 500px;
            margin: 0 auto;
            box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
        }
        h1 { margin-bottom: 30px; }
        .qr-container {
            background: white;
            padding: 20px;
            border-radius: 15px;
            margin: 20px 0;
        }
        .barcode-info {
            background: rgba(255, 255, 255, 0.2);
            padding: 15px;
            border-radius: 10px;
            margin: 20px 0;
            font-family: monospace;
            font-size: 1.2em;
        }
        .instructions {
            background: rgba(255, 255, 255, 0.1);
            padding: 20px;
            border-radius: 10px;
            margin: 20px 0;
            text-align: left;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🎁 Love Notes QR Code</h1>
        
        <div class="qr-container">
            <img src="/api/barcode/qr/%s" alt="QR Code" style="max-width: 300px;">
        </div>
        
        <div class="barcode-info">
            <strong>Barcode:</strong> %s
        </div>
        
        <div class="instructions">
            <h3>📱 How to Use:</h3>
            <ol>
                <li>Open your phone browser</li>
                <li>Go to <code>%s</code></li>
                <li>Scan this QR code with your camera</li>
                <li>Design and mint your card!</li>
            </ol>
        </div>
    </div>
</body>
</html>`, code, code, code, frontendBase)

	c.Header("Content-Type", "text/html")
	c.String(http.StatusOK, html)
}
