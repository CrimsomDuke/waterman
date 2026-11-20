/**
 * Client-side mirrors of the backend scientific formulas
 * (`domain/models/researchs/*`). Used with Svelte `$derived` to preview
 * results in forms before submission — the backend always recomputes the
 * authoritative values.
 */

/** Cross-sectional area A = width × height (m²). */
export function sampleSiteSection(width: number, height: number): number {
	return width * height;
}

/** Flow rate Q = A × V (m³/s). */
export function flowRate(section: number, waterSpeed: number): number {
	return section * waterSpeed;
}

/**
 * Turbidity quality classification — exact mirror of
 * `TurbidityAnalysis.QualityStatus()` (NTU brackets).
 */
export function turbidityQualityStatus(ntu: number): string {
	if (ntu < 1.0) return 'Agua muy clara, casi cristalina';
	if (ntu <= 5.0) return 'Agua clara (Ideal para consumo humano)';
	if (ntu <= 10.0) return 'Agua ligeramente turbia';
	if (ntu <= 50.0) return 'Agua turbia (No recomendable consumo directo)';
	return 'Agua muy turbia (No apta para consumo)';
}
