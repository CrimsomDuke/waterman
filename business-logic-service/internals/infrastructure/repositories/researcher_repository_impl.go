package repositories

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
)

type researcherRepository struct {
	db *gorm.DB
}

func NewResearcherRepository(db *gorm.DB) domrepos.IResearcherRepository {
	return &researcherRepository{
		db: db,
	}
}

func (r *researcherRepository) Create(researcher *researchs.Researcher) error {
	return r.db.Create(researcher).Error
}

func (r *researcherRepository) GetByID(id uuid.UUID) (*researchs.Researcher, error) {
	var researcher researchs.Researcher
	err := r.db.First(&researcher, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &researcher, nil
}

func (r *researcherRepository) GetByUserID(userID uuid.UUID) (*researchs.Researcher, error) {
	var researcher researchs.Researcher
	err := r.db.First(&researcher, "user_id = ?", userID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &researcher, nil
}

func (r *researcherRepository) GetByUserIDs(userIDs []uuid.UUID) ([]*researchs.Researcher, error) {
	if len(userIDs) == 0 {
		return []*researchs.Researcher{}, nil
	}
	var researchers []*researchs.Researcher
	if err := r.db.Where("user_id IN ?", userIDs).Find(&researchers).Error; err != nil {
		return nil, err
	}
	return researchers, nil
}

func (r *researcherRepository) Update(researcher *researchs.Researcher) error {
	return r.db.Model(researcher).Select("first_name", "last_name").Updates(researcher).Error
}

func (r *researcherRepository) HasFieldResearches(id uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.Model(&researchs.FieldResearch{}).Where("researcher_id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
