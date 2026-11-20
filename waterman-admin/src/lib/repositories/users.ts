import { api } from '#lib/api/client';
import type { CreateUserRequest, UpdateUserRequest, UserResponse } from '#lib/dtos/users';
import type { PagedResult } from '#lib/utils/wrappers/paged_result';
import type { SearchQuery } from '#lib/utils/wrappers/search_query';

export interface UserListQuery extends SearchQuery {
	/** Optional role filter (`ADMINISTRATOR` / `TECHNICIAN`), supported by the BLS. */
	role?: string;
}

/**
 * Data access for /api/v1/users. No business logic here: only transport
 * concerns. All methods unwrap `BaseResult` via the api client and throw
 * `ApiError` with the backend ErrorMessage on failure.
 */
export const usersRepository = {
	list(query: UserListQuery): Promise<PagedResult<UserResponse>> {
		return api.getPaged<UserResponse>('/users', query);
	},

	get(id: string): Promise<UserResponse> {
		return api.get<UserResponse>(`/users/${id}`);
	},

	create(request: CreateUserRequest): Promise<UserResponse> {
		return api.post<UserResponse>('/users', request);
	},

	update(id: string, request: UpdateUserRequest): Promise<UserResponse> {
		return api.put<UserResponse>(`/users/${id}`, request);
	},

	remove(id: string): Promise<boolean> {
		return api.del<boolean>(`/users/${id}`);
	}
};
