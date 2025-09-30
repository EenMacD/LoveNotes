package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
	"time"

	"love-notes-backend/internal/database"
	"love-notes-backend/internal/models"

	"github.com/google/uuid"
	"github.com/skip2/go-qrcode"
)

// BarcodeService handles barcode operations
type BarcodeService struct {
	db              *database.FirestoreDB
	frontendBaseURL string
}

// NewBarcodeService creates a new barcode service
func NewBarcodeService(db *database.FirestoreDB, frontendBaseURL string) *BarcodeService {
	baseURL := strings.TrimRight(frontendBaseURL, "/")
	if baseURL == "" {
		baseURL = "http://localhost:3000"
	}

	return &BarcodeService{
		db:              db,
		frontendBaseURL: baseURL,
	}
}

// GenerateBarcode generates a new unique barcode with QR code
func (s *BarcodeService) GenerateBarcode(ctx context.Context) (*models.Barcode, error) {
	// Generate a unique barcode code
	code, err := s.generateUniqueCode(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to generate unique code: %w", err)
	}

	// Generate QR code
	qrCode, err := s.generateQRCode(code)
	if err != nil {
		return nil, fmt.Errorf("failed to generate QR code: %w", err)
	}

	// Create barcode record
	barcode := &models.Barcode{
		ID:        uuid.New().String(),
		Code:      code,
		QRCode:    qrCode,
		IsUsed:    false,
		IsMinted:  false,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().AddDate(0, 0, 365), // Expire after 1 year if unused
	}

	// Save to database
	if err := s.db.CreateBarcode(ctx, barcode); err != nil {
		return nil, fmt.Errorf("failed to create barcode: %w", err)
	}

	return barcode, nil
}

// ValidateBarcode validates a barcode and returns its status
func (s *BarcodeService) ValidateBarcode(ctx context.Context, code string) (*models.ValidateBarcodeResponse, error) {
	// Get barcode from database
	barcode, err := s.db.GetBarcodeByCode(ctx, code)
	if err != nil {
		return &models.ValidateBarcodeResponse{
			Valid:   false,
			Minted:  false,
			Message: "Barcode not found",
		}, nil
	}

	// Check if barcode has expired
	if time.Now().After(barcode.ExpiresAt) {
		return &models.ValidateBarcodeResponse{
			Valid:   false,
			Minted:  barcode.IsMinted,
			Message: "Barcode has expired",
		}, nil
	}

	// Check if barcode is already minted
	if barcode.IsMinted {
		return &models.ValidateBarcodeResponse{
			Valid:   true,
			Minted:  true,
			Message: "Card is already minted and ready to view",
		}, nil
	}

	// Check if barcode is already used (should not happen in normal flow)
	if barcode.IsUsed {
		return &models.ValidateBarcodeResponse{
			Valid:   false,
			Minted:  false,
			Message: "Barcode has been used but not minted",
		}, nil
	}

	// Barcode is valid and ready for use
	return &models.ValidateBarcodeResponse{
		Valid:   true,
		Minted:  false,
		Message: "Barcode is valid and ready for design",
	}, nil
}

// MarkBarcodeUsed marks a barcode as used when design starts
func (s *BarcodeService) MarkBarcodeUsed(ctx context.Context, code string) error {
	// Get barcode from database
	barcode, err := s.db.GetBarcodeByCode(ctx, code)
	if err != nil {
		return fmt.Errorf("barcode not found: %w", err)
	}

	// Check if barcode is valid for use
	if !barcode.IsValid() {
		return fmt.Errorf("barcode is not valid for use")
	}

	// Mark as used
	now := time.Now()
	barcode.IsUsed = true
	barcode.UsedAt = &now

	// Update in database
	if err := s.db.UpdateBarcode(ctx, barcode); err != nil {
		return fmt.Errorf("failed to update barcode: %w", err)
	}

	return nil
}

