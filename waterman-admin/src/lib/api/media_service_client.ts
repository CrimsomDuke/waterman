import { PUBLIC_MGS_API_URL } from '$app/env/public';

/**
 * HTTP client for the Media Gateway Service (MGS).
 *
 * In dev the frontend uploads through the BLS proxy (`api.upload`), which is
 * same-origin. This direct client exists for flows that talk to the MGS
 * directly (e.g. listing media records); media *bytes* are always served
 * straight from the MGS using the ready-to-use URLs the BLS returns.
 */
const MGS_ROOT = PUBLIC_MGS_API_URL.replace(/\/+$/, '');
const MGS_V1 = `${MGS_ROOT}/api/v1`;

/** Ready-to-use URL to stream a media file's bytes. */
export function mediaUrl(mediaId: string): string {
	return `${MGS_V1}/media/${mediaId}`;
}

interface UploadMediaResponse {
	id: string;
	url: string;
}

export const mediaServiceClient = {
	/** Direct upload to the MGS (`multipart/form-data`, field name `file`). */
	async upload(file: File): Promise<UploadMediaResponse> {
		const form = new FormData();
		form.append('file', file);

		const res = await fetch(`${MGS_V1}/media`, { method: 'POST', body: form });
		if (!res.ok) throw new Error(`Media upload failed (${res.status})`);

		const body = (await res.json()) as { Data: UploadMediaResponse; Success: boolean; ErrorMessage: string | null };
		if (!body.Success) throw new Error(body.ErrorMessage ?? 'Media upload failed');
		return body.Data;
	},

	mediaUrl
};
