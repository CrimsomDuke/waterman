package repositories

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

type fieldResearchRepository struct {
	db *gorm.DB
}

func NewFieldResearchRepository(db *gorm.DB) domrepos.IFieldResearchRepository {
	return &fieldResearchRepository{
		db: db,
	}
}

func (r *fieldResearchRepository) Create(fieldResearch *researchs.FieldResearch) error {
	return r.db.Create(fieldResearch).Error
}

func (r *fieldResearchRepository) GetByID(id uuid.UUID) (*researchs.FieldResearch, error) {
	var fieldResearch researchs.FieldResearch
	err := r.db.Preload("Researcher").First(&fieldResearch, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &fieldResearch, nil
}

func (r *fieldResearchRepository) List(filters *domrepos.FieldResearchFilters, searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*researchs.FieldResearch], error) {
	var fieldResearches []*researchs.FieldResearch
	var totalCount int64

	searchQuery.Normalize()

	pageNumber := searchQuery.PageNumber
	pageSize := searchQuery.PageSize
	query := r.db.Model(&researchs.FieldResearch{})

	if filters != nil {
		if filters.ResearcherID != nil {
			query = query.Where("researcher_id = ?", *filters.ResearcherID)
		}
		if filters.TechnicianID != nil {
			query = query.Where("researcher_id IN (SELECT id FROM researchers WHERE user_id = ?)", *filters.TechnicianID)
		}
		if filters.WaterBodyID != nil {
			query = query.Where("id IN (?)", r.db.Model(&researchs.WaterBodyResearch{}).
				Select("field_research_id").
				Where("water_body_id = ?", *filters.WaterBodyID))
		}
		if filters.DepartamentoID != nil {
			query = query.Where(`
				id IN (?)`,
				r.db.Table("water_body_researches").
					Select("water_body_researches.field_research_id").
					Joins("JOIN water_bodies ON water_bodies.id = water_body_researches.water_body_id").
					Joins("JOIN communities ON communities.id = water_bodies.community_id").
					Joins("JOIN municipios ON municipios.id = communities.municipio_id").
					Where("municipios.departamento_id = ?", *filters.DepartamentoID))
		}
	}

	if searchQuery.SearchTerm != "" {
		searchTerm := "%" + searchQuery.SearchTerm + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", searchTerm, searchTerm)
	}

	if err := query.Count(&totalCount).Error; err != nil {
		return wrappers.PagedResult[*researchs.FieldResearch]{
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	offset := (pageNumber - 1) * pageSize
	err := query.Preload("Researcher").
		Order("start_date DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&fieldResearches).Error
	if err != nil {
		return wrappers.PagedResult[*researchs.FieldResearch]{
			TotalCount: totalCount,
			PageNumber: pageNumber,
			PageSize:   pageSize,
			Success:    false,
		}, err
	}

	return wrappers.PagedResult[*researchs.FieldResearch]{
		Data:       fieldResearches,
		TotalCount: totalCount,
		PageNumber: pageNumber,
		PageSize:   pageSize,
		Success:    true,
	}, nil
}

func (r *fieldResearchRepository) Update(fieldResearch *researchs.FieldResearch) error {
	return r.db.Model(fieldResearch).
		Select("name", "start_date", "end_date", "description").
		Updates(fieldResearch).Error
}

func (r *fieldResearchRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&researchs.FieldResearch{}, "id = ?", id).Error
}

func (r *fieldResearchRepository) HasAnalyses(id uuid.UUID) (bool, error) {
	waterBodyResearchSubQuery := r.db.Model(&researchs.WaterBodyResearch{}).
		Select("id").
		Where("field_research_id = ?", id)

	var turbidityCount int64
	if err := r.db.Model(&researchs.TurbidityAnalysis{}).
		Where("water_body_research_id IN (?)", waterBodyResearchSubQuery).
		Count(&turbidityCount).Error; err != nil {
		return false, err
	}

	var flowCount int64
	if err := r.db.Model(&researchs.FlowAnalysis{}).
		Where("water_body_research_id IN (?)", waterBodyResearchSubQuery).
		Count(&flowCount).Error; err != nil {
		return false, err
	}

	return turbidityCount > 0 || flowCount > 0, nil
}

func (r *fieldResearchRepository) HasWaterBody(fieldResearchID, waterBodyID uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.Model(&researchs.WaterBodyResearch{}).
		Where("field_research_id = ? AND water_body_id = ?", fieldResearchID, waterBodyID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *fieldResearchRepository) AssignWaterBody(junction *researchs.WaterBodyResearch) error {
	return r.db.Create(junction).Error
}

func (r *fieldResearchRepository) GetWaterBodyResearches(fieldResearchID uuid.UUID) ([]researchs.WaterBodyResearch, error) {
	var junctions []researchs.WaterBodyResearch
	if err := r.db.Model(&researchs.WaterBodyResearch{}).
		Where("field_research_id = ?", fieldResearchID).
		Order("id ASC").
		Find(&junctions).Error; err != nil {
		return nil, err
	}
	return junctions, nil
}
