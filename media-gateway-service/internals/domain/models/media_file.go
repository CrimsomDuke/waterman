package models

import (
	"time"

	"github.com/google/uuid"
)

type MediaFile struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	OriginalName  string    `gorm:"column:original_name;not null" json:"original_name"`
	MimeType      string    `gorm:"column:mime_type;not null" json:"mime_type"`
	FileSizeBytes int64     `gorm:"column:file_size_bytes;not null" json:"file_size_bytes"`
	StoragePath   string    `gorm:"column:storage_path;not null" json:"-"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// TableName explicitly binds the struct to the Goose-managed database table
func (MediaFile) TableName() string {
	return "media_files"
}
