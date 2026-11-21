import { api } from '#lib/api/client';
import type {
	CreateFlowAnalysisRequest,
	CreateTurbidityAnalysisRequest,
	FlowAnalysisResponse,
	ResearchMediaListResponse,
	SetInformationArticleRequest,
	TurbidityAnalysisResponse,
	UpdateFlowAnalysisRequest,
	UpdateTurbidityAnalysisRequest
} from '#lib/dtos/analyses';

/**
 * Data access for sampling sites (/api/v1/water-body-researches) and
 * analyses (/api/v1/analyses).
 *
 * Backend note: there are no GET endpoints for listing analyses — the UI
 * keeps session-created records in local state and edits/deletes by ID.
 */
export const analysesRepository = {
	registerFlow(waterBodyResearchId: string, request: CreateFlowAnalysisRequest): Promise<FlowAnalysisResponse> {
		return api.post<FlowAnalysisResponse>(`/water-body-researches/${waterBodyResearchId}/flow-analyses`, request);
	},

	listFlow(waterBodyResearchId: string): Promise<FlowAnalysisResponse[]> {
		return api.get<FlowAnalysisResponse[]>(`/water-body-researches/${waterBodyResearchId}/flow-analyses`);
	},

	updateFlow(analysisId: string, request: UpdateFlowAnalysisRequest): Promise<FlowAnalysisResponse> {
		return api.put<FlowAnalysisResponse>(`/analyses/flow/${analysisId}`, request);
	},

	deleteFlow(analysisId: string): Promise<boolean> {
		return api.del<boolean>(`/analyses/flow/${analysisId}`);
	},

	registerTurbidity(waterBodyResearchId: string, request: CreateTurbidityAnalysisRequest): Promise<TurbidityAnalysisResponse> {
		return api.post<TurbidityAnalysisResponse>(`/water-body-researches/${waterBodyResearchId}/turbidity-analyses`, request);
	},

	listTurbidity(waterBodyResearchId: string): Promise<TurbidityAnalysisResponse[]> {
		return api.get<TurbidityAnalysisResponse[]>(`/water-body-researches/${waterBodyResearchId}/turbidity-analyses`);
	},

	updateTurbidity(analysisId: string, request: UpdateTurbidityAnalysisRequest): Promise<TurbidityAnalysisResponse> {
		return api.put<TurbidityAnalysisResponse>(`/analyses/turbidity/${analysisId}`, request);
	},

	deleteTurbidity(analysisId: string): Promise<boolean> {
		return api.del<boolean>(`/analyses/turbidity/${analysisId}`);
	},

	// --- Admin-only: article + publish ---

	setInformationArticle(waterBodyResearchId: string, article: string): Promise<unknown> {
		const request: SetInformationArticleRequest = { information_article: article };
		return api.put(`/water-body-researches/${waterBodyResearchId}/article`, request);
	},

	publish(waterBodyResearchId: string): Promise<unknown> {
		return api.put(`/water-body-researches/${waterBodyResearchId}/publish`);
	},

	unpublish(waterBodyResearchId: string): Promise<unknown> {
		return api.put(`/water-body-researches/${waterBodyResearchId}/unpublish`);
	},

	// --- Sampling-site media (evidence) ---

	listMedia(waterBodyResearchId: string): Promise<ResearchMediaListResponse> {
		return api.get<ResearchMediaListResponse>(`/water-body-researches/${waterBodyResearchId}/media`);
	},

	linkMedia(waterBodyResearchId: string, mediaIds: string[]): Promise<ResearchMediaListResponse> {
		return api.post<ResearchMediaListResponse>(`/water-body-researches/${waterBodyResearchId}/media`, {
			media_ids: mediaIds
		});
	},

	unlinkMedia(waterBodyResearchId: string, mediaId: string): Promise<boolean> {
		return api.del<boolean>(`/water-body-researches/${waterBodyResearchId}/media/${mediaId}`);
	}
};
