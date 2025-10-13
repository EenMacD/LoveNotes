package models

import (
	"time"
)

// Barcode represents a gift card barcode
type Barcode struct {
	ID        string     `firestore:"id" json:"id"`
	Code      string     `firestore:"code" json:"code"`
	QRCode    string     `firestore:"qr_code,omitempty" json:"qr_code,omitempty"` // Base64 encoded QR code
	IsUsed    bool       `firestore:"is_used" json:"is_used"`
	IsMinted  bool       `firestore:"is_minted" json:"is_minted"`
	CreatedAt time.Time  `firestore:"created_at" json:"created_at"`
	UsedAt    *time.Time `firestore:"used_at,omitempty" json:"used_at,omitempty"`
	MintedAt  *time.Time `firestore:"minted_at,omitempty" json:"minted_at,omitempty"`
	ExpiresAt time.Time  `firestore:"expires_at" json:"expires_at"`
}

// Design represents a card design
type Design struct {
	ID         string     `firestore:"id" json:"id"`
	BarcodeID  string     `firestore:"barcode_id" json:"barcode_id"`
	Elements   []Element  `firestore:"elements" json:"elements"`
	Background Background `firestore:"background" json:"background"`
	Dimensions Dimensions `firestore:"dimensions" json:"dimensions"`
	Metadata   DesignMeta `firestore:"metadata" json:"metadata"`
	CreatedAt  time.Time  `firestore:"created_at" json:"created_at"`
	UpdatedAt  time.Time  `firestore:"updated_at" json:"updated_at"`
}

// Element represents a design element (text, image, shape)
type Element struct {
	ID       string                 `firestore:"id" json:"id"`
	Type     string                 `firestore:"type" json:"type"` // text, image, rect, circle
	Position Position               `firestore:"position" json:"position"`
	Size     Size                   `firestore:"size" json:"size"`
	Style    map[string]interface{} `firestore:"style" json:"style"`
	Content  map[string]interface{} `firestore:"content" json:"content"`
	Visible  bool                   `firestore:"visible" json:"visible"`
}

// Position represents x,y coordinates
type Position struct {
	X float64 `firestore:"x" json:"x"`
	Y float64 `firestore:"y" json:"y"`
}

// Size represents width and height
type Size struct {
	Width  float64 `firestore:"width" json:"width"`
	Height float64 `firestore:"height" json:"height"`
}

// Background represents the card background
type Background struct {
	Type  string `firestore:"type" json:"type"`   // color, gradient, image
	Value string `firestore:"value" json:"value"` // color code, image URL, etc.
}

// Dimensions represents canvas dimensions
type Dimensions struct {
	Width  int `firestore:"width" json:"width"`
	Height int `firestore:"height" json:"height"`
}

// DesignMeta represents design metadata
type DesignMeta struct {
	Version int  `firestore:"version" json:"version"`
	Minted  bool `firestore:"minted" json:"minted"`
}

// Media represents uploaded media files
type Media struct {
	ID           string    `firestore:"id" json:"id"`
	OriginalName string    `firestore:"original_name" json:"original_name"`
	FileName     string    `firestore:"file_name" json:"file_name"`
	ContentType  string    `firestore:"content_type" json:"content_type"`
	Size         int64     `firestore:"size" json:"size"`
	URL          string    `firestore:"url" json:"url"`
	BucketPath   string    `firestore:"bucket_path" json:"bucket_path"`
	DesignID     string    `firestore:"design_id" json:"design_id"`
	CreatedAt    time.Time `firestore:"created_at" json:"created_at"`
	ExpiresAt    time.Time `firestore:"expires_at" json:"expires_at"`
}

// Card represents a minted card
type Card struct {
    ID            string     `firestore:"id" json:"id"`
    BarcodeID     string     `firestore:"barcode_id" json:"barcode_id"`
    DesignID      string     `firestore:"design_id" json:"design_id"`
    // Ephemeral URLs are generated at read time; do not store in Firestore
    PreviewURL    string     `firestore:"-" json:"preview_url"`
    DownloadURL   string     `firestore:"-" json:"download_url"`
    BucketPath    string     `firestore:"bucket_path" json:"bucket_path"`
    Dimensions    Dimensions `firestore:"dimensions" json:"dimensions"`
    DownloadCount int        `firestore:"download_count" json:"download_count"`
    MaxDownloads  int        `firestore:"max_downloads" json:"max_downloads"`
    CreatedAt     time.Time  `firestore:"created_at" json:"created_at"`
    ExpiresAt     time.Time  `firestore:"expires_at" json:"expires_at"`
}

// DownloadLog represents a download event
type DownloadLog struct {
	ID           string    `firestore:"id" json:"id"`
	CardID       string    `firestore:"card_id" json:"card_id"`
	BarcodeID    string    `firestore:"barcode_id" json:"barcode_id"`
	IPAddress    string    `firestore:"ip_address" json:"ip_address"`
	UserAgent    string    `firestore:"user_agent" json:"user_agent"`
	DownloadedAt time.Time `firestore:"downloaded_at" json:"downloaded_at"`
}

// Stats represents system statistics
type Stats struct {
	TotalBarcodes   int64 `json:"total_barcodes"`
	UsedBarcodes    int64 `json:"used_barcodes"`
	MintedCards     int64 `json:"minted_cards"`
	TotalDownloads  int64 `json:"total_downloads"`
	ActiveCards     int64 `json:"active_cards"`
	ExpiredCards    int64 `json:"expired_cards"`
	TotalMediaFiles int64 `json:"total_media_files"`
	StorageUsed     int64 `json:"storage_used"` // in bytes
}

// Validation methods

// IsValid checks if a barcode is valid for use
func (b *Barcode) IsValid() bool {
	return !b.IsUsed && !b.IsMinted && time.Now().Before(b.ExpiresAt)
}

// CanDownload checks if a card can be downloaded
func (c *Card) CanDownload() bool {
	return c.DownloadCount < c.MaxDownloads && time.Now().Before(c.ExpiresAt)
}

// IsExpired checks if a card has expired
func (c *Card) IsExpired() bool {
	return time.Now().After(c.ExpiresAt)
}

// IsExpired checks if media has expired
func (m *Media) IsExpired() bool {
	return time.Now().After(m.ExpiresAt)
}

// Request/Response DTOs

// CreateDesignRequest represents a request to create a new design
type CreateDesignRequest struct {
	BarcodeID string `json:"barcode_id" binding:"required"`
}

// UpdateDesignRequest represents a request to update a design
type UpdateDesignRequest struct {
	Elements   []Element  `json:"elements"`
	Background Background `json:"background"`
	Dimensions Dimensions `json:"dimensions"`
}

// MintCardRequest represents a request to mint a card
type MintCardRequest struct {
	DesignID string `json:"design_id" binding:"required"`
}

// ValidateBarcodeResponse represents a barcode validation response
type ValidateBarcodeResponse struct {
	Valid   bool   `json:"valid"`
	Minted  bool   `json:"minted"`
	Message string `json:"message"`
}

// UploadResponse represents a file upload response
type UploadResponse struct {
	MediaID  string `json:"media_id"`
	URL      string `json:"url"`
	FileName string `json:"file_name"`
	Size     int64  `json:"size"`
}

// MintResponse represents a mint operation response
type MintResponse struct {
	CardID     string `json:"card_id"`
	PreviewURL string `json:"preview_url"`
	Message    string `json:"message"`
}

// DownloadResponse represents a download response
type DownloadResponse struct {
	DownloadURL    string `json:"download_url"`
	RemainingCount int    `json:"remaining_count"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}
