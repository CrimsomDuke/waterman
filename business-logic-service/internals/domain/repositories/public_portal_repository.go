package repositories

import (
	"context"

	"github.com/google/uuid"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	waterbodies "crimsomlabs.com/waterman/backend/internals/domain/models/waterbodies"
)

// IPublicPortalRepository holds the read-only queries backing the public
// (unauthenticated) portal. Only published WaterBodyResearch records and
// their attached analyses are ever exposed.
type IPublicPortalRepository interface {
	// ListPublishedWaterBodies returns water bodies having at least one
	// published WaterBodyResearch, ordered by name.
	ListPublishedWaterBodies() ([]waterbodies.WaterBody, error)

	// GetLatestPublishedTurbidityByWaterBody maps each water body ID to its
	// most recent turbidity analysis among PUBLISHED researches (used to
	// compute the textual quality status for the landing list).
	GetLatestPublishedTurbidityByWaterBody() (map[uuid.UUID]*researchs.TurbidityAnalysis, error)

	// GetPublishedCountsByWaterBody maps each water body ID to the number of
	// published WaterBodyResearch records (landing list metadata).
	GetPublishedCountsByWaterBody() (map[uuid.UUID]int64, error)

	// GetPublishedResearches returns the published junction records of a
	// water body with their attached analyses.
	GetPublishedResearches(waterBodyID uuid.UUID) ([]researchs.WaterBodyResearch, error)

	// GetSamplingMediaIDs returns the (distinct) media IDs linked to the
	// given junction records (images/videos taken during the trips).
	GetSamplingMediaIDs(ctx context.Context, junctionIDs []uuid.UUID) ([]uuid.UUID, error)

	// GetLocationNamesByWaterBody maps each water body ID to a human-readable
	// location hint (Community, Municipio) for the public gallery.
	GetLocationNamesByWaterBody(waterBodyIDs []uuid.UUID) (map[uuid.UUID]string, error)
}
