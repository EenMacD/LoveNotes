package config

import (
	"os"
	"strconv"
)

// Config holds all configuration values
type Config struct {
	// Server configuration
	Port            string
	Environment     string
	FrontendBaseURL string // base URL for the frontend, used when generating QR links

	// Google Cloud configuration
	GoogleCloudProject string
	GCSBucketName      string
	GCSBucketRegion    string

	// Security configuration
	JWTSecret string

	// App configuration
	MaxFileSize         int64 // in bytes
	AllowedFileTypes    []string
	CardExpiryDays      int
	MaxDownloadsPerCard int
	AutoCleanupEnabled  bool
	CleanupInterval     int // in hours
}

// Load loads configuration from environment variables with defaults
func Load() *Config {
	return &Config{
		// Server
		Port:            getEnv("PORT", "8080"),
		Environment:     getEnv("ENVIRONMENT", "development"),
		FrontendBaseURL: getEnv("FRONTEND_BASE_URL", "http://localhost:3000"),

		// Google Cloud
		GoogleCloudProject: getEnv("GOOGLE_CLOUD_PROJECT", ""),
		GCSBucketName:      getEnv("GCS_BUCKET_NAME", "love-notes-media"),
		GCSBucketRegion:    getEnv("GCS_BUCKET_REGION", "us-central1"),

		// Security
		JWTSecret: getEnv("JWT_SECRET", "your-secret-key"),

		// App
		MaxFileSize:         getEnvInt64("MAX_FILE_SIZE", 10*1024*1024), // 10MB
		AllowedFileTypes:    []string{"image/jpeg", "image/png", "image/gif", "image/webp"},
		CardExpiryDays:      getEnvInt("CARD_EXPIRY_DAYS", 30),
		MaxDownloadsPerCard: getEnvInt("MAX_DOWNLOADS_PER_CARD", 1),
		AutoCleanupEnabled:  getEnvBool("AUTO_CLEANUP_ENABLED", true),
		CleanupInterval:     getEnvInt("CLEANUP_INTERVAL", 24), // 24 hours
	}
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt gets an environment variable as integer with a default value
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvInt64 gets an environment variable as int64 with a default value
func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvBool gets an environment variable as boolean with a default value
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
