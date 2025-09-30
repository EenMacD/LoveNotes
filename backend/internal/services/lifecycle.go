package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"love-notes-backend/internal/database"
	"love-notes-backend/internal/storage"
)

// LifecycleService handles automatic cleanup and lifecycle management
type LifecycleService struct {
	db      *database.FirestoreDB
	storage *storage.GCSClient
}

// NewLifecycleService creates a new lifecycle service
func NewLifecycleService(db *database.FirestoreDB, storage *storage.GCSClient) *LifecycleService {
	return &LifecycleService{
		db:      db,
		storage: storage,
	}
}

// StartScheduler starts the automated cleanup scheduler
func (s *LifecycleService) StartScheduler(ctx context.Context) {
	ticker := time.NewTicker(24 * time.Hour) // Run daily
	defer ticker.Stop()

	log.Println("Lifecycle scheduler started")

	// Run initial cleanup
	go func() {
		if err := s.RunCleanup(ctx); err != nil {
			log.Printf("Initial cleanup failed: %v", err)
		}
	}()

	for {
		select {
		case <-ctx.Done():
			log.Println("Lifecycle scheduler stopped")
			return
		case <-ticker.C:
			if err := s.RunCleanup(ctx); err != nil {
				log.Printf("Scheduled cleanup failed: %v", err)
			}
		}
	}
}

// RunCleanup performs comprehensive cleanup of expired data
func (s *LifecycleService) RunCleanup(ctx context.Context) error {
	log.Println("Starting lifecycle cleanup...")

	// Cleanup expired cards
	if err := s.CleanupExpiredCards(ctx); err != nil {
		log.Printf("Failed to cleanup expired cards: %v", err)
	}

	// Cleanup expired media
	if err := s.CleanupExpiredMedia(ctx); err != nil {
		log.Printf("Failed to cleanup expired media: %v", err)
	}

	// Cleanup orphaned designs
	if err := s.CleanupOrphanedDesigns(ctx); err != nil {
		log.Printf("Failed to cleanup orphaned designs: %v", err)
	}

	// Cleanup old download logs
	if err := s.CleanupOldDownloadLogs(ctx); err != nil {
		log.Printf("Failed to cleanup old download logs: %v", err)
	}

	// Storage cleanup
	if err := s.CleanupStorageObjects(ctx); err != nil {
		log.Printf("Failed to cleanup storage objects: %v", err)
	}

	log.Println("Lifecycle cleanup completed")
	return nil
}

// CleanupExpiredCards removes expired cards and their associated data
func (s *LifecycleService) CleanupExpiredCards(ctx context.Context) error {
	log.Println("Cleaning up expired cards...")

	// Get expired cards
	expiredCards, err := s.db.GetExpiredCards(ctx)
	if err != nil {
		return fmt.Errorf("failed to get expired cards: %w", err)
	}

	if len(expiredCards) == 0 {
		log.Println("No expired cards found")
		return nil
	}

	log.Printf("Found %d expired cards", len(expiredCards))

	// Delete each expired card
	deletedCount := 0
	for _, card := range expiredCards {
		// Delete from storage first
		if err := s.storage.DeleteObject(ctx, card.BucketPath); err != nil {
			log.Printf("Failed to delete card file %s: %v", card.BucketPath, err)
			// Continue with database deletion even if storage fails
		}

		// Delete from database
		if err := s.db.DeleteCard(ctx, card.ID); err != nil {
			log.Printf("Failed to delete card %s from database: %v", card.ID, err)
			continue
		}

		deletedCount++
	}

	log.Printf("Successfully deleted %d expired cards", deletedCount)
	return nil
}

// CleanupExpiredMedia removes expired media files
func (s *LifecycleService) CleanupExpiredMedia(ctx context.Context) error {
	log.Println("Cleaning up expired media...")

	// Get expired media
	expiredMedia, err := s.db.GetExpiredMedia(ctx)
	if err != nil {
		return fmt.Errorf("failed to get expired media: %w", err)
	}

	if len(expiredMedia) == 0 {
		log.Println("No expired media found")
		return nil
	}

	log.Printf("Found %d expired media files", len(expiredMedia))

	// Delete each expired media file
	deletedCount := 0
	for _, media := range expiredMedia {
		// Delete from storage first
		if err := s.storage.DeleteObject(ctx, media.BucketPath); err != nil {
			log.Printf("Failed to delete media file %s: %v", media.BucketPath, err)
			// Continue with database deletion even if storage fails
		}

		// Delete from database
		if err := s.db.DeleteMedia(ctx, media.ID); err != nil {
			log.Printf("Failed to delete media %s from database: %v", media.ID, err)
			continue
		}

		deletedCount++
	}

	log.Printf("Successfully deleted %d expired media files", deletedCount)
	return nil
}

// CleanupOrphanedDesigns removes designs that are not associated with valid barcodes
func (s *LifecycleService) CleanupOrphanedDesigns(ctx context.Context) error {
	log.Println("Cleaning up orphaned designs...")

	// This would require a more complex query to find orphaned designs
	// For now, we'll just clean up very old unminted designs (older than 7 days)
	cutoffDate := time.Now().AddDate(0, 0, -7)

	// This would require implementing a date range query in the database layer
	// For now, log that this cleanup is not yet implemented
	log.Printf("Orphaned designs cleanup not yet implemented (cutoff date: %v)", cutoffDate)

	return nil
}

