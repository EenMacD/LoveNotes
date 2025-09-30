package database

import (
	"context"
	"fmt"
	"time"

	"love-notes-backend/internal/models"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

// FirestoreDB wraps the Firestore client
type FirestoreDB struct {
	client *firestore.Client
}

// NewFirestore creates a new Firestore database connection
func NewFirestore(projectID string) (*FirestoreDB, error) {
	ctx := context.Background()
	client, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create Firestore client: %w", err)
	}

	return &FirestoreDB{client: client}, nil
}

// Close closes the Firestore connection
func (db *FirestoreDB) Close() error {
	return db.client.Close()
}

// Collection names
const (
	BarcodesCollection     = "barcodes"
	DesignsCollection      = "designs"
	MediaCollection        = "media"
	CardsCollection        = "cards"
	DownloadLogsCollection = "download_logs"
)

// Barcode operations

// CreateBarcode creates a new barcode
func (db *FirestoreDB) CreateBarcode(ctx context.Context, barcode *models.Barcode) error {
	_, err := db.client.Collection(BarcodesCollection).Doc(barcode.ID).Set(ctx, barcode)
	return err
}

// GetBarcodeByCode retrieves a barcode by its code
func (db *FirestoreDB) GetBarcodeByCode(ctx context.Context, code string) (*models.Barcode, error) {
	iter := db.client.Collection(BarcodesCollection).Where("code", "==", code).Limit(1).Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err == iterator.Done {
		return nil, fmt.Errorf("barcode not found")
	}
	if err != nil {
		return nil, err
	}

	var barcode models.Barcode
	if err := doc.DataTo(&barcode); err != nil {
		return nil, err
	}

	return &barcode, nil
}

// UpdateBarcode updates a barcode
func (db *FirestoreDB) UpdateBarcode(ctx context.Context, barcode *models.Barcode) error {
	_, err := db.client.Collection(BarcodesCollection).Doc(barcode.ID).Set(ctx, barcode)
	return err
}

// Design operations

// CreateDesign creates a new design
func (db *FirestoreDB) CreateDesign(ctx context.Context, design *models.Design) error {
	_, err := db.client.Collection(DesignsCollection).Doc(design.ID).Set(ctx, design)
	return err
}

// GetDesign retrieves a design by ID
func (db *FirestoreDB) GetDesign(ctx context.Context, id string) (*models.Design, error) {
	doc, err := db.client.Collection(DesignsCollection).Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var design models.Design
	if err := doc.DataTo(&design); err != nil {
		return nil, err
	}

	return &design, nil
}

// GetDesignByBarcodeID retrieves a design by barcode ID
func (db *FirestoreDB) GetDesignByBarcodeID(ctx context.Context, barcodeID string) (*models.Design, error) {
	iter := db.client.Collection(DesignsCollection).Where("barcode_id", "==", barcodeID).Limit(1).Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err == iterator.Done {
		return nil, fmt.Errorf("design not found")
	}
	if err != nil {
		return nil, err
	}

	var design models.Design
	if err := doc.DataTo(&design); err != nil {
		return nil, err
	}

	return &design, nil
}

// UpdateDesign updates a design
func (db *FirestoreDB) UpdateDesign(ctx context.Context, design *models.Design) error {
	design.UpdatedAt = time.Now()
	_, err := db.client.Collection(DesignsCollection).Doc(design.ID).Set(ctx, design)
	return err
}

// DeleteDesign deletes a design
func (db *FirestoreDB) DeleteDesign(ctx context.Context, id string) error {
	_, err := db.client.Collection(DesignsCollection).Doc(id).Delete(ctx)
	return err
}

// Media operations

// CreateMedia creates a new media record
func (db *FirestoreDB) CreateMedia(ctx context.Context, media *models.Media) error {
	_, err := db.client.Collection(MediaCollection).Doc(media.ID).Set(ctx, media)
	return err
}

// GetMedia retrieves a media record by ID
func (db *FirestoreDB) GetMedia(ctx context.Context, id string) (*models.Media, error) {
	doc, err := db.client.Collection(MediaCollection).Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var media models.Media
	if err := doc.DataTo(&media); err != nil {
		return nil, err
	}

	return &media, nil
}

// DeleteMedia deletes a media record
func (db *FirestoreDB) DeleteMedia(ctx context.Context, id string) error {
	_, err := db.client.Collection(MediaCollection).Doc(id).Delete(ctx)
	return err
}

// GetExpiredMedia retrieves all expired media records
func (db *FirestoreDB) GetExpiredMedia(ctx context.Context) ([]*models.Media, error) {
	now := time.Now()
	iter := db.client.Collection(MediaCollection).Where("expires_at", "<", now).Documents(ctx)
	defer iter.Stop()

	var mediaList []*models.Media
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var media models.Media
		if err := doc.DataTo(&media); err != nil {
			continue // Skip invalid documents
		}
		mediaList = append(mediaList, &media)
	}

	return mediaList, nil
}

// Card operations

// CreateCard creates a new card
func (db *FirestoreDB) CreateCard(ctx context.Context, card *models.Card) error {
	_, err := db.client.Collection(CardsCollection).Doc(card.ID).Set(ctx, card)
	return err
}

// GetCard retrieves a card by ID
func (db *FirestoreDB) GetCard(ctx context.Context, id string) (*models.Card, error) {
	doc, err := db.client.Collection(CardsCollection).Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var card models.Card
	if err := doc.DataTo(&card); err != nil {
		return nil, err
	}

	return &card, nil
}

