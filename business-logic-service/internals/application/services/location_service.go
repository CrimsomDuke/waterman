package services

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	"crimsomlabs.com/waterman/backend/internals/application/mappers"
	locationmodels "crimsomlabs.com/waterman/backend/internals/domain/models/classifier"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

// Sentinel errors used to map application outcomes to HTTP status codes.
var (
	ErrDepartamentoNotFound = errors.New("departamento not found")
	ErrMunicipioNotFound    = errors.New("municipio not found")
	ErrCommunityNotFound    = errors.New("community not found")
	ErrNameRequired         = errors.New("name is required")
)

type ILocationService interface {
	// Departamentos
	CreateDepartamento(request dtos.CreateDepartamentoRequest) wrappers.BaseResult[*dtos.DepartamentoResponse]
	ListDepartamentos(searchQuery *wrappers.SearchQuery) wrappers.PagedResult[*dtos.DepartamentoResponse]

	// Municipios
	CreateMunicipio(request dtos.CreateMunicipioRequest) wrappers.BaseResult[*dtos.MunicipioResponse]
	ListMunicipios(departamentoID uuid.UUID, searchQuery *wrappers.SearchQuery) wrappers.PagedResult[*dtos.MunicipioResponse]

	// Communities
	CreateCommunity(request dtos.CreateCommunityRequest) wrappers.BaseResult[*dtos.CommunityResponse]
	ListCommunities(municipioID uuid.UUID, searchQuery *wrappers.SearchQuery) wrappers.PagedResult[*dtos.CommunityResponse]
}

type locationService struct {
	locationRepo domrepos.ILocationRepository
}

func NewLocationService(locationRepo domrepos.ILocationRepository) ILocationService {
	return &locationService{
		locationRepo: locationRepo,
	}
}

func (s *locationService) CreateDepartamento(request dtos.CreateDepartamentoRequest) wrappers.BaseResult[*dtos.DepartamentoResponse] {
	if request.Name == "" {
		return wrappers.NewErrorBaseResult[*dtos.DepartamentoResponse](ErrNameRequired.Error())
	}

	dep := &locationmodels.Departamento{
		ID:   uuid.New(),
		Name: request.Name,
	}

	if err := s.locationRepo.CreateDepartamento(dep); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.DepartamentoResponse](fmt.Sprintf("failed to persist departamento: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToDepartamentoResponse(dep))
}

func (s *locationService) ListDepartamentos(searchQuery *wrappers.SearchQuery) wrappers.PagedResult[*dtos.DepartamentoResponse] {
	if searchQuery == nil {
		searchQuery = wrappers.NewSearchQuery("", 1, 10)
	}

	result, err := s.locationRepo.ListDepartamentos(searchQuery)
	if err != nil {
		return wrappers.NewErrorPagedResult[*dtos.DepartamentoResponse](searchQuery.PageNumber, searchQuery.PageSize, err.Error())
	}

	return wrappers.NewPagedResult(
		mappers.ToDepartamentoResponseList(result.Data),
		result.TotalCount,
		result.PageNumber,
		result.PageSize,
		result.Success,
		nil,
	)
}

func (s *locationService) CreateMunicipio(request dtos.CreateMunicipioRequest) wrappers.BaseResult[*dtos.MunicipioResponse] {
	if request.Name == "" {
		return wrappers.NewErrorBaseResult[*dtos.MunicipioResponse](ErrNameRequired.Error())
	}

	// The parent Departamento must exist before linking the Municipio.
	dep, err := s.locationRepo.GetDepartamentoByID(request.DepartamentoID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.MunicipioResponse](fmt.Sprintf("failed to fetch departamento: %v", err))
	}
	if dep == nil {
		return wrappers.NewErrorBaseResult[*dtos.MunicipioResponse](ErrDepartamentoNotFound.Error())
	}

	municipio := &locationmodels.Municipio{
		ID:             uuid.New(),
		DepartamentoID: dep.ID,
		Name:           request.Name,
	}

	if err := s.locationRepo.CreateMunicipio(municipio); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.MunicipioResponse](fmt.Sprintf("failed to persist municipio: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToMunicipioResponse(municipio))
}

func (s *locationService) ListMunicipios(departamentoID uuid.UUID, searchQuery *wrappers.SearchQuery) wrappers.PagedResult[*dtos.MunicipioResponse] {
	if searchQuery == nil {
		searchQuery = wrappers.NewSearchQuery("", 1, 10)
	}

	dep, err := s.locationRepo.GetDepartamentoByID(departamentoID)
	if err != nil {
		return wrappers.NewErrorPagedResult[*dtos.MunicipioResponse](searchQuery.PageNumber, searchQuery.PageSize, err.Error())
	}
	if dep == nil {
		return wrappers.NewErrorPagedResult[*dtos.MunicipioResponse](searchQuery.PageNumber, searchQuery.PageSize, ErrDepartamentoNotFound.Error())
	}

	result, err := s.locationRepo.ListMunicipiosByDepartamento(departamentoID, searchQuery)
	if err != nil {
		return wrappers.NewErrorPagedResult[*dtos.MunicipioResponse](searchQuery.PageNumber, searchQuery.PageSize, err.Error())
	}

	return wrappers.NewPagedResult(
		mappers.ToMunicipioResponseList(result.Data),
		result.TotalCount,
		result.PageNumber,
		result.PageSize,
		result.Success,
		nil,
	)
}

func (s *locationService) CreateCommunity(request dtos.CreateCommunityRequest) wrappers.BaseResult[*dtos.CommunityResponse] {
	if request.Name == "" {
		return wrappers.NewErrorBaseResult[*dtos.CommunityResponse](ErrNameRequired.Error())
	}

	// The parent Municipio must exist before linking the Community.
	municipio, err := s.locationRepo.GetMunicipioByID(request.MunicipioID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.CommunityResponse](fmt.Sprintf("failed to fetch municipio: %v", err))
	}
	if municipio == nil {
		return wrappers.NewErrorBaseResult[*dtos.CommunityResponse](ErrMunicipioNotFound.Error())
	}

	community := &locationmodels.Community{
		ID:          uuid.New(),
		MunicipioID: municipio.ID,
		Name:        request.Name,
	}

	if err := s.locationRepo.CreateCommunity(community); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.CommunityResponse](fmt.Sprintf("failed to persist community: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToCommunityResponse(community))
}

func (s *locationService) ListCommunities(municipioID uuid.UUID, searchQuery *wrappers.SearchQuery) wrappers.PagedResult[*dtos.CommunityResponse] {
	if searchQuery == nil {
		searchQuery = wrappers.NewSearchQuery("", 1, 10)
	}

	municipio, err := s.locationRepo.GetMunicipioByID(municipioID)
	if err != nil {
		return wrappers.NewErrorPagedResult[*dtos.CommunityResponse](searchQuery.PageNumber, searchQuery.PageSize, err.Error())
	}
	if municipio == nil {
		return wrappers.NewErrorPagedResult[*dtos.CommunityResponse](searchQuery.PageNumber, searchQuery.PageSize, ErrMunicipioNotFound.Error())
	}

	result, err := s.locationRepo.ListCommunitiesByMunicipio(municipioID, searchQuery)
	if err != nil {
		return wrappers.NewErrorPagedResult[*dtos.CommunityResponse](searchQuery.PageNumber, searchQuery.PageSize, err.Error())
	}

	return wrappers.NewPagedResult(
		mappers.ToCommunityResponseList(result.Data),
		result.TotalCount,
		result.PageNumber,
		result.PageSize,
		result.Success,
		nil,
	)
}
