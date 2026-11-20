/**
 * Mirror of the Go `PagedResult[T]` envelope used by every list endpoint.
 * Unlike `BaseResult`, the `Data` payload here is the page of items itself.
 */
export interface PagedResult<T> {
	Data: T[];
	TotalCount: number;
	PageNumber: number;
	PageSize: number;
	Success: boolean;
	ErrorMessage: string | null;
}
