package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"love-notes-backend/internal/config"
	"love-notes-backend/internal/database"
	"love-notes-backend/internal/handlers"
	"love-notes-backend/internal/middleware"
	"love-notes-backend/internal/services"
	"love-notes-backend/internal/storage"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load("../env.local"); err != nil {
		log.Println("No env.local file found, using system environment variables")
	}

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.NewFirestore(cfg.GoogleCloudProject)
	if err != nil {
		log.Fatalf("Failed to initialize Firestore: %v", err)
	}
	defer db.Close()

	// Initialize storage
	storageClient, err := storage.NewGCS(cfg.GoogleCloudProject, cfg.GCSBucketName)
	if err != nil {
		log.Fatalf("Failed to initialize Google Cloud Storage: %v", err)
	}
	defer storageClient.Close()

	// Initialize services
	barcodeService := services.NewBarcodeService(db, cfg.FrontendBaseURL)
	designService := services.NewDesignService(db)
	mediaService := services.NewMediaService(storageClient)
	mintService := services.NewMintService(db, storageClient)
	cardService := services.NewCardService(db, storageClient)
	lifecycleService := services.NewLifecycleService(db, storageClient)

	// Initialize handlers
	barcodeHandler := handlers.NewBarcodeHandler(barcodeService)
	designHandler := handlers.NewDesignHandler(designService)
	mediaHandler := handlers.NewMediaHandler(mediaService)
	mintHandler := handlers.NewMintHandler(mintService)
	cardHandler := handlers.NewCardHandler(cardService)

	// Set up Gin router
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"}
	router.Use(cors.New(corsConfig))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().UTC(),
			"version":   "1.0.0",
		})
	})

	// API routes
	api := router.Group("/api")
	api.Use(middleware.RequestID())
	api.Use(middleware.Logger())

	// Barcode routes
	barcodeRoutes := api.Group("/barcode")
	{
		barcodeRoutes.GET("/validate/:code", barcodeHandler.ValidateBarcode)
		barcodeRoutes.POST("/mark-used/:code", barcodeHandler.MarkBarcodeUsed)
		barcodeRoutes.POST("/generate", middleware.Auth(), barcodeHandler.GenerateBarcode) // Admin only
		barcodeRoutes.GET("/qr/:code", barcodeHandler.GenerateQRCode)                      // Generate QR code for existing barcode
		barcodeRoutes.POST("/generate-with-qr", barcodeHandler.GenerateQRCodeWithBarcode)  // Generate barcode + QR code
		barcodeRoutes.GET("/display/:code", barcodeHandler.DisplayQRCode)                  // Display QR code page
	}

	// Design routes
	designRoutes := api.Group("/design")
	{
		designRoutes.POST("", designHandler.CreateDesign)
		designRoutes.GET("/:id", designHandler.GetDesign)
		designRoutes.PUT("/:id", designHandler.UpdateDesign)
		designRoutes.DELETE("/:id", designHandler.DeleteDesign)
	}

	// Media routes
	mediaRoutes := api.Group("/media")
	{
		mediaRoutes.POST("/upload", mediaHandler.UploadMedia)
		mediaRoutes.GET("/:id", mediaHandler.GetMedia)
		mediaRoutes.DELETE("/:id", mediaHandler.DeleteMedia)
	}

	// Mint routes
	mintRoutes := api.Group("/mint")
	{
		mintRoutes.POST("/:designId", mintHandler.MintCard)
		mintRoutes.GET("/preview/:designId", mintHandler.GetPreview)
	}

	// Card routes
	cardRoutes := api.Group("/card")
	{
		cardRoutes.GET("/:barcode", cardHandler.GetCard)
		cardRoutes.POST("/:barcode/download", cardHandler.DownloadCard)
		cardRoutes.GET("/:barcode/download-status", cardHandler.GetDownloadStatus)
	}

	// Admin routes (require authentication)
	adminRoutes := api.Group("/admin")
	adminRoutes.Use(middleware.Auth())
	{
		adminRoutes.POST("/cleanup", func(c *gin.Context) {
			go lifecycleService.RunCleanup(context.Background())
			c.JSON(http.StatusOK, gin.H{"message": "Cleanup started"})
		})
		adminRoutes.GET("/stats", handlers.GetStats(db))
	}

	// Create HTTP server
	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Start lifecycle service
	go lifecycleService.StartScheduler(context.Background())

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
