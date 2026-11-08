package repositories

import (
	"errors"

	"crimsomlabs.com/waterman/internals/domain/models"
	"crimsomlabs.com/waterman/internals/domain/repositories"
	"crimsomlabs.com/waterman/internals/domain/utils/wrappers"
	"gorm.io/gorm"
)

type mediaFileRepository struct {
	db *gorm.DB
}

func NewMediaFileRepository(db *gorm.DB) repositories.IMediaFileRepository {
	return &mediaFileRepository{
		db: db,
	}
}

func (r *mediaFileRepository) Create(mediaFile *models.MediaFile) error {
	return r.db.Create(mediaFile).Error
}

func (r *mediaFileRepository) GetByID(id string) (*models.MediaFile, error) {
	var media models.MediaFile
	err := r.db.First(&media, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &media, nil
}

func (r *mediaFileRepository) List(searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*models.MediaFile], error) {
	var mediaFiles []*models.MediaFile
	var totalCount int64

	searchQuery.Normalize()

	pageNumber := searchQuery.PageNumber
	pageSize := searchQuery.PageSize

	query := r.db.Model(&models.MediaFile{})

	if searchQuery.SearchTerm != "" {
		searchTerm := "%" + searchQuery.SearchTerm + "%"
		query = query.Where("original_name ILIKE ? OR mime_type ILIKE ?", searchTerm, searchTerm)
	}

	// 1. Get total matching count for pagination metadata
	if err := query.Count(&totalCount).Error; err != nil {
		return wrappers.PagedResult[*models.MediaFile]{
			Data:       nil,
			TotalCount: 0,
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	offset := (pageNumber - 1) * pageSize
	err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&mediaFiles).Error

	if err != nil {
		return wrappers.PagedResult[*models.MediaFile]{
			Data:       nil,
			TotalCount: totalCount,
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	return wrappers.PagedResult[*models.MediaFile]{
		Data:         mediaFiles,
		TotalCount:   totalCount,
		PageNumber:   pageNumber,
		PageSize:     pageSize,
		Success:      true,
		ErrorMessage: nil,
	}, nil
}

func (r *mediaFileRepository) Update(id string, mediaFile *models.MediaFile) error {
	return r.db.Model(&models.MediaFile{}).Where("id = ?", id).Updates(mediaFile).Error
}

func (r *mediaFileRepository) Delete(id string) error {
	return r.db.Delete(&models.MediaFile{}, "id = ?", id).Error
}
func (r *mediaFileRepository) GetByIDs(ids []string) (wrappers.PagedResult[*models.MediaFile], error) {
	var mediaFiles []*models.MediaFile
	err := r.db.Where("id IN ?", ids).Find(&mediaFiles).Error
	if err != nil {
		return wrappers.PagedResult[*models.MediaFile]{
			Data:       nil,
			TotalCount: 0,
			PageNumber: 1,
			PageSize:   len(ids),
			Success:    false,
		}, err
	}
	return wrappers.PagedResult[*models.MediaFile]{
		Data:         mediaFiles,
		TotalCount:   int64(len(ids)),
		PageNumber:   1,
		PageSize:     len(ids),
		Success:      true,
		ErrorMessage: nil,
	}, nil
}
