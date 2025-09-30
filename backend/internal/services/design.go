package services

import (
	"context"
	"fmt"
	"time"

	"love-notes-backend/internal/database"
	"love-notes-backend/internal/models"

	"github.com/google/uuid"
)

// DesignService handles card design operations
type DesignService struct {
	db *database.FirestoreDB
}

// NewDesignService creates a new design service
func NewDesignService(db *database.FirestoreDB) *DesignService {
	return &DesignService{db: db}
}

// CreateDesign creates a new design for a barcode
func (s *DesignService) CreateDesign(ctx context.Context, barcodeID string) (*models.Design, error) {
	// Verify barcode exists and is valid
	barcode, err := s.db.GetBarcodeByCode(ctx, barcodeID)
	if err != nil {
		return nil, fmt.Errorf("invalid barcode: %w", err)
	}

	// Check if barcode is already used or minted
	if barcode.IsMinted {
		return nil, fmt.Errorf("barcode is already minted")
	}

	// Check if design already exists for this barcode
	existingDesign, err := s.db.GetDesignByBarcodeID(ctx, barcodeID)
	if err == nil && existingDesign != nil {
		// Design already exists, return it
		return existingDesign, nil
	}

	// Create new design with default values
	design := &models.Design{
		ID:        uuid.New().String(),
		BarcodeID: barcodeID,
		Elements:  []models.Element{},
		Background: models.Background{
			Type:  "color",
			Value: "#ffffff",
		},
		Dimensions: models.Dimensions{
			Width:  400,
			Height: 600,
		},
		Metadata: models.DesignMeta{
			Version: 1,
			Minted:  false,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Save to database
	if err := s.db.CreateDesign(ctx, design); err != nil {
		return nil, fmt.Errorf("failed to create design: %w", err)
	}

	return design, nil
}

// GetDesign retrieves a design by ID
func (s *DesignService) GetDesign(ctx context.Context, id string) (*models.Design, error) {
	return s.db.GetDesign(ctx, id)
}

// GetDesignByBarcodeID retrieves a design by barcode ID
func (s *DesignService) GetDesignByBarcodeID(ctx context.Context, barcodeID string) (*models.Design, error) {
	return s.db.GetDesignByBarcodeID(ctx, barcodeID)
}

// UpdateDesign updates an existing design
func (s *DesignService) UpdateDesign(ctx context.Context, id string, updates *models.UpdateDesignRequest) (*models.Design, error) {
	// Get existing design
	design, err := s.db.GetDesign(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("design not found: %w", err)
	}

	// Check if design is already minted
	if design.Metadata.Minted {
		return nil, fmt.Errorf("cannot update minted design")
	}

	// Apply updates
	if updates.Elements != nil {
		design.Elements = updates.Elements
	}
	if updates.Background.Type != "" {
		design.Background = updates.Background
	}
	if updates.Dimensions.Width > 0 && updates.Dimensions.Height > 0 {
		design.Dimensions = updates.Dimensions
	}

	// Increment version and update timestamp
	design.Metadata.Version++
	design.UpdatedAt = time.Now()

	// Save updated design
	if err := s.db.UpdateDesign(ctx, design); err != nil {
		return nil, fmt.Errorf("failed to update design: %w", err)
	}

	return design, nil
}

// DeleteDesign deletes a design
func (s *DesignService) DeleteDesign(ctx context.Context, id string) error {
	// Get design to check if it's minted
	design, err := s.db.GetDesign(ctx, id)
	if err != nil {
		return fmt.Errorf("design not found: %w", err)
	}

	// Don't allow deletion of minted designs
	if design.Metadata.Minted {
		return fmt.Errorf("cannot delete minted design")
	}

	// Delete the design
	if err := s.db.DeleteDesign(ctx, id); err != nil {
		return fmt.Errorf("failed to delete design: %w", err)
	}

	return nil
}

// AddElement adds an element to a design
func (s *DesignService) AddElement(ctx context.Context, designID string, element models.Element) (*models.Design, error) {
	// Get existing design
	design, err := s.db.GetDesign(ctx, designID)
	if err != nil {
		return nil, fmt.Errorf("design not found: %w", err)
	}

	// Check if design is minted
	if design.Metadata.Minted {
		return nil, fmt.Errorf("cannot modify minted design")
	}

	// Generate ID for new element if not provided
	if element.ID == "" {
		element.ID = uuid.New().String()
	}

	// Set default visibility
	if !element.Visible {
		element.Visible = true
	}

	// Add element to design
	design.Elements = append(design.Elements, element)
	design.Metadata.Version++
	design.UpdatedAt = time.Now()

	// Save updated design
	if err := s.db.UpdateDesign(ctx, design); err != nil {
		return nil, fmt.Errorf("failed to update design: %w", err)
	}

	return design, nil
}

// UpdateElement updates a specific element in a design
func (s *DesignService) UpdateElement(ctx context.Context, designID, elementID string, updates map[string]interface{}) (*models.Design, error) {
	// Get existing design
	design, err := s.db.GetDesign(ctx, designID)
	if err != nil {
		return nil, fmt.Errorf("design not found: %w", err)
	}

	// Check if design is minted
	if design.Metadata.Minted {
		return nil, fmt.Errorf("cannot modify minted design")
	}

	// Find and update the element
	elementFound := false
	for i, element := range design.Elements {
		if element.ID == elementID {
			// Apply updates to element
			if position, ok := updates["position"].(models.Position); ok {
				design.Elements[i].Position = position
			}
			if size, ok := updates["size"].(models.Size); ok {
				design.Elements[i].Size = size
			}
			if style, ok := updates["style"].(map[string]interface{}); ok {
				if design.Elements[i].Style == nil {
					design.Elements[i].Style = make(map[string]interface{})
				}
				for key, value := range style {
					design.Elements[i].Style[key] = value
				}
			}
			if content, ok := updates["content"].(map[string]interface{}); ok {
				if design.Elements[i].Content == nil {
					design.Elements[i].Content = make(map[string]interface{})
				}
				for key, value := range content {
					design.Elements[i].Content[key] = value
				}
			}
			if visible, ok := updates["visible"].(bool); ok {
				design.Elements[i].Visible = visible
			}
			
			elementFound = true
			break
		}
	}

	if !elementFound {
		return nil, fmt.Errorf("element not found")
	}

	// Update version and timestamp
	design.Metadata.Version++
	design.UpdatedAt = time.Now()

	// Save updated design
	if err := s.db.UpdateDesign(ctx, design); err != nil {
		return nil, fmt.Errorf("failed to update design: %w", err)
	}

	return design, nil
}

// RemoveElement removes an element from a design
func (s *DesignService) RemoveElement(ctx context.Context, designID, elementID string) (*models.Design, error) {
	// Get existing design
	design, err := s.db.GetDesign(ctx, designID)
	if err != nil {
		return nil, fmt.Errorf("design not found: %w", err)
	}

	// Check if design is minted
	if design.Metadata.Minted {
		return nil, fmt.Errorf("cannot modify minted design")
	}

	// Find and remove the element
	newElements := make([]models.Element, 0, len(design.Elements))
	elementFound := false
	
	for _, element := range design.Elements {
		if element.ID != elementID {
			newElements = append(newElements, element)
		} else {
			elementFound = true
		}
	}

	if !elementFound {
		return nil, fmt.Errorf("element not found")
	}

	// Update design
	design.Elements = newElements
	design.Metadata.Version++
	design.UpdatedAt = time.Now()

	// Save updated design
	if err := s.db.UpdateDesign(ctx, design); err != nil {
		return nil, fmt.Errorf("failed to update design: %w", err)
	}

	return design, nil
}

// ValidateDesign validates a design for minting
func (s *DesignService) ValidateDesign(ctx context.Context, designID string) error {
	design, err := s.db.GetDesign(ctx, designID)
	if err != nil {
		return fmt.Errorf("design not found: %w", err)
	}

	// Check if design is already minted
	if design.Metadata.Minted {
		return fmt.Errorf("design is already minted")
	}

	// Check if design has at least one element
	if len(design.Elements) == 0 {
		return fmt.Errorf("design must have at least one element")
	}

	// Validate each element
	for i, element := range design.Elements {
		if err := s.validateElement(element); err != nil {
			return fmt.Errorf("invalid element at index %d: %w", i, err)
		}
	}

	// Validate dimensions
	if design.Dimensions.Width <= 0 || design.Dimensions.Height <= 0 {
		return fmt.Errorf("invalid dimensions")
	}

	return nil
}

// validateElement validates a single design element
func (s *DesignService) validateElement(element models.Element) error {
	// Check required fields
	if element.ID == "" {
		return fmt.Errorf("element ID is required")
	}
	if element.Type == "" {
		return fmt.Errorf("element type is required")
	}

	// Validate based on element type
	switch element.Type {
	case "text", "i-text":
		if element.Content == nil {
			return fmt.Errorf("text element must have content")
		}
		if text, ok := element.Content["text"].(string); !ok || text == "" {
			return fmt.Errorf("text element must have non-empty text content")
		}
	case "image":
		if element.Content == nil {
			return fmt.Errorf("image element must have content")
		}
		if src, ok := element.Content["src"].(string); !ok || src == "" {
			return fmt.Errorf("image element must have src")
		}
	case "rect", "circle":
		// Shape elements should have style information
		if element.Style == nil {
			return fmt.Errorf("shape element must have style")
		}
	default:
		return fmt.Errorf("unsupported element type: %s", element.Type)
	}

	// Validate position
	if element.Position.X < 0 || element.Position.Y < 0 {
		return fmt.Errorf("element position cannot be negative")
	}

	// Validate size
	if element.Size.Width <= 0 || element.Size.Height <= 0 {
		return fmt.Errorf("element size must be positive")
	}

	return nil
}

// MarkDesignMinted marks a design as minted
func (s *DesignService) MarkDesignMinted(ctx context.Context, designID string) error {
	design, err := s.db.GetDesign(ctx, designID)
	if err != nil {
		return fmt.Errorf("design not found: %w", err)
	}

	// Mark as minted
	design.Metadata.Minted = true
	design.UpdatedAt = time.Now()

	// Save updated design
	if err := s.db.UpdateDesign(ctx, design); err != nil {
		return fmt.Errorf("failed to update design: %w", err)
	}

	return nil
}

// CloneDesign creates a copy of an existing design with a new barcode
func (s *DesignService) CloneDesign(ctx context.Context, sourceDesignID, newBarcodeID string) (*models.Design, error) {
	// Get source design
	sourceDesign, err := s.db.GetDesign(ctx, sourceDesignID)
	if err != nil {
		return nil, fmt.Errorf("source design not found: %w", err)
	}

	// Create new design with copied data
	newDesign := &models.Design{
		ID:         uuid.New().String(),
		BarcodeID:  newBarcodeID,
		Elements:   make([]models.Element, len(sourceDesign.Elements)),
		Background: sourceDesign.Background,
		Dimensions: sourceDesign.Dimensions,
		Metadata: models.DesignMeta{
			Version: 1,
			Minted:  false,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Copy elements with new IDs
	for i, element := range sourceDesign.Elements {
		newElement := element
		newElement.ID = uuid.New().String()
		newDesign.Elements[i] = newElement
	}

	// Save new design
	if err := s.db.CreateDesign(ctx, newDesign); err != nil {
		return nil, fmt.Errorf("failed to create cloned design: %w", err)
	}

	return newDesign, nil
}




