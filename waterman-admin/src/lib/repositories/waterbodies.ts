import { api } from '#lib/api/client';
import type {
	CreateWaterBodyRequest,
	UpdateWaterBodyRequest,
	WaterBodyMediaListResponse,
	WaterBodyResponse
} from '#lib/dtos/waterbodies';
import type { PagedResult } from '#lib/utils/wrappers/paged_result';
import type { SearchQuery } from '#lib/utils/wrappers/search_query';

/**
 * Data access for /api/v1/water-bodies (Admin CRUD, authenticated reads)
 * and their media galleries.
 */
export const waterBodiesRepository = {
	list(query: SearchQuery = {}): Promise<PagedResult<WaterBodyResponse>> {
		return api.getPaged<WaterBodyResponse>('/water-bodies', query);
	},

	get(id: string): Promise<WaterBodyResponse> {
		return api.get<WaterBodyResponse>(`/water-bodies/${id}`);
	},

	create(request: CreateWaterBodyRequest): Promise<WaterBodyResponse> {
		return api.post<WaterBodyResponse>('/water-bodies', request);
	},

	update(id: string, request: UpdateWaterBodyRequest): Promise<WaterBodyResponse> {
		return api.put<WaterBodyResponse>(`/water-bodies/${id}`, request);
	},

	remove(id: string): Promise<boolean> {
		return api.del<boolean>(`/water-bodies/${id}`);
	},

	listMedia(id: string): Promise<WaterBodyMediaListResponse> {
		return api.get<WaterBodyMediaListResponse>(`/water-bodies/${id}/media`);
	},

	/** Links previously uploaded MGS files (`media_ids`) to the water body. */
	linkMedia(id: string, mediaIds: string[]): Promise<WaterBodyMediaListResponse> {
		return api.post<WaterBodyMediaListResponse>(`/water-bodies/${id}/media`, { media_ids: mediaIds });
	},

	unlinkMedia(id: string, mediaId: string): Promise<boolean> {
		return api.del<boolean>(`/water-bodies/${id}/media/${mediaId}`);
	}
};
