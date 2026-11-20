import { defineEnvVars } from '@sveltejs/kit/env';

/**
 * Explicitly declared public environment variables (Kit 3 style).
 * They become available, fully typed, via `import { env } from '$app/env/public'`.
 *
 * Empty values mean "same-origin": in dev the Vite dev server proxies
 * /api/v1 to the backends (see vite.config.ts); in production Nginx does it.
 */
export const variables = defineEnvVars({
	PUBLIC_WATERMAN_API_URL: {
		public: true,
		description: 'Base URL of the Waterman BLS (empty = same-origin)',
		schema: (value) => value ?? ''
	},
	PUBLIC_MGS_API_URL: {
		public: true,
		description: 'Base URL of the Media Gateway Service (empty = same-origin)',
		schema: (value) => value ?? ''
	}
});
