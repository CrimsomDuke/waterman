package models

import (
	"github.com/google/uuid"
)

type WaterBodyResearch struct {
	ID                 uuid.UUID           `gorm:"type:uuid;primaryKey" json:"id"`
	WaterBodyID        uuid.UUID           `gorm:"type:uuid;not null;index" json:"water_body_id"`
	FieldResearchID    uuid.UUID           `gorm:"type:uuid;not null;index" json:"field_research_id"`
	FieldResearch      FieldResearch       `gorm:"foreignKey:FieldResearchID" json:"field_research,omitempty"`
	InformationArticle string              `gorm:"type:text" json:"information_article"`
	IsPublished        bool                `gorm:"not null;default:false" json:"is_published"`
	TurbidityAnalyses  []TurbidityAnalysis `gorm:"foreignKey:WaterBodyResearchID" json:"turbidity_analyses,omitempty"`
	FlowAnalyses       []FlowAnalysis      `gorm:"foreignKey:WaterBodyResearchID" json:"flow_analyses,omitempty"`
	Media              []ResearchMedia     `gorm:"foreignKey:WaterBodyResearchID" json:"media,omitempty"`
}
