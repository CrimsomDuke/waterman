/** Role enum values used by the BLS (`enums/role_types.go`). */
export type RoleName = 'ADMINISTRATOR' | 'TECHNICIAN';

export const ROLES: RoleName[] = ['ADMINISTRATOR', 'TECHNICIAN'];

/** Mirrors `UserResponse` (user_dtos.go). */
export interface UserResponse {
	id: string;
	username: string;
	first_name: string;
	last_name: string;
	role_name: RoleName;
	researcher_id?: string | null;
	/** ISO-8601 timestamp. */
	creation_date: string;
	/** ISO-8601 timestamp, null until the first login. */
	last_login_date?: string | null;
}

/** Mirrors `CreateUserRequest`. */
export interface CreateUserRequest {
	username: string;
	first_name: string;
	last_name: string;
	password: string;
	role_name: RoleName;
}

/** Mirrors `UpdateUserRequest` (partial by design: names only). */
export interface UpdateUserRequest {
	first_name: string;
	last_name: string;
}
