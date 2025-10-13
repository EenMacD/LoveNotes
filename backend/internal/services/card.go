package services

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"love-notes-backend/internal/database"
	"love-notes-backend/internal/models"
	"love-notes-backend/internal/storage"

	"github.com/google/uuid"
)

// CardService handles card viewing and download operations
type CardService struct {
	db      *database.FirestoreDB
	storage *storage.GCSClient
}

// NewCardService creates a new card service
func NewCardService(db *database.FirestoreDB, storage *storage.GCSClient) *CardService {
	return &CardService{
		db:      db,
		storage: storage,
	}
}

// GetCard retrieves a card by barcode
func (s *CardService) GetCard(ctx context.Context, barcodeID string) (*models.Card, error) {
	// Get card by barcode ID
	card, err := s.db.GetCardByBarcodeID(ctx, barcodeID)
	if err != nil {
		return nil, fmt.Errorf("card not found: %w", err)
	}

	// Check if card has expired
	if card.IsExpired() {
		return nil, fmt.Errorf("card has expired")
	}

    // Generate fresh signed URL if possible; otherwise try inline fallback
    if url, err := s.storage.GenerateSignedURL(ctx, card.BucketPath, 24*time.Hour); err == nil && url != "" {
        card.PreviewURL = url
    } else {
        // Fallback: attempt to read bytes and return data URL (dev safety)
        if data, derr := s.storage.DownloadObject(ctx, card.BucketPath); derr == nil && len(data) > 0 {
            card.PreviewURL = "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
        }
    }

	return card, nil
}

// DownloadCard handles card download with tracking
func (s *CardService) DownloadCard(ctx context.Context, barcodeID, clientIP, userAgent string) (*models.DownloadResponse, error) {
	// Get card
	card, err := s.GetCard(ctx, barcodeID)
	if err != nil {
		return nil, err
	}

	// Check if download is allowed
	if !card.CanDownload() {
		if card.DownloadCount >= card.MaxDownloads {
			return nil, fmt.Errorf("maximum downloads exceeded")
		}
		if card.IsExpired() {
			return nil, fmt.Errorf("card has expired")
		}
	}

    // Generate download URL (signed URL). If it fails, try inline data URL fallback
    downloadURL, err := s.storage.GenerateSignedURL(ctx, card.BucketPath, time.Hour)
    if err != nil || downloadURL == "" {
        // Try to read object bytes and return data URL
        if data, derr := s.storage.DownloadObject(ctx, card.BucketPath); derr == nil && len(data) > 0 {
            downloadURL = "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
        } else if card.PreviewURL != "" {
            // Last resort: use whatever preview URL we have
            downloadURL = card.PreviewURL
        } else {
            return nil, fmt.Errorf("failed to generate download URL: %w", err)
        }
    }

	// Create download log
	downloadLog := &models.DownloadLog{
		ID:           uuid.New().String(),
		CardID:       card.ID,
		BarcodeID:    barcodeID,
		IPAddress:    clientIP,
		UserAgent:    userAgent,
		DownloadedAt: time.Now(),
	}

	// Save download log
	if err := s.db.CreateDownloadLog(ctx, downloadLog); err != nil {
		// Log error but don't fail the download
	}

	// Update card download count
	card.DownloadCount++
	if err := s.db.UpdateCard(ctx, card); err != nil {
		// Log error but don't fail the download
	}

	// Calculate remaining downloads
	remainingCount := card.MaxDownloads - card.DownloadCount
	if remainingCount < 0 {
		remainingCount = 0
	}

	return &models.DownloadResponse{
		DownloadURL:    downloadURL,
		RemainingCount: remainingCount,
	}, nil
}

// GetDownloadStatus checks the download status of a card
func (s *CardService) GetDownloadStatus(ctx context.Context, barcodeID string) (map[string]interface{}, error) {
	// Get card
	card, err := s.GetCard(ctx, barcodeID)
	if err != nil {
		return nil, err
	}

	// Get download logs
	logs, err := s.db.GetDownloadLogsByCardID(ctx, card.ID)
	if err != nil {
		// Return basic info even if logs can't be retrieved
		logs = []*models.DownloadLog{}
	}

	// Prepare download history
	var downloadHistory []map[string]interface{}
	for _, log := range logs {
		downloadHistory = append(downloadHistory, map[string]interface{}{
			"downloaded_at": log.DownloadedAt,
			"ip_address":    log.IPAddress,
		})
	}

	return map[string]interface{}{
		"card_id":           card.ID,
		"download_count":    card.DownloadCount,
		"max_downloads":     card.MaxDownloads,
		"remaining_count":   card.MaxDownloads - card.DownloadCount,
		"can_download":      card.CanDownload(),
		"expires_at":        card.ExpiresAt,
		"is_expired":        card.IsExpired(),
		"created_at":        card.CreatedAt,
		"download_history":  downloadHistory,
	}, nil
}

// GetCardsByDateRange retrieves cards created within a date range
func (s *CardService) GetCardsByDateRange(ctx context.Context, startDate, endDate time.Time) ([]*models.Card, error) {
	// This would require implementing a date range query in the database layer
	// For now, return an error indicating this feature needs implementation
	return nil, fmt.Errorf("date range queries not yet implemented")
}

