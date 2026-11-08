package repositories

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	authmodels "crimsomlabs.com/waterman/backend/internals/domain/models/auth"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) domrepos.IUserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) Create(user *authmodels.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) GetByID(id uuid.UUID) (*authmodels.User, error) {
	var user authmodels.User
	err := r.db.Preload("Role").First(&user, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByUsername(username string) (*authmodels.User, error) {
	var user authmodels.User
	err := r.db.Preload("Role").First(&user, "username = ?", username).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) List(filters *domrepos.UserFilters, searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*authmodels.User], error) {
	var users []*authmodels.User
	var totalCount int64

	searchQuery.Normalize()

	pageNumber := searchQuery.PageNumber
	pageSize := searchQuery.PageSize

	// Base join: preloading roles is replaced by an inner join only when a
	// role filter is applied.
	query := r.db.Model(&authmodels.User{})

	if filters != nil && filters.RoleName != nil {
		query = query.Joins("JOIN roles ON roles.id = users.role_id").
			Where("roles.role_name = ?", *filters.RoleName)
	}

	if searchQuery.SearchTerm != "" {
		searchTerm := "%" + searchQuery.SearchTerm + "%"
		query = query.Where("username ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?", searchTerm, searchTerm, searchTerm)
	}

	// 1. Get total matching count for pagination metadata
	if err := query.Count(&totalCount).Error; err != nil {
		return wrappers.PagedResult[*authmodels.User]{
			Data:       nil,
			TotalCount: 0,
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	offset := (pageNumber - 1) * pageSize
	err := query.Preload("Role").
		Order("creation_date DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&users).Error

	if err != nil {
		return wrappers.PagedResult[*authmodels.User]{
			Data:       nil,
			TotalCount: totalCount,
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	return wrappers.PagedResult[*authmodels.User]{
		Data:         users,
		TotalCount:   totalCount,
		PageNumber:   pageNumber,
		PageSize:     pageSize,
		Success:      true,
		ErrorMessage: nil,
	}, nil
}

func (r *userRepository) Update(user *authmodels.User) error {
	// Explicit column selection to prevent overwriting protected fields
	// (role, credentials).
	return r.db.Model(user).Select("username", "first_name", "last_name", "last_login_date").Updates(user).Error
}

func (r *userRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&authmodels.User{}, "id = ?", id).Error
}
