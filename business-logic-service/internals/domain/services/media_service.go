package services

import (
	"context"
	"io"

	"github.com/google/uuid"
)

// MediaFileMetadata represents the metadata the MGS can report about a file
// it manages. NOTE: the current MGS upload endpoint only returns the file ID
// (plus an access URL); the remaining fields are filled by the callers when
// known and are not authoritative MGS data.
type MediaFileMetadata struct {
	ID            uuid.UUID `json:"id"`
	OriginalName  string    `json:"original_name"`
	MimeType      string    `json:"mime_type"`
	FileSizeBytes int64     `json:"file_size_bytes"`
	CreatedAt     string    `json:"created_at"`
}

// MediaService defines the required operations for interacting with the MGS.
type MediaService interface {
	// SaveMediaFile acts as a proxy for uploading files to the MGS. The BLS
	// never stores binaries: the stream is forwarded to the MGS and the
	// resulting MediaFile ID is returned (other fields may be empty).
	SaveMediaFile(ctx context.Context, fileStream io.Reader, filename, mimeType string) (*MediaFileMetadata, error)

	// DeleteMediaFile instructs the MGS to permanently remove a file. A file
	// that no longer exists on the MGS is treated as successfully removed.
	DeleteMediaFile(ctx context.Context, mediaID uuid.UUID) error
}
