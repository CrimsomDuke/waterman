package controllers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/internals/domain/models"
	"crimsomlabs.com/waterman/internals/domain/repositories"
	"crimsomlabs.com/waterman/internals/domain/utils/wrappers"
)

type MediaController struct {
	mediaRepository repositories.IMediaFileRepository
	storageDir      string
	baseURL         string
}

func NewMediaController(
	mediaRepo repositories.IMediaFileRepository,
	storageDir string,
	baseURL string,
) *MediaController {
	return &MediaController{
		mediaRepository: mediaRepo,
		storageDir:      storageDir,
		baseURL:         baseURL,
	}
}

// POST /api/v1/media
func (c *MediaController) Upload(ctx *gin.Context) {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing 'file' field in multipart form data",
		})
		return
	}

	srcFile, err := fileHeader.Open()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read file stream",
		})
		return
	}
	defer srcFile.Close()

	// Generate UUID & preserve original extension
	fileID := uuid.New()
	ext := filepath.Ext(fileHeader.Filename)
	savedFileName := fmt.Sprintf("%s%s", fileID, ext)
	diskPath := filepath.Join(c.storageDir, savedFileName)

	// Stream binary to local storage directory/volume
	dstFile, err := os.Create(diskPath)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create target file on disk storage",
		})
		return
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		_ = os.Remove(diskPath) // Clean up partial file write
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to write raw bytes to disk volume",
		})
		return
	}

	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	// Persist metadata via repository
	mediaModel := &models.MediaFile{
		ID:            fileID,
		OriginalName:  fileHeader.Filename,
		MimeType:      mimeType,
		FileSizeBytes: fileHeader.Size,
		StoragePath:   diskPath,
	}

	if err := c.mediaRepository.Create(mediaModel); err != nil {
		_ = os.Remove(diskPath) // Roll back physical file if DB insert fails
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to save file metadata record",
		})
		return
	}

	accessURL := fmt.Sprintf("%s/api/v1/media/%s", c.baseURL, fileID)

	ctx.JSON(http.StatusCreated, gin.H{
		"id":  fileID,
		"url": accessURL,
	})
}

// GET /api/v1/media/:id
func (c *MediaController) ServeFile(ctx *gin.Context) {
	id := ctx.Param("id")

	media, err := c.mediaRepository.GetByID(id)
	if err != nil {
		if errors.Is(err, repositories.ErrMediaNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "Media file not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve media record",
		})
		return
	}

	ctx.Header("Content-Type", media.MimeType)
	ctx.File(media.StoragePath)
}

// GET /api/v1/media
func (c *MediaController) List(ctx *gin.Context) {
	searchTerm := ctx.Query("searchTerm")
	pageNumber, _ := strconv.Atoi(ctx.DefaultQuery("pageNumber", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	searchQuery := wrappers.NewSearchQuery(searchTerm, pageNumber, pageSize)

	result, err := c.mediaRepository.List(searchQuery)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// DELETE /api/v1/media/:id
func (c *MediaController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	media, err := c.mediaRepository.GetByID(id)
	if err != nil {
		if errors.Is(err, repositories.ErrMediaNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "Media file not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch media metadata",
		})
		return
	}

	if err := c.mediaRepository.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to remove database record",
		})
		return
	}

	// Delete file from disk volume
	_ = os.Remove(media.StoragePath)

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Media file successfully deleted",
	})
}
