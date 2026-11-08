package repositories

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	locationmodels "crimsomlabs.com/waterman/backend/internals/domain/models/classifier"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

type locationRepository struct {
	db *gorm.DB
}

func NewLocationRepository(db *gorm.DB) domrepos.ILocationRepository {
	return &locationRepository{
		db: db,
	}
}

// Departamentos

func (r *locationRepository) CreateDepartamento(dep *locationmodels.Departamento) error {
	return r.db.Create(dep).Error
}

func (r *locationRepository) GetDepartamentoByID(id uuid.UUID) (*locationmodels.Departamento, error) {
	var dep locationmodels.Departamento
	err := r.db.First(&dep, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &dep, nil
}

func (r *locationRepository) ListDepartamentos(searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*locationmodels.Departamento], error) {
	var departamentos []*locationmodels.Departamento
	var totalCount int64

	searchQuery.Normalize()

	pageNumber := searchQuery.PageNumber
	pageSize := searchQuery.PageSize
	query := r.db.Model(&locationmodels.Departamento{})

	if searchQuery.SearchTerm != "" {
		searchTerm := "%" + searchQuery.SearchTerm + "%"
		query = query.Where("name ILIKE ?", searchTerm)
	}

	if err := query.Count(&totalCount).Error; err != nil {
		return wrappers.PagedResult[*locationmodels.Departamento]{
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	offset := (pageNumber - 1) * pageSize
	err := query.Order("name ASC").
		Limit(pageSize).
		Offset(offset).
		Find(&departamentos).Error
	if err != nil {
		return wrappers.PagedResult[*locationmodels.Departamento]{
			TotalCount: totalCount,
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	return wrappers.PagedResult[*locationmodels.Departamento]{
		Data:       departamentos,
		TotalCount: totalCount,
		PageNumber: pageNumber,
		PageSize:   pageSize,
		Success:    true,
	}, nil
}

// Municipios

func (r *locationRepository) CreateMunicipio(municipio *locationmodels.Municipio) error {
	return r.db.Create(municipio).Error
}

func (r *locationRepository) GetMunicipioByID(id uuid.UUID) (*locationmodels.Municipio, error) {
	var municipio locationmodels.Municipio
	err := r.db.First(&municipio, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &municipio, nil
}

func (r *locationRepository) ListMunicipiosByDepartamento(departamentoID uuid.UUID, searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*locationmodels.Municipio], error) {
	var municipios []*locationmodels.Municipio
	var totalCount int64

	searchQuery.Normalize()

	pageNumber := searchQuery.PageNumber
	pageSize := searchQuery.PageSize
	query := r.db.Model(&locationmodels.Municipio{}).Where("departamento_id = ?", departamentoID)

	if searchQuery.SearchTerm != "" {
		searchTerm := "%" + searchQuery.SearchTerm + "%"
		query = query.Where("name ILIKE ?", searchTerm)
	}

	if err := query.Count(&totalCount).Error; err != nil {
		return wrappers.PagedResult[*locationmodels.Municipio]{
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	offset := (pageNumber - 1) * pageSize
	err := query.Order("name ASC").
		Limit(pageSize).
		Offset(offset).
		Find(&municipios).Error
	if err != nil {
		return wrappers.PagedResult[*locationmodels.Municipio]{
			TotalCount: totalCount,
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	return wrappers.PagedResult[*locationmodels.Municipio]{
		Data:       municipios,
		TotalCount: totalCount,
		PageNumber: pageNumber,
		PageSize:   pageSize,
		Success:    true,
	}, nil
}

// Communities

func (r *locationRepository) CreateCommunity(community *locationmodels.Community) error {
	return r.db.Create(community).Error
}

func (r *locationRepository) GetCommunityByID(id uuid.UUID) (*locationmodels.Community, error) {
	var community locationmodels.Community
	err := r.db.First(&community, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &community, nil
}

func (r *locationRepository) ListCommunitiesByMunicipio(municipioID uuid.UUID, searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*locationmodels.Community], error) {
	var communities []*locationmodels.Community
	var totalCount int64

	searchQuery.Normalize()

	pageNumber := searchQuery.PageNumber
	pageSize := searchQuery.PageSize
	query := r.db.Model(&locationmodels.Community{}).Where("municipio_id = ?", municipioID)

	if searchQuery.SearchTerm != "" {
		searchTerm := "%" + searchQuery.SearchTerm + "%"
		query = query.Where("name ILIKE ?", searchTerm)
	}

	if err := query.Count(&totalCount).Error; err != nil {
		return wrappers.PagedResult[*locationmodels.Community]{
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	offset := (pageNumber - 1) * pageSize
	err := query.Order("name ASC").
		Limit(pageSize).
		Offset(offset).
		Find(&communities).Error
	if err != nil {
		return wrappers.PagedResult[*locationmodels.Community]{
			TotalCount: totalCount,
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	return wrappers.PagedResult[*locationmodels.Community]{
		Data:       communities,
		TotalCount: totalCount,
		PageNumber: pageNumber,
		PageSize:   pageSize,
		Success:    true,
	}, nil
}
