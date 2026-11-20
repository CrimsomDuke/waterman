/** Decoded payload of the Waterman JWT (HS256, claims issued by the BLS). */
export interface JwtClaims {
	user_id?: string;
	role?: string;
	/** Only present for TECHNICIAN users. */
	researcher_id?: string;
	exp?: number;
	iat?: number;
}

/** Decodes a JWT payload without any third-party dependency. */
export function decodeJwt(token: string): JwtClaims | null {
	const parts = token.split('.');
	if (parts.length !== 3) return null;

	try {
		// Base64url -> Base64, then decode as UTF-8.
		const base64 = parts[1].replace(/-/g, '+').replace(/_/g, '/');
		const bytes = atob(base64)
			.split('')
			.map((char) => `%${`00${char.charCodeAt(0).toString(16)}`.slice(-2)}`)
			.join('');
		return JSON.parse(decodeURIComponent(bytes)) as JwtClaims;
	} catch {
		return null;
	}
}
