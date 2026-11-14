package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	waterbodies "crimsomlabs.com/waterman/backend/internals/domain/models/waterbodies"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
)

type publicPortalRepository struct {
	db *gorm.DB
}

func NewPublicPortalRepository(db *gorm.DB) domrepos.IPublicPortalRepository {
	return &publicPortalRepository{
		db: db,
	}
}

func (r *publicPortalRepository) ListPublishedWaterBodies() ([]waterbodies.WaterBody, error) {
	var waterBodies []waterbodies.WaterBody
	publishedSubQuery := r.db.Model(&researchs.WaterBodyResearch{}).
		Select("water_body_id").
		Where("is_published = ?", true)

	if err := r.db.Where("id IN (?)", publishedSubQuery).
		Order("name ASC").
		Find(&waterBodies).Error; err != nil {
		return nil, err
	}
	return waterBodies, nil
}

// latestTurbidityRow is the flat projection of the most recent published
// turbidity analysis per water body.
type latestTurbidityRow struct {
	ID                  uuid.UUID `gorm:"column:id"`
	WaterBodyID         uuid.UUID `gorm:"column:water_body_id"`
	WaterBodyResearchID uuid.UUID `gorm:"column:water_body_research_id"`
	Date                time.Time `gorm:"column:date"`
	NTU                 float64   `gorm:"column:ntu"`
}

func (r *publicPortalRepository) GetLatestPublishedTurbidityByWaterBody() (map[uuid.UUID]*researchs.TurbidityAnalysis, error) {
	// DISTINCT ON picks, per water body, the most recent turbidity analysis
	// among published researches (the source of the public quality status).
	var rows []latestTurbidityRow
	if err := r.db.Raw(`
		SELECT DISTINCT ON (wbr.water_body_id)
			t.id,
			wbr.water_body_id,
			t.water_body_research_id,
			t.date,
			t.ntu
		FROM turbidity_analyses t
		JOIN water_body_researches wbr
			ON wbr.id = t.water_body_research_id
		WHERE wbr.is_published = TRUE
		ORDER BY wbr.water_body_id, t.date DESC`).
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID]*researchs.TurbidityAnalysis, len(rows))
	for _, row := range rows {
		result[row.WaterBodyID] = &researchs.TurbidityAnalysis{
			ID:                  row.ID,
			WaterBodyResearchID: row.WaterBodyResearchID,
			Date:                row.Date,
			NTU:                 row.NTU,
		}
	}
	return result, nil
}

func (r *publicPortalRepository) GetPublishedCountsByWaterBody() (map[uuid.UUID]int64, error) {
	type countRow struct {
		WaterBodyID uuid.UUID `gorm:"column:water_body_id"`
		Total       int64     `gorm:"column:total"`
	}
	var rows []countRow
	if err := r.db.Model(&researchs.WaterBodyResearch{}).
		Select("water_body_id, COUNT(*) AS total").
		Where("is_published = ?", true).
		Group("water_body_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID]int64, len(rows))
	for _, row := range rows {
		result[row.WaterBodyID] = row.Total
	}
	return result, nil
}

func (r *publicPortalRepository) GetPublishedResearches(waterBodyID uuid.UUID) ([]researchs.WaterBodyResearch, error) {
	var junctions []researchs.WaterBodyResearch
	if err := r.db.Preload("TurbidityAnalyses").
		Preload("FlowAnalyses").
		Where("water_body_id = ? AND is_published = ?", waterBodyID, true).
		Order("id ASC").
		Find(&junctions).Error; err != nil {
		return nil, err
	}
	return junctions, nil
}

func (r *publicPortalRepository) GetSamplingMediaIDs(ctx context.Context, junctionIDs []uuid.UUID) ([]uuid.UUID, error) {
	if len(junctionIDs) == 0 {
		return []uuid.UUID{}, nil
	}
	var mediaIDs []uuid.UUID
	if err := r.db.WithContext(ctx).
		Model(&researchs.ResearchMedia{}).
		Where("water_body_research_id IN ?", junctionIDs).
		Distinct().
		Pluck("media_id", &mediaIDs).Error; err != nil {
		return nil, err
	}
	return mediaIDs, nil
}
