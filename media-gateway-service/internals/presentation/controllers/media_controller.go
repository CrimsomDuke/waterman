package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"crimsomlabs.com/waterman/internals/application/services"
	"crimsomlabs.com/waterman/internals/domain/utils/wrappers"
)

type MediaController struct {
	mediaService services.IMediaFileService
}

func NewMediaController(mediaService services.IMediaFileService) *MediaController {
	return &MediaController{
		mediaService: mediaService,
	}
}

// POST /api/v1/media
func (c *MediaController) Upload(ctx *gin.Context) {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("Missing 'file' field in form data"))
		return
	}

	fileStream, err := fileHeader.Open()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any]("Failed to open file stream"))
		return
	}
	defer fileStream.Close()

	result := c.mediaService.Upload(fileStream, fileHeader.Filename, fileHeader.Header.Get("Content-Type"), fileHeader.Size)
	if !result.Success {
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

// GET /api/v1/media/:id
func (c *MediaController) ServeFile(ctx *gin.Context) {
	id := ctx.Param("id")

	result := c.mediaService.GetByID(id)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == "media file not found" {
			ctx.JSON(http.StatusNotFound, result)
			return
		}
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.Header("Content-Type", result.Data.MimeType)
	ctx.File(result.Data.StoragePath)
}

// GET /api/v1/media
func (c *MediaController) List(ctx *gin.Context) {
	searchTerm := ctx.Query("searchTerm")
	pageNumber, _ := strconv.Atoi(ctx.DefaultQuery("pageNumber", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	searchQuery := wrappers.NewSearchQuery(searchTerm, pageNumber, pageSize)
	result := c.mediaService.List(searchQuery)

	ctx.JSON(http.StatusOK, result)
}

// DELETE /api/v1/media/:id
func (c *MediaController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	result := c.mediaService.Delete(id)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == "media file not found" {
			ctx.JSON(http.StatusNotFound, result)
			return
		}
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
