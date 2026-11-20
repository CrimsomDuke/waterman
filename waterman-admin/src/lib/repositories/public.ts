import { api } from '#lib/api/client';
import type { PublicWaterBodySummary } from '#lib/dtos/public';

/** Data access for the unauthenticated public portal endpoints. */
export const publicRepository = {
	listWaterBodies(): Promise<PublicWaterBodySummary[]> {
		return api.get<PublicWaterBodySummary[]>('/public/water-bodies');
	}
};
