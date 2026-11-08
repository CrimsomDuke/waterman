package models

import (
	"github.com/google/uuid"
)

// ResearchMedia is the junction model linking a WaterBodyResearch to MediaFile
// IDs managed externally by the Media Gateway Service (MGS).
type ResearchMedia struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WaterBodyResearchID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_research_media" json:"water_body_research_id"`
	MediaID             uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_research_media" json:"media_id"`
}
