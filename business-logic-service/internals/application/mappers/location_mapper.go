package mappers

import (
	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	locationmodels "crimsomlabs.com/waterman/backend/internals/domain/models/classifier"
)

func ToDepartamentoResponse(dep *locationmodels.Departamento) *dtos.DepartamentoResponse {
	return &dtos.DepartamentoResponse{
		ID:   dep.ID,
		Name: dep.Name,
	}
}

func ToDepartamentoResponseList(departamentos []*locationmodels.Departamento) []*dtos.DepartamentoResponse {
	result := make([]*dtos.DepartamentoResponse, 0, len(departamentos))
	for _, dep := range departamentos {
		if dep != nil {
			result = append(result, ToDepartamentoResponse(dep))
		}
	}
	return result
}

func ToMunicipioResponse(municipio *locationmodels.Municipio) *dtos.MunicipioResponse {
	return &dtos.MunicipioResponse{
		ID:             municipio.ID,
		Name:           municipio.Name,
		DepartamentoID: municipio.DepartamentoID,
	}
}

func ToMunicipioResponseList(municipios []*locationmodels.Municipio) []*dtos.MunicipioResponse {
	result := make([]*dtos.MunicipioResponse, 0, len(municipios))
	for _, m := range municipios {
		if m != nil {
			result = append(result, ToMunicipioResponse(m))
		}
	}
	return result
}

func ToCommunityResponse(community *locationmodels.Community) *dtos.CommunityResponse {
	return &dtos.CommunityResponse{
		ID:          community.ID,
		Name:        community.Name,
		MunicipioID: community.MunicipioID,
	}
}

func ToCommunityResponseList(communities []*locationmodels.Community) []*dtos.CommunityResponse {
	result := make([]*dtos.CommunityResponse, 0, len(communities))
	for _, c := range communities {
		if c != nil {
			result = append(result, ToCommunityResponse(c))
		}
	}
	return result
}
