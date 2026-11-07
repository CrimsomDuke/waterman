package models

import (
	"time"

	"github.com/google/uuid"
)

type FieldResearch struct {
	ID           uuid.UUID           `gorm:"type:uuid;primaryKey" json:"id"`
	ResearcherID uuid.UUID           `gorm:"type:uuid;not null;index" json:"researcher_id"`
	Researcher   Researcher          `gorm:"foreignKey:ResearcherID" json:"researcher,omitempty"`
	Name         string              `gorm:"size:200;not null" json:"name"`
	StartDate    time.Time           `gorm:"not null" json:"start_date"`
	EndDate      *time.Time          `json:"end_date"`
	Description  string              `gorm:"type:text" json:"description"`
	Researches   []WaterBodyResearch `gorm:"foreignKey:FieldResearchID" json:"researches,omitempty"`
}
