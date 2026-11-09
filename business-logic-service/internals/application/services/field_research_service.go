package services

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	"crimsomlabs.com/waterman/backend/internals/application/mappers"
	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

// Sentinel errors used to map application outcomes to HTTP status codes.
var (
	ErrFieldResearchNotFound    = errors.New("field research not found")
	ErrTechnicianNotFound       = errors.New("technician not found or not a technician")
	ErrFieldResearchLocked      = errors.New("field research has sampling analyses attached and cannot be edited or deleted")
	ErrWaterBodyAlreadyAssigned = errors.New("water body is already assigned to this field research")
)

type IFieldResearchService interface {
	GetByID(id uuid.UUID) wrappers.BaseResult[*dtos.FieldResearchResponse]
	Create(request dtos.CreateFieldResearchRequest) wrappers.BaseResult[*dtos.FieldResearchResponse]
	// listScopeResearcherID restricts the listing to a single researcher
	// (used when a Technician requests their OWN trips via the JWT context).
	List(filters *domrepos.FieldResearchFilters, searchQuery *wrappers.SearchQuery, listScopeResearcherID *uuid.UUID) wrappers.PagedResult[*dtos.FieldResearchResponse]
	Update(id uuid.UUID, request dtos.UpdateFieldResearchRequest) wrappers.BaseResult[*dtos.FieldResearchResponse]
	Delete(id uuid.UUID) wrappers.BaseResult[bool]
	AssignWaterBody(fieldResearchID, waterBodyID uuid.UUID) wrappers.BaseResult[*dtos.FieldResearchResponse]
}

type fieldResearchService struct {
	fieldResearchRepo domrepos.IFieldResearchRepository
	researcherRepo    domrepos.IResearcherRepository
	userRepo          domrepos.IUserRepository
	waterBodyRepo     domrepos.IWaterBodyRepository
}

func NewFieldResearchService(
	fieldResearchRepo domrepos.IFieldResearchRepository,
	researcherRepo domrepos.IResearcherRepository,
	userRepo domrepos.IUserRepository,
	waterBodyRepo domrepos.IWaterBodyRepository,
) IFieldResearchService {
	return &fieldResearchService{
		fieldResearchRepo: fieldResearchRepo,
		researcherRepo:    researcherRepo,
		userRepo:          userRepo,
		waterBodyRepo:     waterBodyRepo,
	}
}

func (s *fieldResearchService) GetByID(id uuid.UUID) wrappers.BaseResult[*dtos.FieldResearchResponse] {
	fieldResearch, err := s.fieldResearchRepo.GetByID(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to fetch field research: %v", err))
	}
	if fieldResearch == nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](ErrFieldResearchNotFound.Error())
	}

	response, err := s.buildResponse(fieldResearch)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to load field research: %v", err))
	}

	return wrappers.NewSuccessBaseResult(response)
}

func (s *fieldResearchService) Create(request dtos.CreateFieldResearchRequest) wrappers.BaseResult[*dtos.FieldResearchResponse] {
	if request.Name == "" {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse]("name is required")
	}

	// The assigned technician must exist and have an associated Researcher
	// record (created along the technician user).
	user, err := s.userRepo.GetByID(request.TechnicianID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to fetch technician user: %v", err))
	}
	if user == nil || user.Role.RoleName != enums.RoleTechnician {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](ErrTechnicianNotFound.Error())
	}
	researcher, err := s.researcherRepo.GetByUserID(user.ID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to fetch researcher record: %v", err))
	}
	if researcher == nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](ErrTechnicianNotFound.Error())
	}

	fieldResearch := &researchs.FieldResearch{
		ID:           uuid.New(),
		ResearcherID: researcher.ID,
		Name:         request.Name,
		StartDate:    request.StartDate,
		Description:  request.Description,
	}

	if err := s.fieldResearchRepo.Create(fieldResearch); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to persist field research: %v", err))
	}

	response, err := s.buildResponse(fieldResearch)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to load field research: %v", err))
	}

	return wrappers.NewSuccessBaseResult(response)
}

