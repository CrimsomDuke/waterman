import { browser } from '$app/env';
import type { RoleName } from '#lib/dtos/users';

const STORAGE_KEY = 'waterman.session';

/** What we persist in localStorage between visits. */
export interface StoredSession {
	token: string;
	userId: string;
	username: string;
	role: RoleName;
	researcherId: string | null;
	/** JWT `exp` claim, in seconds. */
	exp: number;
}

/**
 * Global reactive session state (Svelte 5 runes).
 * Kept free of any API imports so both `api/client.ts` (interceptor)
 * and `auth.svelte.ts` (login/logout) can use it without cycles.
 */
class SessionStore {
	token = $state<string | null>(null);
	userId = $state<string | null>(null);
	username = $state('');
	role = $state<RoleName | null>(null);
	researcherId = $state<string | null>(null);
	exp = $state(0);

	constructor() {
		if (browser) this.#hydrate();
	}

	get isAuthenticated(): boolean {
		return this.token !== null && this.exp > 0 && this.exp * 1000 > Date.now();
	}

	set(stored: StoredSession): void {
		this.token = stored.token;
		this.userId = stored.userId;
		this.username = stored.username;
		this.role = stored.role;
		this.researcherId = stored.researcherId;
		this.exp = stored.exp;
		this.#persist(stored);
	}

	clear(): void {
		this.token = null;
		this.userId = null;
		this.username = '';
		this.role = null;
		this.researcherId = null;
		this.exp = 0;
		if (browser) localStorage.removeItem(STORAGE_KEY);
	}

	#hydrate(): void {
		const raw = localStorage.getItem(STORAGE_KEY);
		if (!raw) return;

		try {
			const stored = JSON.parse(raw) as StoredSession;
			// Discard expired sessions immediately.
			if (!stored.token || !stored.exp || stored.exp * 1000 <= Date.now()) {
				localStorage.removeItem(STORAGE_KEY);
				return;
			}
			this.token = stored.token;
			this.userId = stored.userId;
			this.username = stored.username;
			this.role = stored.role;
			this.researcherId = stored.researcherId;
			this.exp = stored.exp;
		} catch {
			localStorage.removeItem(STORAGE_KEY);
		}
	}

	#persist(stored: StoredSession): void {
		if (!browser) return;
		localStorage.setItem(STORAGE_KEY, JSON.stringify(stored));
	}
}

export const session = new SessionStore();
