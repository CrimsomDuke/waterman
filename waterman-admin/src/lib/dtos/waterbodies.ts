/** Water body categories (`waterbody_dtos.go`). */
export type WaterBodyType = 'RIVER' | 'STREAM' | 'LAKE' | 'WETLAND';

export const WATER_BODY_TYPES: WaterBodyType[] = ['RIVER', 'STREAM', 'LAKE', 'WETLAND'];

export const WATER_BODY_TYPE_LABELS: Record<WaterBodyType, string> = {
	RIVER: 'Río',
	STREAM: 'Arroyo',
	LAKE: 'Lago',
	WETLAND: 'Humedal'
};

export function waterBodyTypeLabel(type: string): string {
	return WATER_BODY_TYPE_LABELS[type as WaterBodyType] ?? type;
}

/** Mirrors `CreateWaterBodyRequest`. */
export interface CreateWaterBodyRequest {
	community_id: string;
	name: string;
	type: WaterBodyType;
	long: number;
	lat: number;
	width?: number | null;
	height?: number | null;
}

/** Mirrors `UpdateWaterBodyRequest` (all fields optional = partial update). */
export interface UpdateWaterBodyRequest {
	name?: string;
	type?: WaterBodyType;
	long?: number;
	lat?: number;
	community_id?: string;
	width?: number | null;
	height?: number | null;
}

/** Mirrors `WaterBodyResponse`. */
export interface WaterBodyResponse {
	id: string;
	community_id: string;
	name: string;
	type: WaterBodyType;
	long: number;
	lat: number;
	width?: number | null;
	height?: number | null;
}

/** Mirrors `WaterBodyMediaItemResponse` (URL is ready to stream from the MGS). */
export interface WaterBodyMediaItem {
	id: string;
	url: string;
}

/** Mirrors `WaterBodyMediaListResponse`. */
export interface WaterBodyMediaListResponse {
	water_body_id: string;
	media_ids: string[];
	media: WaterBodyMediaItem[];
}
