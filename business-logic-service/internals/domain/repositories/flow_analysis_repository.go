package repositories

import (
	"github.com/google/uuid"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
)

type IFlowAnalysisRepository interface {
	Create(analysis *researchs.FlowAnalysis) error
	GetByID(id uuid.UUID) (*researchs.FlowAnalysis, error)
	GetByWaterBodyResearch(waterBodyResearchID uuid.UUID) ([]*researchs.FlowAnalysis, error)
	Update(analysis *researchs.FlowAnalysis) error
	Delete(id uuid.UUID) (bool, error)
}
