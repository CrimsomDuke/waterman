import { api } from '#lib/api/client';
import type {
	AssignWaterBodyRequest,
	CreateFieldResearchRequest,
	FieldResearchResponse,
	UpdateFieldResearchRequest
} from '#lib/dtos/fieldresearch';
import type { PagedResult } from '#lib/utils/wrappers/paged_result';
import type { SearchQuery } from '#lib/utils/wrappers/search_query';

export interface FieldResearchListQuery extends SearchQuery {
	departamentoId?: string;
	waterBodyId?: string;
	technicianId?: string;
}

/**
 * Data access for /api/v1/field-researches.
 * Note: the BLS automatically scopes the list to the logged-in technician
 * when the JWT role is TECHNICIAN (the same endpoint powers both portals).
 */
export const fieldResearchRepository = {
	list(query: FieldResearchListQuery = {}): Promise<PagedResult<FieldResearchResponse>> {
		return api.getPaged<FieldResearchResponse>('/field-researches', query);
	},

	get(id: string): Promise<FieldResearchResponse> {
		return api.get<FieldResearchResponse>(`/field-researches/${id}`);
	},

	create(request: CreateFieldResearchRequest): Promise<FieldResearchResponse> {
		return api.post<FieldResearchResponse>('/field-researches', request);
	},

	update(id: string, request: UpdateFieldResearchRequest): Promise<FieldResearchResponse> {
		return api.put<FieldResearchResponse>(`/field-researches/${id}`, request);
	},

	remove(id: string): Promise<boolean> {
		return api.del<boolean>(`/field-researches/${id}`);
	},

	/** Links one water body to the trip (creates the WaterBodyResearch). */
	assignWaterBody(id: string, waterBodyId: string): Promise<FieldResearchResponse> {
		const request: AssignWaterBodyRequest = { water_body_id: waterBodyId };
		return api.post<FieldResearchResponse>(`/field-researches/${id}/water-bodies`, request);
	}
};
