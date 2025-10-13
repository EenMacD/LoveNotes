package services

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "image"
    "image/png"
    "encoding/base64"
    "time"

    "love-notes-backend/internal/database"
    "love-notes-backend/internal/models"
    "love-notes-backend/internal/storage"

    "github.com/google/uuid"
    "image/color"
    "strings"
)

// MintService handles card minting operations
type MintService struct {
    db      *database.FirestoreDB
    storage *storage.GCSClient
}

// NewMintService creates a new mint service
func NewMintService(db *database.FirestoreDB, storage *storage.GCSClient) *MintService {
	return &MintService{
		db:      db,
		storage: storage,
	}
}

// MintCard creates a final card from a design
// MintCardWithPreview creates a final card from a design, optionally using a client-rendered PNG (data URL)
func (s *MintService) MintCardWithPreview(ctx context.Context, designID string, clientPreview string) (*models.Card, error) {
    // Get the design
    design, err := s.db.GetDesign(ctx, designID)
    if err != nil {
        return nil, fmt.Errorf("design not found: %w", err)
    }

	// Check if design is already minted
	if design.Metadata.Minted {
		return nil, fmt.Errorf("design is already minted")
	}

	// Validate design
	if err := s.validateDesignForMinting(design); err != nil {
		return nil, fmt.Errorf("design validation failed: %w", err)
	}

	// Get barcode
	barcode, err := s.db.GetBarcodeByCode(ctx, design.BarcodeID)
	if err != nil {
		return nil, fmt.Errorf("barcode not found: %w", err)
	}

    // Determine preview URL: prefer provided client preview if available
    var previewURL string
    objectPath := s.getCardBucketPath(design.BarcodeID)
    uploaded := false
    if clientPreview != "" {
        // Accept data URL (data:image/png;base64,...) or raw base64
        data := clientPreview
        if strings.HasPrefix(data, "data:image/") {
            if comma := strings.Index(data, ","); comma != -1 {
                data = data[comma+1:]
            }
        }
        // Decode base64
        if decoded, decErr := base64.StdEncoding.DecodeString(data); decErr == nil {
            // Try upload
            if upErr := s.storage.UploadFromBytes(ctx, decoded, objectPath, "image/png"); upErr == nil {
                uploaded = true
                if url, signErr := s.storage.GenerateSignedURL(ctx, objectPath, 24*time.Hour); signErr == nil && url != "" {
                    previewURL = url
                } else {
                    // Fallback to inline
                    previewURL = "data:image/png;base64," + data
                }
            } else {
                // Upload failed; fallback to inline
                previewURL = "data:image/png;base64," + data
            }
        }
    }
    if previewURL == "" {
        // Generate server-side preview as a fallback
        var genErr error
        previewURL, genErr = s.generateCardPreview(ctx, design)
        if genErr != nil {
            return nil, fmt.Errorf("failed to generate preview: %w", genErr)
        }
        // If we returned a data URL, upload may have failed; check if object exists
        if strings.HasPrefix(previewURL, "data:") {
            if exists, _ := s.storage.ObjectExists(ctx, objectPath); exists {
                uploaded = true
            }
        } else {
            uploaded = true
        }
    }

	// Create card record
    card := &models.Card{
        ID:            uuid.New().String(),
        BarcodeID:     design.BarcodeID,
        DesignID:      designID,
        PreviewURL:    previewURL,
        DownloadURL:   previewURL, // Same as preview for now
        BucketPath:    objectPath,
        Dimensions:    design.Dimensions,
        DownloadCount: 0,
        MaxDownloads:  1, // Default to 1 download
        CreatedAt:     time.Now(),
        ExpiresAt:     time.Now().AddDate(0, 0, 30), // 30 days from now
    }

	// Save card to database
	if err := s.db.CreateCard(ctx, card); err != nil {
		return nil, fmt.Errorf("failed to create card: %w", err)
	}

	// Mark design as minted
	design.Metadata.Minted = true
	design.UpdatedAt = time.Now()
	if err := s.db.UpdateDesign(ctx, design); err != nil {
		return nil, fmt.Errorf("failed to mark design as minted: %w", err)
	}

    // Mark barcode as minted
    now := time.Now()
    barcode.IsMinted = true
    barcode.MintedAt = &now
    if err := s.db.UpdateBarcode(ctx, barcode); err != nil {
        return nil, fmt.Errorf("failed to mark barcode as minted: %w", err)
    }

    // Delete the editable design only if the artifact is stored
    if uploaded {
        if err := s.db.DeleteDesign(ctx, designID); err != nil {
            // Do not fail minting if cleanup fails; log in real implementation
        }
    }

    return card, nil
}

