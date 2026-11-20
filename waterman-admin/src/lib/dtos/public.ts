/** Mirrors `PublicWaterBodyMediaItem`. */
export interface PublicWaterBodyMedia {
	id: string;
	url: string;
}

/** Mirrors `PublicWaterBodySummary` (public portal, no auth). */
export interface PublicWaterBodySummary {
	id: string;
	community_id: string;
	name: string;
	type: string;
	long: number;
	lat: number;
	width?: number | null;
	height?: number | null;
	quality_status: string;
	latest_ntu?: number | null;
	latest_sample_date?: string | null;
	published_research_count: number;
	media: PublicWaterBodyMedia[];
}
