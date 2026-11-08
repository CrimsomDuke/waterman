package repositories

import (
	"github.com/google/uuid"

	locationmodels "crimsomlabs.com/waterman/backend/internals/domain/models/classifier"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

type ILocationRepository interface {
	// Departamentos
	CreateDepartamento(departamento *locationmodels.Departamento) error
	GetDepartamentoByID(id uuid.UUID) (*locationmodels.Departamento, error)
	ListDepartamentos(searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*locationmodels.Departamento], error)

	// Municipios
	CreateMunicipio(municipio *locationmodels.Municipio) error
	GetMunicipioByID(id uuid.UUID) (*locationmodels.Municipio, error)
	ListMunicipiosByDepartamento(departamentoID uuid.UUID, searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*locationmodels.Municipio], error)

	// Communities
	CreateCommunity(community *locationmodels.Community) error
	GetCommunityByID(id uuid.UUID) (*locationmodels.Community, error)
	ListCommunitiesByMunicipio(municipioID uuid.UUID, searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*locationmodels.Community], error)
}
