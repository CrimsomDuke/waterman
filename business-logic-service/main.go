package main

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	db "crimsomlabs.com/waterman/backend/db"
	"crimsomlabs.com/waterman/backend/internals/application/services"
	"crimsomlabs.com/waterman/backend/internals/infrastructure/repositories"
	"crimsomlabs.com/waterman/backend/internals/infrastructure/seeder"
	infraservices "crimsomlabs.com/waterman/backend/internals/infrastructure/services"
	"crimsomlabs.com/waterman/backend/internals/presentation/api_routes"
	"crimsomlabs.com/waterman/backend/internals/presentation/controllers"
	"crimsomlabs.com/waterman/backend/internals/presentation/middlewares"
)

// @title           Waterman API
// @version         1.0
// @description     Waterman API System for managing water research data.
// @BasePath        /api/v1
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and your JWT token.
func main() {
	log.SetPrefix("[BLS] ")

	// 1. Attempt to load local .env file (optional for dev)
	if err := godotenv.Load(); err != nil {
		log.Println("[BLS Config] No .env file found; using environment/default settings.")
	}

	port := getEnv("PORT", "5000")

	// Internal (server-to-server) URL of the MGS: used exclusively by the
	// infrastructure HTTP client for uploads/deletes.
	mediaGatewayURL := getEnv("MEDIA_GATEWAY_URL", "http://localhost:5001")

	// Public (browser-facing) media URL prefix: used exclusively by the
	// presentation layer when building media URL fields in JSON responses.
	mediaPublicURL := strings.TrimRight(os.Getenv("MEDIA_PUBLIC_URL"), "/")
	if mediaPublicURL == "" {
		mediaPublicURL = "/media"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	jwtExpirationSeconds := parseSeconds(getEnv("JWT_EXPIRATION", "3600"), 3600)
	seedAdminUsername := os.Getenv("SEED_ADMIN_USERNAME")
	seedAdminPassword := os.Getenv("SEED_ADMIN_PASSWORD")

	if jwtSecret == "" {
		log.Fatal("[BLS Config] JWT_SECRET is not set; refusing to start.")
	}

	// 2. Database bootstrap (runs pending Goose migrations)
	dsn := getEnv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=waterman_db port=5432 sslmode=disable")

	gormDB, err := db.InitDB(dsn)
	if err != nil {
		log.Fatalf("[BLS Database] Initialization failed: %v", err)
	}
	log.Println("[BLS Database] Initialized successfully")

	// 3. Idempotent base data seeding (roles + optional initial admin)
	if err := seeder.SeedBaseData(gormDB, seedAdminUsername, seedAdminPassword); err != nil {
		log.Printf("[BLS Seeder] Base data seeding failed: %v", err)
	}

	// 4. Dependency Injection (central hub)

	// Infrastructure Layer
	userRepo := repositories.NewUserRepository(gormDB)
	roleRepo := repositories.NewRoleRepository(gormDB)
	researcherRepo := repositories.NewResearcherRepository(gormDB)
	locationRepo := repositories.NewLocationRepository(gormDB)
	waterBodyRepo := repositories.NewWaterBodyRepository(gormDB)
	fieldResearchRepo := repositories.NewFieldResearchRepository(gormDB)
	flowAnalysisRepo := repositories.NewFlowAnalysisRepository(gormDB)
	turbidityAnalysisRepo := repositories.NewTurbidityAnalysisRepository(gormDB)
	waterBodyResearchRepo := repositories.NewWaterBodyResearchRepository(gormDB)
	publicPortalRepo := repositories.NewPublicPortalRepository(gormDB)
	tokenService := infraservices.NewTokenService(jwtSecret, jwtExpirationSeconds)
	mediaService := infraservices.NewMediaService(mediaGatewayURL)

	// Application Layer
	authService := services.NewAuthService(userRepo, roleRepo, researcherRepo, tokenService)
	userService := services.NewUserService(userRepo, roleRepo, researcherRepo)
	locationService := services.NewLocationService(locationRepo)
	mediaFileService := services.NewMediaFileService(mediaService, mediaPublicURL)
	waterBodyService := services.NewWaterBodyService(waterBodyRepo, locationRepo, mediaService, mediaPublicURL)
	fieldResearchService := services.NewFieldResearchService(fieldResearchRepo, researcherRepo, userRepo, waterBodyRepo)
	analysisService := services.NewAnalysisService(flowAnalysisRepo, turbidityAnalysisRepo, waterBodyResearchRepo)
	waterBodyResearchService := services.NewWaterBodyResearchService(waterBodyResearchRepo, mediaService, mediaPublicURL)
	publicPortalService := services.NewPublicPortalService(publicPortalRepo, waterBodyRepo, mediaPublicURL)

	// Presentation Layer
	authMiddleware := middlewares.NewAuthMiddleware(tokenService)
	authController := controllers.NewAuthController(authService)
	userController := controllers.NewUserController(userService)
	locationController := controllers.NewLocationController(locationService)
	mediaController := controllers.NewMediaController(mediaFileService)
	waterBodyController := controllers.NewWaterBodyController(waterBodyService)
	fieldResearchController := controllers.NewFieldResearchController(fieldResearchService)
	analysisController := controllers.NewAnalysisController(analysisService, waterBodyResearchService)
	publicController := controllers.NewPublicController(publicPortalService)

	// 5. HTTP server bootstrap
	r := gin.Default()

	// Set maximum multipart memory limit for proxied file uploads (32 MB)
	r.MaxMultipartMemory = 32 << 20

	api_routes.RegisterControllers(r, authController, userController, locationController, mediaController, waterBodyController, fieldResearchController, analysisController, publicController, authMiddleware)

	log.Printf("[Business Logic Service] Server starting on port :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("[BLS Server] Launch failed: %v", err)
	}
}

// Helper function to read environment variables with fallbacks
func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

// parseSeconds parses an integer-seconds string, falling back on failure
func parseSeconds(value string, fallback int64) int64 {
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil || seconds <= 0 {
		return fallback
	}
	return seconds
}
