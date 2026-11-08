package repositories

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	authmodels "crimsomlabs.com/waterman/backend/internals/domain/models/auth"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
)

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) domrepos.IRoleRepository {
	return &roleRepository{
		db: db,
	}
}

func (r *roleRepository) GetByID(id uuid.UUID) (*authmodels.Role, error) {
	var role authmodels.Role
	err := r.db.First(&role, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetByName(roleName enums.RoleName) (*authmodels.Role, error) {
	var role authmodels.Role
	err := r.db.First(&role, "role_name = ?", roleName).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) List() ([]*authmodels.Role, error) {
	var roles []*authmodels.Role
	if err := r.db.Order("role_name ASC").Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}
