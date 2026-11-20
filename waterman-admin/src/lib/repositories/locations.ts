import { api } from '#lib/api/client';
import type {
	CommunityResponse,
	CreateCommunityRequest,
	CreateDepartamentoRequest,
	CreateMunicipioRequest,
	DepartamentoResponse,
	MunicipioResponse
} from '#lib/dtos/locations';
import type { PagedResult } from '#lib/utils/wrappers/paged_result';
import type { SearchQuery } from '#lib/utils/wrappers/search_query';

/**
 * Data access for the location hierarchy (Admin-only in the BLS):
 * Departamentos -> Municipios -> Communities.
 * Only create + list endpoints exist (no update/delete in the backend).
 * Municipio/Community lists REQUIRE their parent filter.
 */
export const locationsRepository = {
	listDepartamentos(query: SearchQuery = {}): Promise<PagedResult<DepartamentoResponse>> {
		return api.getPaged<DepartamentoResponse>('/departamentos', query);
	},

	createDepartamento(request: CreateDepartamentoRequest): Promise<DepartamentoResponse> {
		return api.post<DepartamentoResponse>('/departamentos', request);
	},

	listMunicipios(departamentoId: string, query: SearchQuery = {}): Promise<PagedResult<MunicipioResponse>> {
		return api.getPaged<MunicipioResponse>('/municipios', { departamentoId, ...query });
	},

	createMunicipio(request: CreateMunicipioRequest): Promise<MunicipioResponse> {
		return api.post<MunicipioResponse>('/municipios', request);
	},

	listCommunities(municipioId: string, query: SearchQuery = {}): Promise<PagedResult<CommunityResponse>> {
		return api.getPaged<CommunityResponse>('/communities', { municipioId, ...query });
	},

	createCommunity(request: CreateCommunityRequest): Promise<CommunityResponse> {
		return api.post<CommunityResponse>('/communities', request);
	}
};
