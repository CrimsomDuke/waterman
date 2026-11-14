package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
)

type waterBodyResearchRepository struct {
	db *gorm.DB
}

func NewWaterBodyResearchRepository(db *gorm.DB) domrepos.IWaterBodyResearchRepository {
	return &waterBodyResearchRepository{
		db: db,
	}
}

func (r *waterBodyResearchRepository) GetByID(id uuid.UUID) (*researchs.WaterBodyResearch, error) {
	var junction researchs.WaterBodyResearch
	err := r.db.Preload("FieldResearch").First(&junction, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &junction, nil
}

func (r *waterBodyResearchRepository) AddMediaJunctions(ctx context.Context, junctions []*researchs.ResearchMedia) ([]uuid.UUID, error) {
	if len(junctions) == 0 {
		return []uuid.UUID{}, nil
	}

	// DoNothing on conflict: already-linked media IDs are simply kept.
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&junctions).Error; err != nil {
		return nil, err
	}

	// Return the full gallery for the sampling site (pre-existing + newly linked).
	return r.GetMediaIDs(ctx, junctions[0].WaterBodyResearchID)
}

func (r *waterBodyResearchRepository) GetMediaIDs(ctx context.Context, id uuid.UUID) ([]uuid.UUID, error) {
	var mediaIDs []uuid.UUID
	if err := r.db.WithContext(ctx).
		Model(&researchs.ResearchMedia{}).
		Where("water_body_research_id = ?", id).
		Pluck("media_id", &mediaIDs).Error; err != nil {
		return nil, err
	}
	return mediaIDs, nil
}

func (r *waterBodyResearchRepository) RemoveMediaJunction(ctx context.Context, waterBodyResearchID, mediaID uuid.UUID) (bool, error) {
	result := r.db.WithContext(ctx).
		Delete(&researchs.ResearchMedia{}, "water_body_research_id = ? AND media_id = ?", waterBodyResearchID, mediaID)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

// HasAnalyses reports whether the junction has at least one Flow or Turbidity
// analysis attached (publishing precondition, BDD §7).
func (r *waterBodyResearchRepository) HasAnalyses(waterBodyResearchID uuid.UUID) (bool, error) {
	var turbidityCount, flowCount int64
	if err := r.db.Model(&researchs.TurbidityAnalysis{}).
		Where("water_body_research_id = ?", waterBodyResearchID).
		Count(&turbidityCount).Error; err != nil {
		return false, err
	}
	if err := r.db.Model(&researchs.FlowAnalysis{}).
		Where("water_body_research_id = ?", waterBodyResearchID).
		Count(&flowCount).Error; err != nil {
		return false, err
	}
	return turbidityCount > 0 || flowCount > 0, nil
}

func (r *waterBodyResearchRepository) SetInformationArticle(waterBodyResearchID uuid.UUID, article string) error {
	return r.db.Model(&researchs.WaterBodyResearch{}).
		Where("id = ?", waterBodyResearchID).
		Update("information_article", article).Error
}

func (r *waterBodyResearchRepository) SetPublished(waterBodyResearchID uuid.UUID, published bool) error {
	return r.db.Model(&researchs.WaterBodyResearch{}).
		Where("id = ?", waterBodyResearchID).
		Update("is_published", published).Error
}
