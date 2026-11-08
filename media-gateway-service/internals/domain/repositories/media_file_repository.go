package repositories

import (
	"crimsomlabs.com/waterman/internals/domain/models"
	"crimsomlabs.com/waterman/internals/domain/utils/wrappers"
)

type IMediaFileRepository interface {
	Create(mediaFile *models.MediaFile) error
	GetByID(id string) (*models.MediaFile, error)
	List(searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*models.MediaFile], error)
	GetByIDs(ids []string) (wrappers.PagedResult[*models.MediaFile], error)
	Update(id string, mediaFile *models.MediaFile) error
	Delete(id string) error
}
