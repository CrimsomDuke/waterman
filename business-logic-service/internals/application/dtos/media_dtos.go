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
	URL           string    `json:"url"`
}

// LinkMediaRequest is the payload that associates already-uploaded MGS media
// IDs with a target entity (e.g. a Water Body or a WaterBodyResearch).
type LinkMediaRequest struct {
	MediaIDs []uuid.UUID `json:"media_ids" binding:"required,min=1"`
}

// WaterBodyMediaItemResponse exposes a single gallery entry: the external
// MediaFile ID (opaque UUID managed by the MGS) plus a ready-to-use access
// URL pointing at the MGS, which streams the bytes directly.
type WaterBodyMediaItemResponse struct {
	ID  uuid.UUID `json:"id"`
	URL string    `json:"url"`
}

// WaterBodyMediaListResponse exposes the media attached to a Water Body
// gallery. MediaIDs preserves the raw opaque IDs; Media adds the MGS access
// URL for each entry as a convenience for clients.
type WaterBodyMediaListResponse struct {
	WaterBodyID uuid.UUID                    `json:"water_body_id"`
	MediaIDs    []uuid.UUID                  `json:"media_ids"`
	Media       []WaterBodyMediaItemResponse `json:"media"`
}
