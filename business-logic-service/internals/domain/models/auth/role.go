package models

import (
	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	"github.com/google/uuid"
)

type Role struct {
	ID       uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	RoleName enums.RoleName `gorm:"size:50;not null;unique" json:"role_name"`
	Users    []User         `gorm:"foreignKey:RoleID" json:"users,omitempty"`
}
