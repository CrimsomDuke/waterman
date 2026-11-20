import { goto } from '$app/navigation';
import { api } from '#lib/api/client';
import type { LoginRequest, LoginResponse } from '#lib/dtos/auth';
import type { RoleName } from '#lib/dtos/users';
import { session } from '#lib/services/session.svelte';
import { decodeJwt } from '#lib/utils/jwt';

/** Where each role lands after logging in. */
export function homePathForRole(role: string | null | undefined): string {
	return role === 'ADMINISTRATOR' ? '/admin' : '/technician';
}

/**
 * Runs the login flow: POST /auth/login, decode the JWT claims
 * (user_id, role, researcher_id, exp) and store the session.
 * Throws ApiError on invalid credentials.
 */
export async function login(username: string, password: string): Promise<void> {
	const data = await api.post<LoginResponse>('/auth/login', { username, password } satisfies LoginRequest);
	const claims = decodeJwt(data.token);

	session.set({
		token: data.token,
		userId: claims?.user_id ?? data.user.id,
		username: data.user.username,
		role: (data.user.role_name ?? (claims?.role as RoleName | undefined)) ?? 'TECHNICIAN',
		researcherId: claims?.researcher_id ?? data.user.researcher_id ?? null,
		exp: claims?.exp ?? 0
	});
}

/** Clears the session state and returns to the login page. */
export async function logout(): Promise<void> {
	session.clear();
	await goto('/auth/login');
}
