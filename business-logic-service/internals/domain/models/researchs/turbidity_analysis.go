package models

import (
	"time"

	"github.com/google/uuid"
)

type TurbidityAnalysis struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WaterBodyResearchID uuid.UUID `gorm:"type:uuid;not null;index" json:"water_body_research_id"`
	Date                time.Time `gorm:"not null" json:"date"`
	NTU                 float64   `gorm:"type:numeric(8,2);not null" json:"ntu"`
}

// Evaluates water quality categorization according to NTU ranges specified in project guidelines
func (t *TurbidityAnalysis) GetQualityStatus() string {
	switch {
	case t.NTU < 1.0:
		return "Agua muy clara, casi cristalina"
	case t.NTU >= 1.0 && t.NTU <= 5.0:
		return "Agua clara (Ideal para consumo humano)"
	case t.NTU > 5.0 && t.NTU <= 10.0:
		return "Agua ligeramente turbia"
	case t.NTU > 10.0 && t.NTU <= 50.0:
		return "Agua turbia (No recomendable consumo directo)"
	default:
		return "Agua muy turbia (No apta para consumo)"
	}
}
