package models

import (
	"github.com/google/uuid"
)

type Role struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	RoleName RoleName  `gorm:"size:50;not null;unique" json:"role_name"`
	Users    []User    `gorm:"foreignKey:RoleID" json:"users,omitempty"`
}
