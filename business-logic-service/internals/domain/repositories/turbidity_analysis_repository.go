package repositories

import (
	"github.com/google/uuid"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
)

type ITurbidityAnalysisRepository interface {
	Create(analysis *researchs.TurbidityAnalysis) error
	GetByID(id uuid.UUID) (*researchs.TurbidityAnalysis, error)
	GetByWaterBodyResearch(waterBodyResearchID uuid.UUID) ([]*researchs.TurbidityAnalysis, error)
	Update(analysis *researchs.TurbidityAnalysis) error
	Delete(id uuid.UUID) (bool, error)
}
