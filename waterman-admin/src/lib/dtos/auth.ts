import type { UserResponse } from './users';

/** Mirrors `LoginRequest`. */
export interface LoginRequest {
	username: string;
	password: string;
}

/** Mirrors `LoginResponse`. The role/identity is inside the JWT payload. */
export interface LoginResponse {
	token: string;
	user: UserResponse;
}
