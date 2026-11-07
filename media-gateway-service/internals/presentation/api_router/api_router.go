package api_router

import (
	"crimsomlabs.com/waterman/internals/presentation/controllers"
	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	// Blank import required to register docs with swagger handler:
	_ "crimsomlabs.com/waterman/docs"
)

func RegisterControllers(r *gin.Engine,
	mediaController *controllers.MediaController,
) {
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	api := r.Group("/api/v1")
	mediaController.RegisterRoutes(api)

}
