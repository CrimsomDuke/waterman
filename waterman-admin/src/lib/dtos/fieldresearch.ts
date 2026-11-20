/** Mirrors `CreateFieldResearchRequest` (technician_id = the technician's USER id). */
export interface CreateFieldResearchRequest {
	name: string;
	start_date: string;
	technician_id: string;
	description: string;
}

/** Mirrors `UpdateFieldResearchRequest` (partial = pointer fields). */
export interface UpdateFieldResearchRequest {
	name?: string;
	start_date?: string;
	end_date?: string | null;
	description?: string;
}

/** Mirrors `WaterBodyResearchSummary`. */
export interface WaterBodyResearchSummary {
	id: string;
	water_body_id: string;
	information_article: string;
	is_published: boolean;
}

/** Mirrors `FieldResearchResponse`. */
export interface FieldResearchResponse {
	id: string;
	researcher_id: string;
	name: string;
	start_date: string;
	end_date?: string | null;
	description: string;
	water_body_ids: string[];
	water_body_researches: WaterBodyResearchSummary[];
}

/** Mirrors `AssignWaterBodyRequest`. */
export interface AssignWaterBodyRequest {
	water_body_id: string;
}
