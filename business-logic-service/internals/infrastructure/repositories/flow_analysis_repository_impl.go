package repositories

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
)

type flowAnalysisRepository struct {
	db *gorm.DB
}

func NewFlowAnalysisRepository(db *gorm.DB) domrepos.IFlowAnalysisRepository {
	return &flowAnalysisRepository{
		db: db,
	}
}

func (r *flowAnalysisRepository) Create(analysis *researchs.FlowAnalysis) error {
	return r.db.Create(analysis).Error
}

func (r *flowAnalysisRepository) GetByID(id uuid.UUID) (*researchs.FlowAnalysis, error) {
	var analysis researchs.FlowAnalysis
	err := r.db.First(&analysis, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &analysis, nil
}

func (r *flowAnalysisRepository) GetByWaterBodyResearch(waterBodyResearchID uuid.UUID) ([]*researchs.FlowAnalysis, error) {
	var analyses []*researchs.FlowAnalysis
	err := r.db.
		Where("water_body_research_id = ?", waterBodyResearchID).
		Order("date").
		Find(&analyses).Error
	return analyses, err
}

func (r *flowAnalysisRepository) Update(analysis *researchs.FlowAnalysis) error {
	// Explicit columns: the calculated fields are recomputed by the
	// Application layer before persisting.
	return r.db.Model(analysis).
		Select("date", "recorded_water_speed", "width_sample_site", "height_sample_site", "sample_site_section", "calculated_flow_q").
		Updates(analysis).Error
}

func (r *flowAnalysisRepository) Delete(id uuid.UUID) (bool, error) {
	result := r.db.Delete(&researchs.FlowAnalysis{}, "id = ?", id)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}
