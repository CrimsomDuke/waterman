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
	ID                 uuid.UUID `json:"id"`
	WaterBodyID        uuid.UUID `json:"water_body_id"`
	InformationArticle string    `json:"information_article"`
	IsPublished        bool      `json:"is_published"`
}

// ---------- Review & Publishing (BDD §7) ----------

// SetInformationArticleRequest updates the informative text attached to a
// WaterBodyResearch junction (Admin).
type SetInformationArticleRequest struct {
	InformationArticle string `json:"information_article"`
}

// WaterBodyResearchResponse exposes a junction record after a review/publish
// operation (Admin).
type WaterBodyResearchResponse struct {
	ID                 uuid.UUID `json:"id"`
	WaterBodyID        uuid.UUID `json:"water_body_id"`
	FieldResearchID    uuid.UUID `json:"field_research_id"`
	InformationArticle string    `json:"information_article"`
	IsPublished        bool      `json:"is_published"`
}

// ---------- Public Portal (BDD §8) ----------

// PublicWaterBodySummary is the landing list item: a water body with at least
// one published WaterBodyResearch, its textual quality status (derived from
// the most recent published NTU value) and its main gallery media.
type PublicWaterBodySummary struct {
	ID                     uuid.UUID                    `json:"id"`
	CommunityID            uuid.UUID                    `json:"community_id"`
	Name                   string                       `json:"name"`
	Type                   string                       `json:"type"`
	LocationName           string                       `json:"location_name"`
	Long                   float64                      `json:"long"`
	Lat                    float64                      `json:"lat"`
	Width                  *float64                     `json:"width"`
	Height                 *float64                     `json:"height"`
	QualityStatus          string                       `json:"quality_status"`
	LatestNTU              *float64                     `json:"latest_ntu"`
	LatestSampleDate       *time.Time                   `json:"latest_sample_date"`
	PublishedResearchCount int                          `json:"published_research_count"`
	Media                  []WaterBodyMediaItemResponse `json:"media"`
}

// PublicPublishedResearch is one published sampling trip's contribution to
// the public view: its informative article and its full analysis history.
type PublicPublishedResearch struct {
	ID                 uuid.UUID                   `json:"id"`
	InformationArticle string                      `json:"information_article"`
	FlowAnalyses       []FlowAnalysisResponse      `json:"flow_analyses"`
	TurbidityAnalyses  []TurbidityAnalysisResponse `json:"turbidity_analyses"`
}

// PublicWaterBodyDetails is the read-only public view of a water body.
type PublicWaterBodyDetails struct {
	ID                  uuid.UUID                    `json:"id"`
	CommunityID         uuid.UUID                    `json:"community_id"`
	Name                string                       `json:"name"`
	Type                string                       `json:"type"`
	LocationName        string                       `json:"location_name"`
	Long                float64                      `json:"long"`
	Lat                 float64                      `json:"lat"`
	Width               *float64                     `json:"width"`
	Height              *float64                     `json:"height"`
	PublishedResearches []PublicPublishedResearch    `json:"published_researches"`
	Media               []WaterBodyMediaItemResponse `json:"media"`
	SamplingMedia       []WaterBodyMediaItemResponse `json:"sampling_media"`
}
