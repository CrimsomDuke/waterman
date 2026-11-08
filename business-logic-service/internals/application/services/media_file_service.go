package services

import (
	"context"
	"fmt"
	"io"
	"time"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	domservices "crimsomlabs.com/waterman/backend/internals/domain/services"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

type IMediaFileService interface {
	// Upload proxies the client's multipart upload straight through to the
	// MGS, returning the stored media metadata: the MediaID comes from the
	// MGS; the remaining fields reflect the client-provided file descriptor.
	Upload(ctx context.Context, fileStream io.Reader, filename, mimeType string, fileSize int64) wrappers.BaseResult[*dtos.UploadedMediaResponse]
}

type mediaFileService struct {
	mediaService domservices.MediaService
}

func NewMediaFileService(mediaService domservices.MediaService) IMediaFileService {
	return &mediaFileService{
		mediaService: mediaService,
	}
}

func (s *mediaFileService) Upload(ctx context.Context, fileStream io.Reader, filename, mimeType string, fileSize int64) wrappers.BaseResult[*dtos.UploadedMediaResponse] {
	metadata, err := s.mediaService.SaveMediaFile(ctx, fileStream, filename, mimeType)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.UploadedMediaResponse](fmt.Sprintf("failed to store file on the Media Gateway Service: %v", err))
	}

	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	return wrappers.NewSuccessBaseResult(&dtos.UploadedMediaResponse{
		ID:            metadata.ID,
		OriginalName:  filename,
		MimeType:      mimeType,
		FileSizeBytes: fileSize,
		CreatedAt:     time.Now(),
	})
}
