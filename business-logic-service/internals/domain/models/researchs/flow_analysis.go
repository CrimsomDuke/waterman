package models

import (
	"math"
	"time"

	"github.com/google/uuid"
)

type FlowAnalysis struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WaterBodyResearchID uuid.UUID `gorm:"type:uuid;not null;index" json:"water_body_research_id"`
	Date                time.Time `gorm:"not null" json:"date"`
	RecordedWaterSpeed  float64   `gorm:"type:numeric(8,2);not null" json:"recorded_water_speed"` // V (m/s)
	WidthSampleSite     float64   `gorm:"type:numeric(8,2);not null" json:"width_sample_site"`    // m
	HeightSampleSite    float64   `gorm:"type:numeric(8,2);not null" json:"height_sample_site"`   // Average depth (m)
	SampleSiteSection   float64   `gorm:"type:numeric(8,2);not null" json:"sample_site_section"`  // Area A (m²)
	CalculatedFlowQ     float64   `gorm:"type:numeric(10,3);not null" json:"calculated_flow_q"`   // Q = A * V (m³/s)
}

// Calculates Area A = Width * Height and Flow Rate Q = A * V
func (f *FlowAnalysis) CalculateFlow() {
	f.SampleSiteSection = math.Round((f.WidthSampleSite*f.HeightSampleSite)*100) / 100
	f.CalculatedFlowQ = math.Round((f.SampleSiteSection*f.RecordedWaterSpeed)*1000) / 1000
}
