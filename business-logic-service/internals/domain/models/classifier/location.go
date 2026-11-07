package models

import (
	models "crimsomlabs.com/waterman/backend/internals/domain/models/waterbodies"
	"github.com/google/uuid"
)

type Departamento struct {
	ID         uuid.UUID   `gorm:"type:uuid;primaryKey" json:"id"`
	Name       string      `gorm:"size:150;not null" json:"name"`
	Municipios []Municipio `gorm:"foreignKey:DepartamentoID" json:"municipios,omitempty"`
}

type Municipio struct {
	ID             uuid.UUID   `gorm:"type:uuid;primaryKey" json:"id"`
	DepartamentoID uuid.UUID   `gorm:"type:uuid;not null;index" json:"departamento_id"`
	Name           string      `gorm:"size:150;not null" json:"name"`
	Communities    []Community `gorm:"foreignKey:MunicipioID" json:"communities,omitempty"`
}

type Community struct {
	ID          uuid.UUID          `gorm:"type:uuid;primaryKey" json:"id"`
	MunicipioID uuid.UUID          `gorm:"type:uuid;not null;index" json:"municipio_id"`
	Name        string             `gorm:"size:150;not null" json:"name"`
	WaterBodies []models.WaterBody `gorm:"foreignKey:CommunityID" json:"water_bodies,omitempty"`
}
