package models

import (
	"time"

	models "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	"github.com/google/uuid"
)

type User struct {
	ID            uuid.UUID           `gorm:"type:uuid;primaryKey" json:"id"`
	RoleID        uuid.UUID           `gorm:"type:uuid;not null;index" json:"role_id"`
	Username      string              `gorm:"size:100;not null;unique" json:"username"`
	FirstName     string              `gorm:"size:100;not null" json:"first_name"`
	LastName      string              `gorm:"size:100;not null" json:"last_name"`
	PasswordHash  string              `gorm:"size:255;not null" json:"-"`
	CreationDate  time.Time           `gorm:"autoCreateTime" json:"creation_date"`
	LastLoginDate *time.Time          `json:"last_login_date"`
	Role          Role                `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Researchers   []models.Researcher `gorm:"foreignKey:UserID" json:"researchers,omitempty"`
}
