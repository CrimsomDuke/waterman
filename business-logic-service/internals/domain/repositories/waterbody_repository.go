package repositories

import (
	"context"

	"github.com/google/uuid"

	waterbodies "crimsomlabs.com/waterman/backend/internals/domain/models/waterbodies"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

type IWaterBodyRepository interface {
	Create(waterBody *waterbodies.WaterBody) error
	GetByID(id uuid.UUID) (*waterbodies.WaterBody, error)
	List(searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*waterbodies.WaterBody], error)
	Update(waterBody *waterbodies.WaterBody) error
	Delete(id uuid.UUID) error

	// Deletion restriction: a Water Body linked to any WaterBodyResearch
	// (a sampling trip visit) cannot be deleted.
	HasResearches(id uuid.UUID) (bool, error)

	// Media gallery junction handling (media IDs managed by the MGS).
	AddMediaJunctions(ctx context.Context, junctions []*waterbodies.WaterBodyMedia) ([]uuid.UUID, error)
	GetMediaIDs(ctx context.Context, id uuid.UUID) ([]uuid.UUID, error)
	RemoveMediaJunction(ctx context.Context, waterBodyID, mediaID uuid.UUID) (bool, error)
}
