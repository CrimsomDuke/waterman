package dtos

import (
	"time"

	"github.com/google/uuid"
)

// CreateFlowAnalysisRequest is the payload a Technician submits to register a
// Flow Analysis on one of their sampling sites. All measurements are raw
// values; Area (SampleSiteSection) and Flow (CalculatedFlowQ) are calculated
// by the Application layer before persisting.
type CreateFlowAnalysisRequest struct {
	Date               *time.Time `json:"date"`                 // Optional; defaults to now
	RecordedWaterSpeed float64    `json:"recorded_water_speed"` // V (m/s)
	WidthSampleSite    float64    `json:"width_sample_site"`    // Width (m)
	HeightSampleSite   float64    `json:"height_sample_site"`   // Average depth (m)
}

// UpdateFlowAnalysisRequest supports partial updates: only provided fields
// change. Any measurement change triggers a recalculation of Area and Flow Q.
type UpdateFlowAnalysisRequest struct {
	Date               *time.Time `json:"date"`
	RecordedWaterSpeed *float64   `json:"recorded_water_speed"`
	WidthSampleSite    *float64   `json:"width_sample_site"`
	HeightSampleSite   *float64   `json:"height_sample_site"`
}

// CreateTurbidity Analysis payload
type CreateTurbidityAnalysisRequest struct {
	Date *time.Time `json:"date"` // Optional; defaults to now
	NTU  float64    `json:"ntu"`
}

// UpdateTurbidityAnalysisRequest supports partial updates.
type UpdateTurbidityAnalysisRequest struct {
	Date *time.Time `json:"date"`
	NTU  *float64   `json:"ntu"`
}

// FlowAnalysisResponse exposes a persisted Flow Analysis with its calculated
// fields (Area = Width * Depth, Flow Q = Area * Speed).
type FlowAnalysisResponse struct {
	ID                  uuid.UUID `json:"id"`
	WaterBodyResearchID uuid.UUID `json:"water_body_research_id"`
	Date                time.Time `json:"date"`
	RecordedWaterSpeed  float64   `json:"recorded_water_speed"`
	WidthSampleSite     float64   `json:"width_sample_site"`
	HeightSampleSite    float64   `json:"height_sample_site"`
	SampleSiteSection   float64   `json:"sample_site_section"`
	CalculatedFlowQ     float64   `json:"calculated_flow_q"`
}

// TurbidityAnalysisResponse exposes a persisted Turbidity Analysis; the
// textual quality status derives from the NTU bracket rules.
type TurbidityAnalysisResponse struct {
	ID                  uuid.UUID `json:"id"`
	WaterBodyResearchID uuid.UUID `json:"water_body_research_id"`
	Date                time.Time `json:"date"`
	NTU                 float64   `json:"ntu"`
	QualityStatus       string    `json:"quality_status"`
}

// ResearchMediaItemResponse exposes a single sampling-site gallery entry: the
// external MediaFile ID (opaque UUID managed by the MGS) plus an access URL.
type ResearchMediaItemResponse struct {
	ID  uuid.UUID `json:"id"`
	URL string    `json:"url"`
}

// ResearchMediaListResponse exposes the media attached to a WaterBodyResearch
// gallery. MediaIDs preserves the raw opaque IDs; Media adds the MGS access
// URL for each entry as a convenience for clients.
type ResearchMediaListResponse struct {
	WaterBodyResearchID uuid.UUID                   `json:"water_body_research_id"`
	MediaIDs            []uuid.UUID                 `json:"media_ids"`
	Media               []ResearchMediaItemResponse `json:"media"`
}

// WaterBodyResearchSummary exposes a sampling-site/junction record inside the
// FieldResearchResponse: the ID is the one Technicians use to register
// analyses and media against.
type WaterBodyResearchSummary struct {
	ID          uuid.UUID `json:"id"`
	WaterBodyID uuid.UUID `json:"water_body_id"`
	IsPublished bool      `json:"is_published"`
}