// GetCardByBarcodeID retrieves a card by barcode ID
func (db *FirestoreDB) GetCardByBarcodeID(ctx context.Context, barcodeID string) (*models.Card, error) {
	iter := db.client.Collection(CardsCollection).Where("barcode_id", "==", barcodeID).Limit(1).Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err == iterator.Done {
		return nil, fmt.Errorf("card not found")
	}
	if err != nil {
		return nil, err
	}

	var card models.Card
	if err := doc.DataTo(&card); err != nil {
		return nil, err
	}

	return &card, nil
}

// UpdateCard updates a card
func (db *FirestoreDB) UpdateCard(ctx context.Context, card *models.Card) error {
	_, err := db.client.Collection(CardsCollection).Doc(card.ID).Set(ctx, card)
	return err
}

// GetExpiredCards retrieves all expired cards
func (db *FirestoreDB) GetExpiredCards(ctx context.Context) ([]*models.Card, error) {
	now := time.Now()
	iter := db.client.Collection(CardsCollection).Where("expires_at", "<", now).Documents(ctx)
	defer iter.Stop()

	var cards []*models.Card
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var card models.Card
		if err := doc.DataTo(&card); err != nil {
			continue // Skip invalid documents
		}
		cards = append(cards, &card)
	}

	return cards, nil
}

// DeleteCard deletes a card
func (db *FirestoreDB) DeleteCard(ctx context.Context, id string) error {
	_, err := db.client.Collection(CardsCollection).Doc(id).Delete(ctx)
	return err
}

// Download log operations

// CreateDownloadLog creates a new download log entry
func (db *FirestoreDB) CreateDownloadLog(ctx context.Context, log *models.DownloadLog) error {
	_, err := db.client.Collection(DownloadLogsCollection).Doc(log.ID).Set(ctx, log)
	return err
}

// GetDownloadLogsByCardID retrieves download logs for a card
func (db *FirestoreDB) GetDownloadLogsByCardID(ctx context.Context, cardID string) ([]*models.DownloadLog, error) {
	iter := db.client.Collection(DownloadLogsCollection).Where("card_id", "==", cardID).Documents(ctx)
	defer iter.Stop()

	var logs []*models.DownloadLog
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var log models.DownloadLog
		if err := doc.DataTo(&log); err != nil {
			continue // Skip invalid documents
		}
		logs = append(logs, &log)
	}

	return logs, nil
}

// Stats operations

// GetStats retrieves system statistics
func (db *FirestoreDB) GetStats(ctx context.Context) (*models.Stats, error) {
	stats := &models.Stats{}

	// Count barcodes
	barcodeCount, err := db.countDocuments(ctx, BarcodesCollection)
	if err != nil {
		return nil, err
	}
	stats.TotalBarcodes = barcodeCount

	// Count used barcodes
	usedBarcodeCount, err := db.countDocumentsWhere(ctx, BarcodesCollection, "is_used", "==", true)
	if err != nil {
		return nil, err
	}
	stats.UsedBarcodes = usedBarcodeCount

	// Count minted cards
	mintedCardCount, err := db.countDocumentsWhere(ctx, BarcodesCollection, "is_minted", "==", true)
	if err != nil {
		return nil, err
	}
	stats.MintedCards = mintedCardCount

	// Count active cards (not expired)
	now := time.Now()
	activeCardCount, err := db.countDocumentsWhere(ctx, CardsCollection, "expires_at", ">", now)
	if err != nil {
		return nil, err
	}
	stats.ActiveCards = activeCardCount

	// Count expired cards
	expiredCardCount, err := db.countDocumentsWhere(ctx, CardsCollection, "expires_at", "<", now)
	if err != nil {
		return nil, err
	}
	stats.ExpiredCards = expiredCardCount

	// Count total downloads
	totalDownloads, err := db.countDocuments(ctx, DownloadLogsCollection)
	if err != nil {
		return nil, err
	}
	stats.TotalDownloads = totalDownloads

	// Count media files
	mediaCount, err := db.countDocuments(ctx, MediaCollection)
	if err != nil {
		return nil, err
	}
	stats.TotalMediaFiles = mediaCount

	return stats, nil
}

// Helper methods

// countDocuments counts documents in a collection
func (db *FirestoreDB) countDocuments(ctx context.Context, collection string) (int64, error) {
	iter := db.client.Collection(collection).Documents(ctx)
	defer iter.Stop()
	
	count := int64(0)
	for {
		_, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return 0, err
		}
		count++
	}
	return count, nil
}

// countDocumentsWhere counts documents in a collection with a where clause
func (db *FirestoreDB) countDocumentsWhere(ctx context.Context, collection, field, operator string, value interface{}) (int64, error) {
	iter := db.client.Collection(collection).Where(field, operator, value).Documents(ctx)
	defer iter.Stop()
	
	count := int64(0)
	for {
		_, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return 0, err
		}
		count++
	}
	return count, nil
}

// Batch operations

// BatchDeleteExpiredData deletes expired data in batches
func (db *FirestoreDB) BatchDeleteExpiredData(ctx context.Context, collection string, expiredDocs []string) error {
	const batchSize = 500 // Firestore batch limit

	for i := 0; i < len(expiredDocs); i += batchSize {
		end := i + batchSize
		if end > len(expiredDocs) {
			end = len(expiredDocs)
		}

		batch := db.client.Batch()
		for _, docID := range expiredDocs[i:end] {
			docRef := db.client.Collection(collection).Doc(docID)
			batch.Delete(docRef)
		}

		if _, err := batch.Commit(ctx); err != nil {
			return fmt.Errorf("failed to delete batch: %w", err)
		}
	}

	return nil
}
