package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	waterbodies "crimsomlabs.com/waterman/backend/internals/domain/models/waterbodies"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

type waterBodyRepository struct {
	db *gorm.DB
}

func NewWaterBodyRepository(db *gorm.DB) domrepos.IWaterBodyRepository {
	return &waterBodyRepository{
		db: db,
	}
}

func (r *waterBodyRepository) Create(waterBody *waterbodies.WaterBody) error {
	return r.db.Create(waterBody).Error
}

func (r *waterBodyRepository) GetByID(id uuid.UUID) (*waterbodies.WaterBody, error) {
	var waterBody waterbodies.WaterBody
	err := r.db.First(&waterBody, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &waterBody, nil
}

func (r *waterBodyRepository) List(searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*waterbodies.WaterBody], error) {
	var waterBodies []*waterbodies.WaterBody
	var totalCount int64

	searchQuery.Normalize()

	pageNumber := searchQuery.PageNumber
	pageSize := searchQuery.PageSize
	query := r.db.Model(&waterbodies.WaterBody{})

	if searchQuery.SearchTerm != "" {
		searchTerm := "%" + searchQuery.SearchTerm + "%"
		query = query.Where("name ILIKE ?", searchTerm)
	}

	if err := query.Count(&totalCount).Error; err != nil {
		return wrappers.PagedResult[*waterbodies.WaterBody]{
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	offset := (pageNumber - 1) * pageSize
	err := query.Order("name ASC").
		Limit(pageSize).
		Offset(offset).
		Find(&waterBodies).Error
	if err != nil {
		return wrappers.PagedResult[*waterbodies.WaterBody]{
			TotalCount: totalCount,
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	return wrappers.PagedResult[*waterbodies.WaterBody]{
		Data:       waterBodies,
		TotalCount: totalCount,
		PageNumber: pageNumber,
		PageSize:   pageSize,
		Success:    true,
	}, nil
}

func (r *waterBodyRepository) Update(waterBody *waterbodies.WaterBody) error {
	return r.db.Model(waterBody).
		Select("community_id", "name", "type", "long", "lat", "width", "height").
		Updates(waterBody).Error
}

func (r *waterBodyRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&waterbodies.WaterBody{}, "id = ?", id).Error
}

func (r *waterBodyRepository) HasResearches(id uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.Model(&researchs.WaterBodyResearch{}).Where("water_body_id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *waterBodyRepository) AddMediaJunctions(ctx context.Context, junctions []*waterbodies.WaterBodyMedia) ([]uuid.UUID, error) {
	if len(junctions) == 0 {
		return []uuid.UUID{}, nil
	}

	// upsert duplicates; already-linked media IDs are simply kept.
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&junctions).Error; err != nil {
		return nil, err
	}

	// Return the full gallery for the water body (pre-existing + newly linked).
	return r.GetMediaIDs(ctx, junctions[0].WaterBodyID)
}

func (r *waterBodyRepository) GetMediaIDs(ctx context.Context, id uuid.UUID) ([]uuid.UUID, error) {
	var mediaIDs []uuid.UUID
	if err := r.db.WithContext(ctx).
		Model(&waterbodies.WaterBodyMedia{}).
		Where("water_body_id = ?", id).
		Pluck("media_id", &mediaIDs).Error; err != nil {
		return nil, err
	}
	return mediaIDs, nil
}

func (r *waterBodyRepository) RemoveMediaJunction(ctx context.Context, waterBodyID, mediaID uuid.UUID) (bool, error) {
	result := r.db.WithContext(ctx).
		Delete(&waterbodies.WaterBodyMedia{}, "water_body_id = ? AND media_id = ?", waterBodyID, mediaID)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}
