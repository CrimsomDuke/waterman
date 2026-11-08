package services

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"crimsomlabs.com/waterman/internals/application/dtos"
	"crimsomlabs.com/waterman/internals/domain/models"
	"crimsomlabs.com/waterman/internals/domain/repositories"
	"crimsomlabs.com/waterman/internals/domain/utils/wrappers"
	"github.com/google/uuid"
)

type IMediaFileService interface {
	Upload(fileStream io.Reader, originalFilename string, mimeType string, fileSize int64) wrappers.BaseResult[dtos.UploadMediaResponse]
	GetByID(id string) wrappers.BaseResult[*models.MediaFile]
	GetByIDs(ids []string) (wrappers.PagedResult[*models.MediaFile], error)
	List(searchQuery *wrappers.SearchQuery) wrappers.PagedResult[*models.MediaFile]
	Delete(id string) wrappers.BaseResult[bool]
}

type mediaFileService struct {
	mediaRepo  repositories.IMediaFileRepository
	storageDir string
	baseURL    string
}

func NewMediaFileService(
	mediaRepo repositories.IMediaFileRepository,
	storageDir string,
	baseURL string,
) IMediaFileService {
	return &mediaFileService{
		mediaRepo:  mediaRepo,
		storageDir: storageDir,
		baseURL:    baseURL,
	}
}

func (s *mediaFileService) Upload(fileStream io.Reader, originalFilename string, mimeType string, fileSize int64) wrappers.BaseResult[dtos.UploadMediaResponse] {
	fileID := uuid.New()
	ext := filepath.Ext(originalFilename)
	savedFileName := fmt.Sprintf("%s%s", fileID, ext)
	diskPath := filepath.Join(s.storageDir, savedFileName)

	// Stream binary directly to physical disk volume
	dstFile, err := os.Create(diskPath)
	if err != nil {
		return wrappers.NewErrorBaseResult[dtos.UploadMediaResponse](fmt.Sprintf("failed to create file on disk: %v", err))
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, fileStream); err != nil {
		_ = os.Remove(diskPath) // Cleanup partial file
		return wrappers.NewErrorBaseResult[dtos.UploadMediaResponse](fmt.Sprintf("failed to write file bytes to disk: %v", err))
	}

	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	mediaModel := &models.MediaFile{
		ID:            fileID,
		OriginalName:  originalFilename,
		MimeType:      mimeType,
		FileSizeBytes: fileSize,
		StoragePath:   diskPath,
	}

	if err := s.mediaRepo.Create(mediaModel); err != nil {
		_ = os.Remove(diskPath) // Roll back disk write if DB fails
		return wrappers.NewErrorBaseResult[dtos.UploadMediaResponse](fmt.Sprintf("failed to save media record to database: %v", err))
	}

	accessURL := fmt.Sprintf("%s/api/v1/media/%s", s.baseURL, fileID)

	return wrappers.NewSuccessBaseResult(dtos.UploadMediaResponse{
		ID:  fileID.String(),
		URL: accessURL,
	})
}

func (s *mediaFileService) GetByID(id string) wrappers.BaseResult[*models.MediaFile] {
	media, err := s.mediaRepo.GetByID(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[*models.MediaFile](fmt.Sprintf("failed to fetch media file: %v", err))
	}
	if media == nil {
		return wrappers.NewErrorBaseResult[*models.MediaFile]("media file not found")
	}

	return wrappers.NewSuccessBaseResult(media)
}

func (s *mediaFileService) List(searchQuery *wrappers.SearchQuery) wrappers.PagedResult[*models.MediaFile] {
	if searchQuery == nil {
		searchQuery = wrappers.NewSearchQuery("", 1, 10)
	}

	result, err := s.mediaRepo.List(searchQuery)
	if err != nil {
		return wrappers.NewErrorPagedResult[*models.MediaFile](searchQuery.PageNumber, searchQuery.PageSize, err.Error())
	}

	return result
}

func (s *mediaFileService) Delete(id string) wrappers.BaseResult[bool] {
	media, err := s.mediaRepo.GetByID(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to locate media record: %v", err))
	}
	if media == nil {
		return wrappers.NewErrorBaseResult[bool]("media file not found")
	}

	if err := s.mediaRepo.Delete(id); err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to delete media database record: %v", err))
	}

	// Delete from local disk volume
	_ = os.Remove(media.StoragePath)

	return wrappers.NewSuccessBaseResult(true)
}

func (s *mediaFileService) GetByIDs(ids []string) (wrappers.PagedResult[*models.MediaFile], error) {
	if len(ids) == 0 {
		return wrappers.NewErrorPagedResult[*models.MediaFile](1, 0, "no IDs provided"), nil
	}

	return s.mediaRepo.GetByIDs(ids)
}