// GetCardStats returns statistics about cards
func (s *CardService) GetCardStats(ctx context.Context) (map[string]interface{}, error) {
	stats, err := s.db.GetStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	return map[string]interface{}{
		"total_cards":     stats.MintedCards,
		"active_cards":    stats.ActiveCards,
		"expired_cards":   stats.ExpiredCards,
		"total_downloads": stats.TotalDownloads,
		"avg_downloads":   s.calculateAverageDownloads(stats),
	}, nil
}

// calculateAverageDownloads calculates average downloads per card
func (s *CardService) calculateAverageDownloads(stats *models.Stats) float64 {
	if stats.MintedCards == 0 {
		return 0
	}
	return float64(stats.TotalDownloads) / float64(stats.MintedCards)
}

// RefreshCardURLs refreshes signed URLs for a card
func (s *CardService) RefreshCardURLs(ctx context.Context, cardID string) (*models.Card, error) {
	card, err := s.db.GetCard(ctx, cardID)
	if err != nil {
		return nil, fmt.Errorf("card not found: %w", err)
	}

	// Generate new signed URLs
	previewURL, err := s.storage.GenerateSignedURL(ctx, card.BucketPath, 24*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("failed to generate preview URL: %w", err)
	}

	downloadURL, err := s.storage.GenerateSignedURL(ctx, card.BucketPath, 24*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("failed to generate download URL: %w", err)
	}

	// Update card with new URLs
	card.PreviewURL = previewURL
	card.DownloadURL = downloadURL

	// Save updated card
	if err := s.db.UpdateCard(ctx, card); err != nil {
		return nil, fmt.Errorf("failed to update card: %w", err)
	}

	return card, nil
}

// ExtendCardExpiry extends the expiry date of a card
func (s *CardService) ExtendCardExpiry(ctx context.Context, cardID string, additionalDays int) (*models.Card, error) {
	card, err := s.db.GetCard(ctx, cardID)
	if err != nil {
		return nil, fmt.Errorf("card not found: %w", err)
	}

	// Extend expiry date
	card.ExpiresAt = card.ExpiresAt.AddDate(0, 0, additionalDays)

	// Save updated card
	if err := s.db.UpdateCard(ctx, card); err != nil {
		return nil, fmt.Errorf("failed to update card: %w", err)
	}

	return card, nil
}

// IncrementDownloadLimit increases the download limit for a card
func (s *CardService) IncrementDownloadLimit(ctx context.Context, cardID string, additionalDownloads int) (*models.Card, error) {
	card, err := s.db.GetCard(ctx, cardID)
	if err != nil {
		return nil, fmt.Errorf("card not found: %w", err)
	}

	// Increase download limit
	card.MaxDownloads += additionalDownloads

	// Save updated card
	if err := s.db.UpdateCard(ctx, card); err != nil {
		return nil, fmt.Errorf("failed to update card: %w", err)
	}

	return card, nil
}

// GetRecentDownloads returns recent download activity
func (s *CardService) GetRecentDownloads(ctx context.Context, limit int) ([]map[string]interface{}, error) {
	// This would require implementing a recent downloads query
	// For now, return empty slice
	return []map[string]interface{}{}, nil
}

// CheckCardHealth verifies that a card's resources are accessible
func (s *CardService) CheckCardHealth(ctx context.Context, cardID string) (map[string]interface{}, error) {
	card, err := s.db.GetCard(ctx, cardID)
	if err != nil {
		return nil, fmt.Errorf("card not found: %w", err)
	}

	// Check if file exists in storage
	exists, err := s.storage.ObjectExists(ctx, card.BucketPath)
	if err != nil {
		return map[string]interface{}{
			"card_id":        cardID,
			"database_ok":    true,
			"storage_ok":     false,
			"storage_error":  err.Error(),
			"is_expired":     card.IsExpired(),
			"can_download":   false,
		}, nil
	}

	return map[string]interface{}{
		"card_id":      cardID,
		"database_ok":  true,
		"storage_ok":   exists,
		"is_expired":   card.IsExpired(),
		"can_download": card.CanDownload() && exists,
	}, nil
}

// PreviewCard returns card information for preview (without tracking)
func (s *CardService) PreviewCard(ctx context.Context, barcodeID string) (map[string]interface{}, error) {
	card, err := s.GetCard(ctx, barcodeID)
	if err != nil {
		return nil, err
	}

	// Generate temporary preview URL
	previewURL, err := s.storage.GenerateSignedURL(ctx, card.BucketPath, time.Hour)
	if err != nil {
		previewURL = card.PreviewURL // Fallback to existing URL
	}

	return map[string]interface{}{
		"card_id":        card.ID,
		"preview_url":    previewURL,
		"dimensions":     card.Dimensions,
		"created_at":     card.CreatedAt,
		"expires_at":     card.ExpiresAt,
		"download_count": card.DownloadCount,
		"max_downloads":  card.MaxDownloads,
		"can_download":   card.CanDownload(),
		"is_expired":     card.IsExpired(),
	}, nil
}

