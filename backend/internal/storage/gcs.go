package storage

import (
    "context"
    "fmt"
    "io"
    "mime/multipart"
    "os"
    "path/filepath"
    "strings"
    "time"
    "net/url"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// GCSClient wraps the Google Cloud Storage client
type GCSClient struct {
	client     *storage.Client
	bucketName string
}

// NewGCS creates a new Google Cloud Storage client
func NewGCS(projectID, bucketName string) (*GCSClient, error) {
	ctx := context.Background()

	var client *storage.Client
	var err error

	// Check if we're using the storage emulator
	if emulatorHost := os.Getenv("STORAGE_EMULATOR_HOST"); emulatorHost != "" {
		// Use the emulator
		client, err = storage.NewClient(ctx, option.WithoutAuthentication(), option.WithEndpoint(emulatorHost))
		if err != nil {
			return nil, fmt.Errorf("failed to create GCS emulator client: %w", err)
		}
	} else {
		// Use real GCS
		client, err = storage.NewClient(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to create GCS client: %w", err)
		}
	}

	return &GCSClient{
		client:     client,
		bucketName: bucketName,
	}, nil
}

// Close closes the GCS client
func (gcs *GCSClient) Close() error {
	return gcs.client.Close()
}

// UploadFile uploads a file to Google Cloud Storage
func (gcs *GCSClient) UploadFile(ctx context.Context, file multipart.File, header *multipart.FileHeader, objectPath string) (*UploadResult, error) {
	// Create object handle
	obj := gcs.client.Bucket(gcs.bucketName).Object(objectPath)

	// Create writer
	writer := obj.NewWriter(ctx)
	writer.ContentType = header.Header.Get("Content-Type")
	writer.Metadata = map[string]string{
		"original-name": header.Filename,
		"uploaded-at":   time.Now().UTC().Format(time.RFC3339),
	}

	// Copy file content
	size, err := io.Copy(writer, file)
	if err != nil {
		writer.Close()
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	// Close writer
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close writer: %w", err)
	}

	// Get object attributes
	attrs, err := obj.Attrs(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get object attributes: %w", err)
	}

	return &UploadResult{
		ObjectPath:  objectPath,
		Size:        size,
		ContentType: attrs.ContentType,
		UploadedAt:  attrs.Created,
		ETag:        attrs.Etag,
		PublicURL:   gcs.getPublicURL(objectPath),
	}, nil
}

// GenerateSignedURL generates a signed URL for accessing an object
func (gcs *GCSClient) GenerateSignedURL(ctx context.Context, objectPath string, expiration time.Duration) (string, error) {
    // When running with the storage emulator, build a direct download URL.
    // Prefer a LAN-accessible host if provided so mobile devices can fetch images.
    if emulatorHost := os.Getenv("STORAGE_EMULATOR_HOST"); emulatorHost != "" {
        publicBase := strings.TrimRight(os.Getenv("STORAGE_EMULATOR_PUBLIC_HOST"), "/")
        if publicBase == "" {
            publicBase = strings.TrimRight(emulatorHost, "/")
        }
        bucket := url.PathEscape(gcs.bucketName)
        object := url.PathEscape(objectPath)
        return fmt.Sprintf("%s/download/storage/v1/b/%s/o/%s?alt=media", publicBase, bucket, object), nil
    }

    opts := &storage.SignedURLOptions{
        Scheme:  storage.SigningSchemeV4,
        Method:  "GET",
        Expires: time.Now().Add(expiration),
    }

    url, err := gcs.client.Bucket(gcs.bucketName).SignedURL(objectPath, opts)
    if err != nil {
        return "", fmt.Errorf("failed to generate signed URL: %w", err)
    }

    return url, nil
}

// DeleteObject deletes an object from Google Cloud Storage
func (gcs *GCSClient) DeleteObject(ctx context.Context, objectPath string) error {
	obj := gcs.client.Bucket(gcs.bucketName).Object(objectPath)
	if err := obj.Delete(ctx); err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}
	return nil
}

// ObjectExists checks if an object exists in the bucket
func (gcs *GCSClient) ObjectExists(ctx context.Context, objectPath string) (bool, error) {
	obj := gcs.client.Bucket(gcs.bucketName).Object(objectPath)
	_, err := obj.Attrs(ctx)
	if err != nil {
		if err == storage.ErrObjectNotExist {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// UploadFromBytes uploads content from byte slice
func (gcs *GCSClient) UploadFromBytes(ctx context.Context, data []byte, objectPath, contentType string) error {
	obj := gcs.client.Bucket(gcs.bucketName).Object(objectPath)
	writer := obj.NewWriter(ctx)
	writer.ContentType = contentType
	writer.Metadata = map[string]string{
		"uploaded-at": time.Now().UTC().Format(time.RFC3339),
	}

	if _, err := writer.Write(data); err != nil {
		writer.Close()
		return fmt.Errorf("failed to write data: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close writer: %w", err)
	}

	return nil
}

// DownloadObject downloads an object as bytes
func (gcs *GCSClient) DownloadObject(ctx context.Context, objectPath string) ([]byte, error) {
	obj := gcs.client.Bucket(gcs.bucketName).Object(objectPath)
	reader, err := obj.NewReader(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create reader: %w", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read object: %w", err)
	}

	return data, nil
}

// ListObjects lists objects with a given prefix
func (gcs *GCSClient) ListObjects(ctx context.Context, prefix string) ([]ObjectInfo, error) {
	query := &storage.Query{Prefix: prefix}
	iter := gcs.client.Bucket(gcs.bucketName).Objects(ctx, query)

	var objects []ObjectInfo
	for {
		attrs, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to iterate objects: %w", err)
		}

		objects = append(objects, ObjectInfo{
			Name:        attrs.Name,
			Size:        attrs.Size,
			ContentType: attrs.ContentType,
			Created:     attrs.Created,
			Updated:     attrs.Updated,
			ETag:        attrs.Etag,
		})
	}

	return objects, nil
}

// DeleteExpiredObjects deletes objects that match a prefix and are older than the given duration
func (gcs *GCSClient) DeleteExpiredObjects(ctx context.Context, prefix string, olderThan time.Duration) (int, error) {
	cutoffTime := time.Now().Add(-olderThan)
	query := &storage.Query{Prefix: prefix}
	iter := gcs.client.Bucket(gcs.bucketName).Objects(ctx, query)

	var deletedCount int
	for {
		attrs, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return deletedCount, fmt.Errorf("failed to iterate objects: %w", err)
		}

		// Check if object is older than cutoff time
		if attrs.Created.Before(cutoffTime) {
			if err := gcs.DeleteObject(ctx, attrs.Name); err != nil {
				// Log error but continue with other objects
				continue
			}
			deletedCount++
		}
	}

	return deletedCount, nil
}

