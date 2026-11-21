package repositories

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
)

type turbidityAnalysisRepository struct {
	db *gorm.DB
}

func NewTurbidityAnalysisRepository(db *gorm.DB) domrepos.ITurbidityAnalysisRepository {
	return &turbidityAnalysisRepository{
		db: db,
	}
}

func (r *turbidityAnalysisRepository) Create(analysis *researchs.TurbidityAnalysis) error {
	return r.db.Create(analysis).Error
}

func (r *turbidityAnalysisRepository) GetByID(id uuid.UUID) (*researchs.TurbidityAnalysis, error) {
	var analysis researchs.TurbidityAnalysis
	err := r.db.First(&analysis, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &analysis, nil
}

func (r *turbidityAnalysisRepository) GetByWaterBodyResearch(waterBodyResearchID uuid.UUID) ([]*researchs.TurbidityAnalysis, error) {
	var analyses []*researchs.TurbidityAnalysis
	err := r.db.
		Where("water_body_research_id = ?", waterBodyResearchID).
		Order("date").
		Find(&analyses).Error
	return analyses, err
}

func (r *turbidityAnalysisRepository) Update(analysis *researchs.TurbidityAnalysis) error {
	// Explicit columns to prevent overwriting computed/identity fields.
	return r.db.Model(analysis).
		Select("date", "ntu").
		Updates(analysis).Error
}

func (r *turbidityAnalysisRepository) Delete(id uuid.UUID) (bool, error) {
	result := r.db.Delete(&researchs.TurbidityAnalysis{}, "id = ?", id)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}