// CleanupOldDownloadLogs removes download logs older than 90 days
func (s *LifecycleService) CleanupOldDownloadLogs(ctx context.Context) error {
	log.Println("Cleaning up old download logs...")

	// This would require implementing a date-based deletion query
	// For now, log that this cleanup is not yet implemented
	cutoffDate := time.Now().AddDate(0, 0, -90)
	log.Printf("Old download logs cleanup not yet implemented (cutoff date: %v)", cutoffDate)

	return nil
}

// CleanupStorageObjects removes orphaned objects from storage
func (s *LifecycleService) CleanupStorageObjects(ctx context.Context) error {
	log.Println("Cleaning up storage objects...")

	// Cleanup old temp files
	tempDeletedCount, err := s.storage.DeleteExpiredObjects(ctx, "temp/", 24*time.Hour)
	if err != nil {
		log.Printf("Failed to cleanup temp files: %v", err)
	} else {
		log.Printf("Deleted %d temp files", tempDeletedCount)
	}

	// Cleanup very old media files (beyond normal expiry)
	oldMediaDeletedCount, err := s.storage.DeleteExpiredObjects(ctx, "media/", 45*24*time.Hour)
	if err != nil {
		log.Printf("Failed to cleanup old media files: %v", err)
	} else {
		log.Printf("Deleted %d old media files", oldMediaDeletedCount)
	}

	// Cleanup very old card files (beyond normal expiry)
	oldCardDeletedCount, err := s.storage.DeleteExpiredObjects(ctx, "cards/", 45*24*time.Hour)
	if err != nil {
		log.Printf("Failed to cleanup old card files: %v", err)
	} else {
		log.Printf("Deleted %d old card files", oldCardDeletedCount)
	}

	return nil
}

// GetCleanupStats returns statistics about cleanup operations
func (s *LifecycleService) GetCleanupStats(ctx context.Context) (map[string]interface{}, error) {
	// Get current expired data counts
	expiredCards, err := s.db.GetExpiredCards(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get expired cards: %w", err)
	}

	expiredMedia, err := s.db.GetExpiredMedia(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get expired media: %w", err)
	}

	// Get storage stats
	cardObjects, err := s.storage.ListObjects(ctx, "cards/")
	if err != nil {
		cardObjects = []storage.ObjectInfo{} // Default to empty if error
	}

	mediaObjects, err := s.storage.ListObjects(ctx, "media/")
	if err != nil {
		mediaObjects = []storage.ObjectInfo{} // Default to empty if error
	}

	// Calculate storage usage
	var totalStorageUsed int64
	for _, obj := range cardObjects {
		totalStorageUsed += obj.Size
	}
	for _, obj := range mediaObjects {
		totalStorageUsed += obj.Size
	}

	return map[string]interface{}{
		"expired_cards_count":     len(expiredCards),
		"expired_media_count":     len(expiredMedia),
		"storage_objects_count":   len(cardObjects) + len(mediaObjects),
		"total_storage_used":      totalStorageUsed,
		"total_storage_used_mb":   float64(totalStorageUsed) / (1024 * 1024),
		"last_cleanup":            time.Now(), // This should be stored and retrieved
		"next_cleanup":            time.Now().Add(24 * time.Hour),
	}, nil
}

// ForceCleanupCard immediately cleans up a specific card
func (s *LifecycleService) ForceCleanupCard(ctx context.Context, cardID string) error {
	// Get card
	card, err := s.db.GetCard(ctx, cardID)
	if err != nil {
		return fmt.Errorf("card not found: %w", err)
	}

	// Delete from storage
	if err := s.storage.DeleteObject(ctx, card.BucketPath); err != nil {
		log.Printf("Failed to delete card file %s: %v", card.BucketPath, err)
	}

	// Delete from database
	if err := s.db.DeleteCard(ctx, cardID); err != nil {
		return fmt.Errorf("failed to delete card from database: %w", err)
	}

	log.Printf("Force cleaned up card %s", cardID)
	return nil
}

// ForceCleanupMedia immediately cleans up a specific media file
func (s *LifecycleService) ForceCleanupMedia(ctx context.Context, mediaID string) error {
	// Get media
	media, err := s.db.GetMedia(ctx, mediaID)
	if err != nil {
		return fmt.Errorf("media not found: %w", err)
	}

	// Delete from storage
	if err := s.storage.DeleteObject(ctx, media.BucketPath); err != nil {
		log.Printf("Failed to delete media file %s: %v", media.BucketPath, err)
	}

	// Delete from database
	if err := s.db.DeleteMedia(ctx, mediaID); err != nil {
		return fmt.Errorf("failed to delete media from database: %w", err)
	}

	log.Printf("Force cleaned up media %s", mediaID)
	return nil
}

// HealthCheck performs a health check on the lifecycle service
func (s *LifecycleService) HealthCheck(ctx context.Context) map[string]interface{} {
	health := map[string]interface{}{
		"service":    "lifecycle",
		"status":     "healthy",
		"timestamp":  time.Now(),
		"checks":     make(map[string]interface{}),
	}

	checks := health["checks"].(map[string]interface{})

	// Check database connectivity
	if _, err := s.db.GetStats(ctx); err != nil {
		checks["database"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		}
		health["status"] = "degraded"
	} else {
		checks["database"] = map[string]interface{}{
			"status": "healthy",
		}
	}

	// Check storage connectivity
	if _, err := s.storage.ListObjects(ctx, "health/"); err != nil {
		checks["storage"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		}
		health["status"] = "degraded"
	} else {
		checks["storage"] = map[string]interface{}{
			"status": "healthy",
		}
	}

	return health
}




