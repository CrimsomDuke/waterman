/**
 * Shared pagination/search contract expected by every list endpoint
 * (camelCase query params, matching the Go `SearchQuery` binding).
 */
export interface SearchQuery {
	searchTerm?: string;
	pageNumber?: number;
	pageSize?: number;
}

type QueryParams = SearchQuery & Record<string, string | number | boolean | undefined | null>;

/**
 * Serializes a query object into a URL query string.
 * `undefined`, `null` and empty strings are omitted.
 */
export function toSearchParams(query: object): string {
	const params = new URLSearchParams();
	for (const [key, value] of Object.entries(query)) {
		if (value === undefined || value === null || value === '') continue;
		params.set(key, String(value));
	}
	const encoded = params.toString();
	return encoded ? `?${encoded}` : '';
}