// Backward compatibility method
func (s *MintService) MintCard(ctx context.Context, designID string) (*models.Card, error) {
    return s.MintCardWithPreview(ctx, designID, "")
}

// GetPreview generates a preview of the design
func (s *MintService) GetPreview(ctx context.Context, designID string) (map[string]interface{}, error) {
	// Get the design
	design, err := s.db.GetDesign(ctx, designID)
	if err != nil {
		return nil, fmt.Errorf("design not found: %w", err)
	}

	// Generate preview URL (temporary)
	previewURL, err := s.generateCardPreview(ctx, design)
	if err != nil {
		return nil, fmt.Errorf("failed to generate preview: %w", err)
	}

	return map[string]interface{}{
		"design_id":   designID,
		"preview_url": previewURL,
		"dimensions":  design.Dimensions,
		"elements":    len(design.Elements),
		"created_at":  design.CreatedAt,
		"updated_at":  design.UpdatedAt,
	}, nil
}

// validateDesignForMinting validates that a design is ready for minting
func (s *MintService) validateDesignForMinting(design *models.Design) error {
	// Check if design has elements
	if len(design.Elements) == 0 {
		return fmt.Errorf("design must have at least one element")
	}

	// Check dimensions
	if design.Dimensions.Width <= 0 || design.Dimensions.Height <= 0 {
		return fmt.Errorf("invalid design dimensions")
	}

	// Validate each element
	for i, element := range design.Elements {
		if err := s.validateElement(element); err != nil {
			return fmt.Errorf("invalid element at index %d: %w", i, err)
		}
	}

	return nil
}

// validateElement validates a design element
func (s *MintService) validateElement(element models.Element) error {
	if element.ID == "" {
		return fmt.Errorf("element must have an ID")
	}

	switch element.Type {
	case "text", "i-text":
		if element.Content == nil {
			return fmt.Errorf("text element must have content")
		}
		if text, ok := element.Content["text"].(string); !ok || text == "" {
			return fmt.Errorf("text element must have text content")
		}
	case "image":
		if element.Content == nil {
			return fmt.Errorf("image element must have content")
		}
		if src, ok := element.Content["src"].(string); !ok || src == "" {
			return fmt.Errorf("image element must have src")
		}
	case "rect", "circle":
		// Basic validation for shapes
		if element.Size.Width <= 0 || element.Size.Height <= 0 {
			return fmt.Errorf("shape element must have valid size")
		}
	default:
		return fmt.Errorf("unsupported element type: %s", element.Type)
	}

	return nil
}

// generateCardPreview generates a preview image of the card
func (s *MintService) generateCardPreview(ctx context.Context, design *models.Design) (string, error) {
	// For this MVP, we'll create a simple preview image
	// In a production system, this would render the actual design
	
	// Create a simple preview image
	img := s.createSimplePreview(design)

	// Convert image to PNG bytes
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("failed to encode image: %w", err)
	}

    objectPath := s.getCardBucketPath(design.BarcodeID)
    if err := s.storage.UploadFromBytes(ctx, buf.Bytes(), objectPath, "image/png"); err != nil {
        // Fallback: return a data URL when storage is unavailable
        encoded := base64.StdEncoding.EncodeToString(buf.Bytes())
        return "data:image/png;base64," + encoded, nil
    }

    // Prefer a signed URL when possible; otherwise fall back to data URL
    if url, err := s.storage.GenerateSignedURL(ctx, objectPath, 24*time.Hour); err == nil && url != "" {
        return url, nil
    }

    // Final fallback: inline data URL to keep previews working in development
    encoded := base64.StdEncoding.EncodeToString(buf.Bytes())
    return "data:image/png;base64," + encoded, nil
}

// createSimplePreview creates a simple preview image
func (s *MintService) createSimplePreview(design *models.Design) image.Image {
    // Minimal preview: fill background based on design to avoid a "blank" image
    width := design.Dimensions.Width
    height := design.Dimensions.Height
    if width <= 0 { width = 400 }
    if height <= 0 { height = 600 }

    img := image.NewRGBA(image.Rect(0, 0, width, height))

    // Determine background color
    var bg color.Color = image.White
    if strings.EqualFold(design.Background.Type, "color") && design.Background.Value != "" {
        if c, ok := parseHexColor(design.Background.Value); ok {
            bg = c
        }
    }

    // Fill background
    for y := 0; y < height; y++ {
        for x := 0; x < width; x++ {
            img.Set(x, y, bg)
        }
    }

    return img
}

