package models

import (
	"github.com/google/uuid"
)

// WaterBodyMedia is the junction model linking a Water Body to MediaFile IDs
// managed externally by the Media Gateway Service (MGS).
type WaterBodyMedia struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WaterBodyID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_water_body_media" json:"water_body_id"`
	MediaID     uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_water_body_media" json:"media_id"`
}
