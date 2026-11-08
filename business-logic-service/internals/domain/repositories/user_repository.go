package repositories

import (
	"github.com/google/uuid"

	authmodels "crimsomlabs.com/waterman/backend/internals/domain/models/auth"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

type IUserRepository interface {
	Create(user *authmodels.User) error
	GetByID(id uuid.UUID) (*authmodels.User, error)
	GetByUsername(username string) (*authmodels.User, error)
	List(searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*authmodels.User], error)
	Update(user *authmodels.User) error
	Delete(id uuid.UUID) error
}
