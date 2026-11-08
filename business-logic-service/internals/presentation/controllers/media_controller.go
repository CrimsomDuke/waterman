package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	appservices "crimsomlabs.com/waterman/backend/internals/application/services"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
	"crimsomlabs.com/waterman/backend/internals/presentation/middlewares"
)

type MediaController struct {
	mediaService appservices.IMediaFileService
}

func NewMediaController(mediaService appservices.IMediaFileService) *MediaController {
	return &MediaController{
		mediaService: mediaService,
	}
}

// RegisterRoutes registers the media proxy endpoint. Uploading is available to
// any authenticated user (Admins and Technicians alike).
func (c *MediaController) RegisterRoutes(g *gin.RouterGroup, authMiddleware *middlewares.AuthMiddleware) {
	media := g.Group("/media", authMiddleware.Handle())
	media.POST("", c.Upload)
}

// POST /api/v1/media

// Upload godoc
// @Summary 	Upload a media file
// @Description Proxies the file upload to the Media Gateway Service (MGS) and returns the stored media metadata.
// @Tags 		Media
// @Accept 		multipart/form-data
// @Produce 	json
// @Security 	BearerAuth
// @Param 		file formData file true "Media file to upload"
// @Success 	201 {object} wrappers.BaseResult[dtos.UploadedMediaResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	401 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/media [post]
func (c *MediaController) Upload(ctx *gin.Context) {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("missing 'file' field in form data"))
		return
	}

	fileStream, err := fileHeader.Open()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any]("failed to open file stream"))
		return
	}
	defer fileStream.Close()

	mimeType := fileHeader.Header.Get("Content-Type")
	result := c.mediaService.Upload(ctx.Request.Context(), fileStream, fileHeader.Filename, mimeType, fileHeader.Size)
	if !result.Success {
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusCreated, result)
}