// MarkBarcodeMinted marks a barcode as minted when card is created
func (s *BarcodeService) MarkBarcodeMinted(ctx context.Context, code string) error {
	// Get barcode from database
	barcode, err := s.db.GetBarcodeByCode(ctx, code)
	if err != nil {
		return fmt.Errorf("barcode not found: %w", err)
	}

	// Mark as minted
	now := time.Now()
	barcode.IsMinted = true
	barcode.MintedAt = &now

	// Ensure it's also marked as used
	if !barcode.IsUsed {
		barcode.IsUsed = true
		if barcode.UsedAt == nil {
			barcode.UsedAt = &now
		}
	}

	// Update in database
	if err := s.db.UpdateBarcode(ctx, barcode); err != nil {
		return fmt.Errorf("failed to update barcode: %w", err)
	}

	return nil
}

// GetBarcodeByCode retrieves a barcode by its code
func (s *BarcodeService) GetBarcodeByCode(ctx context.Context, code string) (*models.Barcode, error) {
	return s.db.GetBarcodeByCode(ctx, code)
}

// generateUniqueCode generates a unique barcode code
func (s *BarcodeService) generateUniqueCode(ctx context.Context) (string, error) {
	const maxAttempts = 10

	for attempt := 0; attempt < maxAttempts; attempt++ {
		// Generate a random code
		code, err := s.generateRandomCode()
		if err != nil {
			return "", err
		}

		// Check if code already exists
		_, err = s.db.GetBarcodeByCode(ctx, code)
		if err != nil {
			// Code doesn't exist, we can use it
			return code, nil
		}

		// Code exists, try again
	}

	return "", fmt.Errorf("failed to generate unique code after %d attempts", maxAttempts)
}

// generateRandomCode generates a random alphanumeric code
func (s *BarcodeService) generateRandomCode() (string, error) {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const codeLength = 12

	code := make([]byte, codeLength)
	for i := range code {
		randomIndex, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", fmt.Errorf("failed to generate random number: %w", err)
		}
		code[i] = charset[randomIndex.Int64()]
	}

	// Format as XXX-XXX-XXX-XXX for better readability
	formattedCode := fmt.Sprintf("%s-%s-%s-%s",
		string(code[0:3]),
		string(code[3:6]),
		string(code[6:9]),
		string(code[9:12]))

	return formattedCode, nil
}

// generateQRCode generates a QR code as base64 string
func (s *BarcodeService) generateQRCode(code string) (string, error) {
	// Create the full URL for the design page
	designURL := s.DesignURL(code)

	// Generate QR code as PNG bytes with the URL
	qrCodeBytes, err := qrcode.Encode(designURL, qrcode.Medium, 256)
	if err != nil {
		return "", fmt.Errorf("failed to encode QR code: %w", err)
	}

	// Convert to base64
	base64QR := base64.StdEncoding.EncodeToString(qrCodeBytes)

	// Return as data URL for easy display
	return "data:image/png;base64," + base64QR, nil
}

// DesignURL returns the full frontend URL for a barcode design page.
func (s *BarcodeService) DesignURL(code string) string {
	return fmt.Sprintf("%s/design/%s", s.frontendBaseURL, code)
}

// FrontendBaseURL exposes the configured frontend base URL.
func (s *BarcodeService) FrontendBaseURL() string {
	return s.frontendBaseURL
}

// BatchGenerateBarcodes generates multiple barcodes (admin function)
func (s *BarcodeService) BatchGenerateBarcodes(ctx context.Context, count int) ([]*models.Barcode, error) {
	if count <= 0 || count > 1000 {
		return nil, fmt.Errorf("invalid count: must be between 1 and 1000")
	}

	var barcodes []*models.Barcode
	for i := 0; i < count; i++ {
		barcode, err := s.GenerateBarcode(ctx)
		if err != nil {
			return barcodes, fmt.Errorf("failed to generate barcode %d: %w", i+1, err)
		}
		barcodes = append(barcodes, barcode)
	}

	return barcodes, nil
}

// GetBarcodeStats returns statistics about barcodes
func (s *BarcodeService) GetBarcodeStats(ctx context.Context) (map[string]interface{}, error) {
	stats, err := s.db.GetStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	return map[string]interface{}{
		"total_barcodes":  stats.TotalBarcodes,
		"used_barcodes":   stats.UsedBarcodes,
		"minted_cards":    stats.MintedCards,
		"available_codes": stats.TotalBarcodes - stats.UsedBarcodes,
	}, nil
}
