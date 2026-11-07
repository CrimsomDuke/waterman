package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"crimsomlabs.com/waterman/db"
	"crimsomlabs.com/waterman/internals/application/services"
	"crimsomlabs.com/waterman/internals/infrastructure/repositories"
	"crimsomlabs.com/waterman/internals/presentation/controllers"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	// Blank import required to register docs with swagger handler:
	_ "crimsomlabs.com/waterman/docs"
)

// @title           Media Gateway Service API
// @version         1.0
// @description     Local media storage proxy and metadata manager.
// @BasePath        /api/v1
func main() {
	// 1. Attempt to load local .env file (optional for dev)
	if err := godotenv.Load(); err != nil {
		log.Println("[MGS Config] No .env file found; using environment/default settings.")
	}

	// 2. Load Environment Configurations with fallback defaults
	dsn := getEnv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=db_media port=5432 sslmode=disable")
	storageDir := getEnv("STORAGE_PATH", "./local_storage")
	baseURL := getEnv("SERVICE_BASE_URL", "http://localhost:5001")
	port := getEnv("PORT", "5001")

	// Ensure local storage volume directory exists on disk
	if err := os.MkdirAll(storageDir, 0755); err != nil {
		log.Fatalf("[MGS Storage] Failed to create storage directory: %v", err)
	}

	// 3. Initialize Database & Run Embedded Goose Migrations
	gormDB, err := db.InitDB(dsn)
	if err != nil {
		log.Fatalf("[MGS Database] Initialization failed: %v", err)
	}

	// -------------------------------------------------------------
	// 4. ONION ARCHITECTURE DEPENDENCY INJECTION TREE
	// -------------------------------------------------------------

	// Infrastructure Layer
	mediaRepo := repositories.NewMediaFileRepository(gormDB)

	// Application Layer (Injects Repository)
	mediaService := services.NewMediaFileService(mediaRepo, storageDir, baseURL)

	// Presentation Layer (Injects Service)
	mediaController := controllers.NewMediaController(mediaService)

	// -------------------------------------------------------------
	// 5. GIN ROUTER CONFIGURATION
	// -------------------------------------------------------------
	r := gin.Default()

	// Set maximum multipart memory limit for file uploads (32 MB)
	r.MaxMultipartMemory = 32 << 20

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	{
		api.POST("/media", mediaController.Upload)
		api.GET("/media/:id", mediaController.ServeFile)
		api.GET("/media", mediaController.List)
		api.DELETE("/media/:id", mediaController.Delete)
	}

	// 6. Start HTTP Server
	log.Printf("[Media Gateway Service] Server starting on port :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("[MGS Server] Launch failed: %v", err)
	}
}

// Helper function to read environment variables with fallbacks
func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
