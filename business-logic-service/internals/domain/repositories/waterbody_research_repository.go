package repositories

import (
	"context"

	"github.com/google/uuid"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
)

// IWaterBodyResearchRepository exposes the WaterBodyResearch junction records
// (sampling-site visits) and their media gallery junction handling. Media IDs
// remain opaque UUIDs managed externally by the MGS.
type IWaterBodyResearchRepository interface {
	// GetByID returns the junction record with its parent FieldResearch
	// (used to enforce trip ownership rules from the JWT claims).
	GetByID(id uuid.UUID) (*researchs.WaterBodyResearch, error)

	// Media gallery handling (coordinates with the MGS).
	AddMediaJunctions(ctx context.Context, junctions []*researchs.ResearchMedia) ([]uuid.UUID, error)
	GetMediaIDs(ctx context.Context, id uuid.UUID) ([]uuid.UUID, error)
	RemoveMediaJunction(ctx context.Context, waterBodyResearchID, mediaID uuid.UUID) (bool, error)

	// Review & Publishing workflow (BDD §7).
	HasAnalyses(waterBodyResearchID uuid.UUID) (bool, error)
	SetInformationArticle(waterBodyResearchID uuid.UUID, article string) error
	SetPublished(waterBodyResearchID uuid.UUID, published bool) error
}
