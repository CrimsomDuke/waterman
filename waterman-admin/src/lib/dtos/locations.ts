/**
 * Location hierarchy DTOs: Departamentos -> Municipios -> Communities.
 * Only create + list endpoints exist in the BLS (no update/delete).
 */

/** Mirrors `DepartamentoResponse`. */
export interface DepartamentoResponse {
	id: string;
	name: string;
}

/** Mirrors `CreateDepartamentoRequest`. */
export interface CreateDepartamentoRequest {
	name: string;
}

/** Mirrors `MunicipioResponse`. Lists are always filtered by `departamentoId`. */
export interface MunicipioResponse {
	id: string;
	name: string;
	departamento_id: string;
}

/** Mirrors `CreateMunicipioRequest`. */
export interface CreateMunicipioRequest {
	departamento_id: string;
	name: string;
}

/** Mirrors `CommunityResponse`. Lists are always filtered by `municipioId`. */
export interface CommunityResponse {
	id: string;
	name: string;
	municipio_id: string;
}

/** Mirrors `CreateCommunityRequest`. */
export interface CreateCommunityRequest {
	municipio_id: string;
	name: string;
}
