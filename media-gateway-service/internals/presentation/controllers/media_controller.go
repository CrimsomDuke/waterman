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

func (c *MediaController) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("/media", c.Upload)
	g.GET("/media/:id", c.ServeFile)
	g.GET("/media", c.List)
	g.DELETE("/media/:id", c.Delete)
}

// POST /api/v1/media

// Upload godoc
// @Summary 	Upload a media file
// @Description  Uploads a media file to the server and returns its metadata.
// @Tags 		Media
// @Accept 		multipart/form-data
// @Produce 	json
// @Param 		file formData file true "Media file to upload"
// @Success 	201 {object} wrappers.BaseResult[dtos.UploadMediaResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/media [post]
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
// ServeFile godoc
// @Summary 	Serve a media file
// @Description  Serves the media file with the given ID.
// @Tags 		Media
// @Produce 	application/octet-stream
// @Param 		id path string true "Media file ID"
// @Success 	200 {file} file
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/media/{id} [get]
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

// Getall  godoc
// @Summary 	List media files
// @Description Lists media files with optional search and pagination.
// @Tags 		Media
// @Produce 	json
// @Param 		searchTerm query string false "Search term for filtering media files"
// @Param 		pageNumber query int false "Page number for pagination" default(1)
// @Param 		pageSize query int false "Page size for pagination" default(10)
// @Router 		/media [get]
func (c *MediaController) List(ctx *gin.Context) {
	searchTerm := ctx.Query("searchTerm")
	pageNumber, _ := strconv.Atoi(ctx.DefaultQuery("pageNumber", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	searchQuery := wrappers.NewSearchQuery(searchTerm, pageNumber, pageSize)
	result := c.mediaService.List(searchQuery)

	ctx.JSON(http.StatusOK, result)
}

// DELETE /api/v1/media/:id

// Delete godoc
// @Summary 	Delete a media file
// @Description  Deletes the media file with the given ID.
// @Tags 		Media
// @Param 		id path string true "Media file ID"
// @Success 	200 {object} wrappers.BaseResult[bool]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/media/{id} [delete]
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

// Delete godoc
// @Summary 	Gets media files by IDs
// @Description  Retrieves media files with the given IDs.
// @Tags 		Media
// @Param 		ids query []string true "List of media file IDs"
// @Success 	200 {object} wrappers.PagedResult[*models.MediaFile]
// @Router 		/media?ids=[] [get]
func (c *MediaController) GetByIDs(ctx *gin.Context) {
	ids := ctx.QueryArray("ids")
	if len(ids) == 0 {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("No IDs provided"))
		return
	}

	result, err := c.mediaService.GetByIDs(ids)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, result)
}