// SetObjectLifecycle sets lifecycle rules for the bucket
func (gcs *GCSClient) SetObjectLifecycle(ctx context.Context, rules []storage.LifecycleRule) error {
	bucket := gcs.client.Bucket(gcs.bucketName)
	attrs := storage.BucketAttrsToUpdate{
		Lifecycle: &storage.Lifecycle{
			Rules: rules,
		},
	}

	if _, err := bucket.Update(ctx, attrs); err != nil {
		return fmt.Errorf("failed to update bucket lifecycle: %w", err)
	}

	return nil
}

// CopyObject copies an object from one path to another
func (gcs *GCSClient) CopyObject(ctx context.Context, srcPath, destPath string) error {
	src := gcs.client.Bucket(gcs.bucketName).Object(srcPath)
	dest := gcs.client.Bucket(gcs.bucketName).Object(destPath)

	_, err := dest.CopierFrom(src).Run(ctx)
	if err != nil {
		return fmt.Errorf("failed to copy object: %w", err)
	}

	return nil
}

// MakeObjectPublic makes an object publicly accessible
func (gcs *GCSClient) MakeObjectPublic(ctx context.Context, objectPath string) error {
    // The fake GCS emulator does not implement ACLs. When running against an emulator,
    // treat this as a no-op so development flows don't fail.
    if os.Getenv("STORAGE_EMULATOR_HOST") != "" {
        return nil
    }
    obj := gcs.client.Bucket(gcs.bucketName).Object(objectPath)
    acl := obj.ACL()

    err := acl.Set(ctx, storage.AllUsers, storage.RoleReader)
    if err != nil {
        return fmt.Errorf("failed to make object public: %w", err)
    }

    return nil
}

// Helper methods

// getPublicURL constructs the public URL for an object
func (gcs *GCSClient) getPublicURL(objectPath string) string {
	return fmt.Sprintf("https://storage.googleapis.com/%s/%s", gcs.bucketName, objectPath)
}

// GenerateObjectPath generates a unique object path for uploads
func GenerateObjectPath(prefix, originalFilename string) string {
	timestamp := time.Now().Format("2006/01/02")
	filename := sanitizeFilename(originalFilename)
	return fmt.Sprintf("%s/%s/%d_%s", prefix, timestamp, time.Now().UnixNano(), filename)
}

// sanitizeFilename removes or replaces characters that might cause issues
func sanitizeFilename(filename string) string {
	// Remove path separators and other problematic characters
	cleaned := strings.ReplaceAll(filename, "/", "_")
	cleaned = strings.ReplaceAll(cleaned, "\\", "_")
	cleaned = strings.ReplaceAll(cleaned, " ", "_")

	// Keep only the last part (actual filename) if there are any path separators
	cleaned = filepath.Base(cleaned)

	return cleaned
}

// Data structures

// UploadResult represents the result of a file upload
type UploadResult struct {
	ObjectPath  string    `json:"object_path"`
	Size        int64     `json:"size"`
	ContentType string    `json:"content_type"`
	UploadedAt  time.Time `json:"uploaded_at"`
	ETag        string    `json:"etag"`
	PublicURL   string    `json:"public_url"`
}

// ObjectInfo represents information about a stored object
type ObjectInfo struct {
	Name        string    `json:"name"`
	Size        int64     `json:"size"`
	ContentType string    `json:"content_type"`
	Created     time.Time `json:"created"`
	Updated     time.Time `json:"updated"`
	ETag        string    `json:"etag"`
}

// Bucket lifecycle management

// SetupDefaultLifecycleRules sets up default lifecycle rules for the bucket
func (gcs *GCSClient) SetupDefaultLifecycleRules(ctx context.Context) error {
	rules := []storage.LifecycleRule{
		{
			Action: storage.LifecycleAction{Type: "Delete"},
			Condition: storage.LifecycleCondition{
				AgeInDays: 35, // Delete objects older than 35 days (5 days after card expiry)
			},
		},
		{
			Action: storage.LifecycleAction{Type: "Delete"},
			Condition: storage.LifecycleCondition{
				MatchesPrefix: []string{"temp/"},
				AgeInDays:     1, // Delete temp files after 1 day
			},
		},
	}

	return gcs.SetObjectLifecycle(ctx, rules)
}
