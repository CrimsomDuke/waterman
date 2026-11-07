package models

import (
	"github.com/google/uuid"
)

type WaterBodyResearch struct {
	ID                 uuid.UUID           `gorm:"type:uuid;primaryKey" json:"id"`
	WaterBodyID        uuid.UUID           `gorm:"type:uuid;not null;index" json:"water_body_id"`
	FieldResearchID    uuid.UUID           `gorm:"type:uuid;not null;index" json:"field_research_id"`
	InformationArticle string              `gorm:"type:text" json:"information_article"`
	TurbidityAnalyses  []TurbidityAnalysis `gorm:"foreignKey:WaterBodyResearchID" json:"turbidity_analyses,omitempty"`
	FlowAnalyses       []FlowAnalysis      `gorm:"foreignKey:WaterBodyResearchID" json:"flow_analyses,omitempty"`
}
