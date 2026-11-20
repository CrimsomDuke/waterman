/** Mirrors `CreateFlowAnalysisRequest` (date optional, defaults to now). */
export interface CreateFlowAnalysisRequest {
	date?: string | null;
	recorded_water_speed: number;
	width_sample_site: number;
	height_sample_site: number;
}

/** Mirrors `UpdateFlowAnalysisRequest` (partial). */
export interface UpdateFlowAnalysisRequest {
	date?: string | null;
	recorded_water_speed?: number;
	width_sample_site?: number;
	height_sample_site?: number;
}

/** Mirrors `FlowAnalysisResponse` (backend calculates section + flow Q). */
export interface FlowAnalysisResponse {
	id: string;
	water_body_research_id: string;
	date: string;
	recorded_water_speed: number;
	width_sample_site: number;
	height_sample_site: number;
	sample_site_section: number;
	calculated_flow_q: number;
}

/** Mirrors `CreateTurbidityAnalysisRequest` (date optional, defaults to now). */
export interface CreateTurbidityAnalysisRequest {
	date?: string | null;
	ntu: number;
}

/** Mirrors `UpdateTurbidityAnalysisRequest` (partial). */
export interface UpdateTurbidityAnalysisRequest {
	date?: string | null;
	ntu?: number;
}

/** Mirrors `TurbidityAnalysisResponse`. */
export interface TurbidityAnalysisResponse {
	id: string;
	water_body_research_id: string;
	date: string;
	ntu: number;
	quality_status: string;
}

/** Mirrors `SetInformationArticleRequest`. */
export interface SetInformationArticleRequest {
	information_article: string;
}

/** Mirrors `ResearchMediaItemResponse`. */
export interface ResearchMediaItem {
	id: string;
	url: string;
}

/** Mirrors `ResearchMediaListResponse` (media gallery of a WaterBodyResearch). */
export interface ResearchMediaListResponse {
	water_body_research_id: string;
	media_ids: string[];
	media: ResearchMediaItem[];
}

/** Mirrors `WaterBodyResearchResponse`. */
export interface WaterBodyResearchResponse {
	id: string;
	water_body_id: string;
	field_research_id: string;
	information_article: string;
	is_published: boolean;
}
