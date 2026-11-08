package repositories

import (
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	authmodels "crimsomlabs.com/waterman/backend/internals/domain/models/auth"
)

type IRoleRepository interface {
	GetByID(id uuid.UUID) (*authmodels.Role, error)
	GetByName(roleName enums.RoleName) (*authmodels.Role, error)
	List() ([]*authmodels.Role, error)
}
