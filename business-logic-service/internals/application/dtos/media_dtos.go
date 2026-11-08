package dtos

import (
	"time"

	"github.com/google/uuid"
)

// UploadedMediaResponse exposes the metadata of a proxied upload: the ID is
// assigned by the MGS; the remaining fields reflect the client-provided file
// descriptor (the current MGS does not return full metadata on upload).
type UploadedMediaResponse struct {
	ID            uuid.UUID `json:"id"`
	OriginalName  string    `json:"original_name"`
	MimeType      string    `json:"mime_type"`
	FileSizeBytes int64     `json:"file_size_bytes"`
	CreatedAt     time.Time `json:"created_at"`
}

// LinkMediaRequest is the payload that associates already-uploaded MGS media
// IDs with a target entity (e.g. a Water Body or a WaterBodyResearch).
type LinkMediaRequest struct {
	MediaIDs []uuid.UUID `json:"media_ids" binding:"required,min=1"`
}

// WaterBodyMediaListResponse exposes the media IDs attached to a Water Body gallery.
type WaterBodyMediaListResponse struct {
	WaterBodyID uuid.UUID   `json:"water_body_id"`
	MediaIDs    []uuid.UUID `json:"media_ids"`
}
