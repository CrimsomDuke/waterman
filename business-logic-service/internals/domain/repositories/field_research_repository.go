package repositories

import (
	"github.com/google/uuid"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

// FieldResearchFilters carries the supported filter query for listing trips.
type FieldResearchFilters struct {
	DepartamentoID *uuid.UUID
	WaterBodyID    *uuid.UUID
	TechnicianID   *uuid.UUID // The technician's User ID; resolved to the researchers table in SQL
	ResearcherID   *uuid.UUID // Direct researcher filter; used to scope technicians to THEIR OWN trips (JWT context)
}

type IFieldResearchRepository interface {
	Create(fieldResearch *researchs.FieldResearch) error
	GetByID(id uuid.UUID) (*researchs.FieldResearch, error)
	List(filters *FieldResearchFilters, searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*researchs.FieldResearch], error)
	Update(fieldResearch *researchs.FieldResearch) error
	Delete(id uuid.UUID) error

	// Data integrity rule: a Field Research with any Turbidity or Flow
	// analysis cannot be edited or deleted.
	HasAnalyses(id uuid.UUID) (bool, error)

	// Water Body assignment (WaterBodyResearch junction records).
	HasWaterBody(fieldResearchID, waterBodyID uuid.UUID) (bool, error)
	AssignWaterBody(junction *researchs.WaterBodyResearch) error
	GetWaterBodyResearches(fieldResearchID uuid.UUID) ([]researchs.WaterBodyResearch, error)
}
