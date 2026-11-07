package models

import (
	"github.com/google/uuid"
)

type Researcher struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	UserID          uuid.UUID       `gorm:"type:uuid;not null;index" json:"user_id"`
	FirstName       string          `gorm:"size:100;not null" json:"first_name"`
	LastName        string          `gorm:"size:100;not null" json:"last_name"`
	FieldResearches []FieldResearch `gorm:"foreignKey:ResearcherID" json:"field_researches,omitempty"`
}
