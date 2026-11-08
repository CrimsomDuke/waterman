package repositories

import (
	"github.com/google/uuid"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
)

type IResearcherRepository interface {
	Create(researcher *researchs.Researcher) error
	GetByID(id uuid.UUID) (*researchs.Researcher, error)
	GetByUserID(userID uuid.UUID) (*researchs.Researcher, error)
	Update(researcher *researchs.Researcher) error
	HasFieldResearches(id uuid.UUID) (bool, error)
}
