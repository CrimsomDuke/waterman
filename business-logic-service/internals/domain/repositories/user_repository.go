package repositories

import (
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	authmodels "crimsomlabs.com/waterman/backend/internals/domain/models/auth"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

// UserFilters carries the supported filter query for listing users.
type UserFilters struct {
	RoleName *enums.RoleName
}

type IUserRepository interface {
	Create(user *authmodels.User) error
	GetByID(id uuid.UUID) (*authmodels.User, error)
	GetByUsername(username string) (*authmodels.User, error)
	List(filters *UserFilters, searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*authmodels.User], error)
	Update(user *authmodels.User) error
	Delete(id uuid.UUID) error
}
