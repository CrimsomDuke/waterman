/**
 * Mirror of the Go `BaseResult[T]` envelope returned by every
 * Waterman BLS and MGS endpoint.
 *
 * NOTE: field names are PascalCase because the Go structs have no
 * `json` struct tags (Go marshals field names as-is).
 */
export interface BaseResult<T> {
	Data: T;
	Success: boolean;
	ErrorMessage: string | null;
}

/** Error thrown by the API client when the backend reports `Success: false`. */
export class ApiError extends Error {
	/** HTTP status code, or 0 when the request never reached the backend. */
	status: number;

	constructor(message: string, status: number) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
	}
}

/** Extracts a human-readable message from anything thrown during a request. */
export function getErrorMessage(error: unknown): string {
	if (error instanceof ApiError) return error.message;
	if (error instanceof Error && error.message) return error.message;
	return 'Unexpected error, please try again';
}