// parseHexColor parses #RRGGBB or #RGB into a color.NRGBA
func parseHexColor(s string) (color.NRGBA, bool) {
    s = strings.TrimSpace(s)
    if strings.HasPrefix(s, "#") {
        s = s[1:]
    }
    var r, g, b uint8
    switch len(s) {
    case 6:
        var rv, gv, bv uint64
        _, err := fmt.Sscanf(s, "%02x%02x%02x", &rv, &gv, &bv)
        if err != nil { return color.NRGBA{}, false }
        r, g, b = uint8(rv), uint8(gv), uint8(bv)
    case 3:
        var r1, g1, b1 uint64
        _, err := fmt.Sscanf(s, "%1x%1x%1x", &r1, &g1, &b1)
        if err != nil { return color.NRGBA{}, false }
        r, g, b = uint8(r1*17), uint8(g1*17), uint8(b1*17)
    default:
        return color.NRGBA{}, false
    }
    return color.NRGBA{R: r, G: g, B: b, A: 255}, true
}

// getCardBucketPath generates the storage path for a card
func (s *MintService) getCardBucketPath(barcodeID string) string {
	timestamp := time.Now().Format("2006/01/02")
	return fmt.Sprintf("cards/%s/%s.png", timestamp, barcodeID)
}

// RenderDesignToImage renders a design to an actual image (placeholder)
func (s *MintService) RenderDesignToImage(ctx context.Context, design *models.Design) ([]byte, error) {
	// This is a placeholder for actual image rendering
	// In production, this would use a graphics library to render:
	// - Background (color/gradient/image)
	// - Text elements with fonts, colors, etc.
	// - Image elements
	// - Shape elements
	
	// For now, return a simple PNG
	img := s.createSimplePreview(design)
	
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("failed to encode image: %w", err)
	}
	
	return buf.Bytes(), nil
}

// GenerateHighResImage generates a high-resolution version of the card
func (s *MintService) GenerateHighResImage(ctx context.Context, designID string, scale float64) (string, error) {
	design, err := s.db.GetDesign(ctx, designID)
	if err != nil {
		return "", fmt.Errorf("design not found: %w", err)
	}

	// Scale dimensions
	scaledWidth := int(float64(design.Dimensions.Width) * scale)
	scaledHeight := int(float64(design.Dimensions.Height) * scale)

	// Create scaled design
	scaledDesign := *design
	scaledDesign.Dimensions.Width = scaledWidth
	scaledDesign.Dimensions.Height = scaledHeight

	// Generate high-res image
	imageData, err := s.RenderDesignToImage(ctx, &scaledDesign)
	if err != nil {
		return "", fmt.Errorf("failed to render high-res image: %w", err)
	}

	// Upload to storage
	objectPath := fmt.Sprintf("cards/highres/%s_%.1fx.png", design.BarcodeID, scale)
	if err := s.storage.UploadFromBytes(ctx, imageData, objectPath, "image/png"); err != nil {
		return "", fmt.Errorf("failed to upload high-res image: %w", err)
	}

	// Generate signed URL
	signedURL, err := s.storage.GenerateSignedURL(ctx, objectPath, 24*time.Hour)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return signedURL, nil
}

// ExportDesignData exports design data as JSON
func (s *MintService) ExportDesignData(ctx context.Context, designID string) ([]byte, error) {
	design, err := s.db.GetDesign(ctx, designID)
	if err != nil {
		return nil, fmt.Errorf("design not found: %w", err)
	}

	// Convert to JSON
	jsonData, err := json.MarshalIndent(design, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal design: %w", err)
	}

	return jsonData, nil
}

// GetMintStats returns minting statistics
func (s *MintService) GetMintStats(ctx context.Context) (map[string]interface{}, error) {
	stats, err := s.db.GetStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	return map[string]interface{}{
		"total_minted":    stats.MintedCards,
		"active_cards":    stats.ActiveCards,
		"expired_cards":   stats.ExpiredCards,
		"total_downloads": stats.TotalDownloads,
	}, nil
}
