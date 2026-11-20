import { goto } from '$app/navigation';
import { PUBLIC_WATERMAN_API_URL } from '$app/env/public';
import { session } from '#lib/services/session.svelte';
import { ApiError, type BaseResult } from '#lib/utils/wrappers/base_result';
import type { PagedResult } from '#lib/utils/wrappers/paged_result';
import { toSearchParams, type SearchQuery } from '#lib/utils/wrappers/search_query';

/**
 * HTTP client for the Waterman Business Logic Service.
 *
 * - Base URL comes from `PUBLIC_WATERMAN_API_URL` (empty in dev => same-origin,
 *   proxied by Vite to the BLS to avoid CORS).
 * - Every JSON endpoint is wrapped in `BaseResult<T>`; this client unwraps it
 *   and throws `ApiError(ErrorMessage)` on failure.
 * - A 401 anywhere clears the session and redirects to /auth/login.
 */
const API_ROOT = PUBLIC_WATERMAN_API_URL.replace(/\/+$/, '');
const API_V1 = `${API_ROOT}/api/v1`;

function buildUrl(path: string): string {
	return `${API_V1}${path}`;
}

function authHeaders(json: boolean): HeadersInit {
	const headers: Record<string, string> = {};
	if (json) headers['Content-Type'] = 'application/json';
	const token = session.token;
	if (token) headers['Authorization'] = `Bearer ${token}`;
	return headers;
}

/** Handles a rejected/401 response: kill the session, send the user to login. */
function handleUnauthorized(): ApiError {
	session.clear();
	void goto('/auth/login');
	return new ApiError('Your session has expired. Please log in again.', 401);
}

async function toEnvelope<T>(res: Response): Promise<BaseResult<T>> {
	let body: unknown;
	try {
		body = await res.json();
	} catch {
		if (res.status === 401) throw handleUnauthorized();
		throw new ApiError(`Unexpected response from the API (${res.status})`, res.status);
	}

	const envelope = body as BaseResult<T>;
	// Non-enveloped payload (defensive: media streams, plain health checks...).
	if (!envelope || typeof envelope.Success !== 'boolean') {
		if (res.status === 401) throw handleUnauthorized();
		if (!res.ok) throw new ApiError(`Request failed (${res.status})`, res.status);
		return { Data: body as T, Success: true, ErrorMessage: null };
	}

	if (res.status === 401) throw handleUnauthorized();
	if (!envelope.Success) {
		throw new ApiError(envelope.ErrorMessage ?? `Request failed (${res.status})`, res.status);
	}
	return envelope;
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
	let res: Response;
	try {
		res = await fetch(buildUrl(path), {
			method,
			headers: authHeaders(body !== undefined && !(body instanceof FormData)),
			body:
				body === undefined
					? undefined
					: body instanceof FormData
						? body
						: JSON.stringify(body)
		});
	} catch {
		throw new ApiError('Cannot reach the Waterman API. Is the backend running?', 0);
	}
	return (await toEnvelope<T>(res)).Data;
}

export const api = {
	/** GET expecting an unwrapped `T`. */
	get<T>(path: string): Promise<T> {
		return request<T>('GET', path);
	},

	/**
	 * GET expecting a `PagedResult<T>` body (it is itself the envelope:
	 * `Data` is the page of items, plus TotalCount/PageNumber/PageSize).
	 */
	async getPaged<T>(
		path: string,
		query: SearchQuery & Record<string, string | number | undefined> | object
	): Promise<PagedResult<T>> {
		let res: Response;
		try {
			res = await fetch(`${buildUrl(path)}${toSearchParams(query)}`, {
				method: 'GET',
				headers: authHeaders(false)
			});
		} catch {
			throw new ApiError('Cannot reach the Waterman API. Is the backend running?', 0);
		}

		let raw: (PagedResult<T> & Partial<BaseResult<T>>) | null;
		try {
			raw = (await res.json()) as PagedResult<T> & Partial<BaseResult<T>>;
		} catch {
			if (res.status === 401) throw handleUnauthorized();
			throw new ApiError(`Unexpected response from the API (${res.status})`, res.status);
		}

		if (res.status === 401) throw handleUnauthorized();
		if (raw.Success === false) {
			throw new ApiError(raw.ErrorMessage ?? `Request failed (${res.status})`, res.status);
		}
		if (!Array.isArray(raw.Data)) {
			throw new ApiError(`Unexpected response from the API (${res.status})`, res.status);
		}
		return {
			Data: raw.Data,
			TotalCount: raw.TotalCount ?? raw.Data.length,
			PageNumber: raw.PageNumber ?? 1,
			PageSize: raw.PageSize ?? raw.Data.length,
			Success: true,
			ErrorMessage: null
		};
	},

	post<T>(path: string, body?: unknown): Promise<T> {
		return request<T>('POST', path, body);
	},

	put<T>(path: string, body?: unknown): Promise<T> {
		return request<T>('PUT', path, body);
	},

	del<T>(path: string): Promise<T> {
		return request<T>('DELETE', path);
	},

	/**
	 * Uploads a binary file through the BLS media proxy (`POST /api/v1/media`,
	 * multipart field name `file`). The BLS forwards it to the MGS and answers
	 * an upload DTO (at least `{ id, url }`).
	 */
	upload<T>(path: string, file: File, field = 'file'): Promise<T> {
		const form = new FormData();
		form.append(field, file);
		return request<T>('POST', path, form);
	}
};
