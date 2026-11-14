package api_routes

import (
	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	// Blank import required to register docs with swagger handler:
	_ "crimsomlabs.com/waterman/backend/docs"

	"crimsomlabs.com/waterman/backend/internals/presentation/controllers"
	"crimsomlabs.com/waterman/backend/internals/presentation/middlewares"
)

func RegisterControllers(r *gin.Engine,
	authController *controllers.AuthController,
	userController *controllers.UserController,
	locationController *controllers.LocationController,
	mediaController *controllers.MediaController,
	waterBodyController *controllers.WaterBodyController,
	fieldResearchController *controllers.FieldResearchController,
	analysisController *controllers.AnalysisController,
	publicController *controllers.PublicController,
	authMiddleware *middlewares.AuthMiddleware,
) {
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	api := r.Group("/api/v1")

	// Public endpoints (login, health, future public portal)
	authController.RegisterRoutes(api)

	// Protected endpoints
	userController.RegisterRoutes(api, authMiddleware)
	locationController.RegisterRoutes(api, authMiddleware)
	mediaController.RegisterRoutes(api, authMiddleware)
	waterBodyController.RegisterRoutes(api, authMiddleware)
	fieldResearchController.RegisterRoutes(api, authMiddleware)
	analysisController.RegisterRoutes(api, authMiddleware)
	publicController.RegisterRoutes(api) // Public portal: unauthenticated by design
}
