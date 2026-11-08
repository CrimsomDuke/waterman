package models

import (
	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	models "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	"github.com/google/uuid"
)

type WaterBody struct {
	ID          uuid.UUID                  `gorm:"type:uuid;primaryKey" json:"id"`
	CommunityID uuid.UUID                  `gorm:"type:uuid;not null;index" json:"community_id"`
	Name        string                     `gorm:"size:150;not null" json:"name"`
	Type        enums.WaterBodyType        `gorm:"size:50;not null" json:"type"`
	Long        float64                    `gorm:"type:numeric(10,7);not null" json:"long"`
	Lat         float64                    `gorm:"type:numeric(10,7);not null" json:"lat"`
	Width       float64                    `gorm:"type:numeric(10,2)" json:"width"`
	Height      float64                    `gorm:"type:numeric(10,2)" json:"height"`
	Researches  []models.WaterBodyResearch `gorm:"foreignKey:WaterBodyID" json:"researches,omitempty"`
	Media       []WaterBodyMedia           `gorm:"foreignKey:WaterBodyID" json:"media,omitempty"`
}
