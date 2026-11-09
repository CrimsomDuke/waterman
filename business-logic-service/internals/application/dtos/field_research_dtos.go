package dtos

import (
	"time"

	"github.com/google/uuid"
)

// CreateFieldResearchRequest is the payload used by admins to schedule a trip.
// TechnicianID references the technician's User ID; the service resolves it to
// the associated Researcher record.
type CreateFieldResearchRequest struct {
	Name         string    `json:"name"`
	StartDate    time.Time `json:"start_date"`
	TechnicianID uuid.UUID `json:"technician_id"`
	Description  string    `json:"description"`
}

// UpdateFieldResearchRequest supports partial updates: only provided fields change.
type UpdateFieldResearchRequest struct {
	Name        *string    `json:"name"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Description *string    `json:"description"`
}

// FieldResearchResponse exposes a Field Research record and its water bodies.
// WaterBodyResearches carries the junction (sampling-site) IDs Technicians
// target when registering analyses and sampling media.
type FieldResearchResponse struct {
	ID                  uuid.UUID                  `json:"id"`
	ResearcherID        uuid.UUID                  `json:"researcher_id"`
	Name                string                     `json:"name"`
	StartDate           time.Time                  `json:"start_date"`
	EndDate             *time.Time                 `json:"end_date"`
	Description         string                     `json:"description"`
	WaterBodyIDs        []uuid.UUID                `json:"water_body_ids"`
	WaterBodyResearches []WaterBodyResearchSummary `json:"water_body_researches"`
}

// AssignWaterBodyRequest links a Water Body to a Field Research trip.
type AssignWaterBodyRequest struct {
	WaterBodyID uuid.UUID `json:"water_body_id"`
}