func (s *fieldResearchService) List(filters *domrepos.FieldResearchFilters, searchQuery *wrappers.SearchQuery, listScopeResearcherID *uuid.UUID) wrappers.PagedResult[*dtos.FieldResearchResponse] {
	if searchQuery == nil {
		searchQuery = wrappers.NewSearchQuery("", 1, 10)
	}

	// Technicians may only see the trips assigned to them: the JWT
	// ResearcherID claim overrides any client-provided filters.
	if listScopeResearcherID != nil {
		filters = &domrepos.FieldResearchFilters{ResearcherID: listScopeResearcherID}
	}

	result, err := s.fieldResearchRepo.List(filters, searchQuery)
	if err != nil {
		return wrappers.NewErrorPagedResult[*dtos.FieldResearchResponse](searchQuery.PageNumber, searchQuery.PageSize, err.Error())
	}

	responses := make([]*dtos.FieldResearchResponse, 0, len(result.Data))
	for _, fr := range result.Data {
		if fr == nil {
			continue
		}
		response, err := s.buildResponse(fr)
		if err != nil {
			return wrappers.NewErrorPagedResult[*dtos.FieldResearchResponse](searchQuery.PageNumber, searchQuery.PageSize, err.Error())
		}
		responses = append(responses, response)
	}

	return wrappers.NewPagedResult(
		responses,
		result.TotalCount,
		result.PageNumber,
		result.PageSize,
		result.Success,
		nil,
	)
}

func (s *fieldResearchService) Update(id uuid.UUID, request dtos.UpdateFieldResearchRequest) wrappers.BaseResult[*dtos.FieldResearchResponse] {
	fieldResearch, err := s.fieldResearchRepo.GetByID(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to fetch field research: %v", err))
	}
	if fieldResearch == nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](ErrFieldResearchNotFound.Error())
	}

	// Data integrity rule: trips with sampling analyses are immutable.
	locked, err := s.fieldResearchRepo.HasAnalyses(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to verify analyses: %v", err))
	}
	if locked {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](ErrFieldResearchLocked.Error())
	}

	if request.Name != nil && *request.Name != "" {
		fieldResearch.Name = *request.Name
	}
	if request.StartDate != nil {
		fieldResearch.StartDate = *request.StartDate
	}
	if request.EndDate != nil {
		fieldResearch.EndDate = request.EndDate
	}
	if request.Description != nil {
		fieldResearch.Description = *request.Description
	}

	if err := s.fieldResearchRepo.Update(fieldResearch); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to update field research: %v", err))
	}

	response, err := s.buildResponse(fieldResearch)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to load field research: %v", err))
	}

	return wrappers.NewSuccessBaseResult(response)
}

func (s *fieldResearchService) Delete(id uuid.UUID) wrappers.BaseResult[bool] {
	fieldResearch, err := s.fieldResearchRepo.GetByID(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to fetch field research: %v", err))
	}
	if fieldResearch == nil {
		return wrappers.NewErrorBaseResult[bool](ErrFieldResearchNotFound.Error())
	}

	// Data integrity rule: trips with sampling analyses cannot be deleted.
	locked, err := s.fieldResearchRepo.HasAnalyses(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to verify analyses: %v", err))
	}
	if locked {
		return wrappers.NewErrorBaseResult[bool](ErrFieldResearchLocked.Error())
	}

	if err := s.fieldResearchRepo.Delete(id); err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to delete field research: %v", err))
	}

	return wrappers.NewSuccessBaseResult(true)
}

func (s *fieldResearchService) AssignWaterBody(fieldResearchID, waterBodyID uuid.UUID) wrappers.BaseResult[*dtos.FieldResearchResponse] {
	fieldResearch, err := s.fieldResearchRepo.GetByID(fieldResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to fetch field research: %v", err))
	}
	if fieldResearch == nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](ErrFieldResearchNotFound.Error())
	}

	waterBody, err := s.waterBodyRepo.GetByID(waterBodyID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to fetch water body: %v", err))
	}
	if waterBody == nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](ErrWaterBodyNotFound.Error())
	}

	// Prevent duplicated WaterBodyResearch junction records.
	exists, err := s.fieldResearchRepo.HasWaterBody(fieldResearchID, waterBodyID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to verify assignment: %v", err))
	}
	if exists {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](ErrWaterBodyAlreadyAssigned.Error())
	}

	junction := &researchs.WaterBodyResearch{
		ID:              uuid.New(),
		WaterBodyID:     waterBodyID,
		FieldResearchID: fieldResearchID,
	}
	if err := s.fieldResearchRepo.AssignWaterBody(junction); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to assign water body: %v", err))
	}

	response, err := s.buildResponse(fieldResearch)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FieldResearchResponse](fmt.Sprintf("failed to load assignments: %v", err))
	}

	return wrappers.NewSuccessBaseResult(response)
}

// buildResponse enriches a FieldResearch with its sampling-site junction
// records (WaterBodyResearch), exposing both the water body IDs and the
// junction IDs used for analyses and media.
func (s *fieldResearchService) buildResponse(fieldResearch *researchs.FieldResearch) (*dtos.FieldResearchResponse, error) {
	junctions, err := s.fieldResearchRepo.GetWaterBodyResearches(fieldResearch.ID)
	if err != nil {
		return nil, err
	}
	fieldResearch.Researches = junctions

	return mappers.ToFieldResearchResponse(fieldResearch), nil
}
