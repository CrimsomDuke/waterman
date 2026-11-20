import { api } from '#lib/api/client';

/**
 * Response of the BLS media proxy (`POST /api/v1/media`).
 * Only `id` is guaranteed meaningful (the MGS answers id + url).
 */
export interface UploadedMedia {
	id: string;
	url?: string;
	original_name?: string;
	mime_type?: string;
	file_size_bytes?: number;
}

/**
 * Cross-service media upload coordination:
 * 1. upload every raw file through the BLS proxy (which forwards to the MGS),
 * 2. collect the returned MediaFile IDs,
 * 3. hand the ID array to the given BLS link callback.
 */
export const mediaService = {
	async uploadFiles(files: File[]): Promise<string[]> {
		const ids: string[] = [];
		for (const file of files) {
			const uploaded = await api.upload<UploadedMedia>('/media', file);
			ids.push(uploaded.id);
		}
		return ids;
	},

	/**
	 * Uploads the files and links them in one go.
	 * Returns the number of linked files; throws ApiError on failure.
	 */
	async uploadAndLink(files: File[], link: (mediaIds: string[]) => Promise<unknown>): Promise<number> {
		const ids = await this.uploadFiles(files);
		if (ids.length === 0) return 0;
		await link(ids);
		return ids.length;
	}
};
