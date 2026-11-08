package services

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"
)

// MediaFileMetadata represents the metadata returned by the Media Gateway
// Service (MGS) for a file it manages.
type MediaFileMetadata struct {
	ID            uuid.UUID `json:"id"`
	OriginalName  string    `json:"original_name"`
	MimeType      string    `json:"mime_type"`
	FileSizeBytes int64     `json:"file_size_bytes"`
	CreatedAt     time.Time `json:"created_at"`
}

// MediaService defines the required operations for interacting with the MGS.
type MediaService interface {
	// SaveMediaFile acts as a proxy for uploading files to the MGS. The BLS
	// never stores binaries: the stream is forwarded to the MGS and the
	// resulting metadata (which contains the MediaFile ID) is returned.
	SaveMediaFile(ctx context.Context, fileStream io.Reader, filename, mimeType string) (*MediaFileMetadata, error)

	// GetMediaFile retrieves media metadata from the MGS by ID.
	GetMediaFile(ctx context.Context, mediaID uuid.UUID) (*MediaFileMetadata, error)

	// DeleteMediaFile instructs the MGS to permanently remove a file. A file
	// that no longer exists on the MGS is treated as successfully removed.
	DeleteMediaFile(ctx context.Context, mediaID uuid.UUID) error
}
