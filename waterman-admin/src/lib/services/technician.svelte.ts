import type {
	FlowAnalysisResponse,
	ResearchMediaListResponse,
	TurbidityAnalysisResponse
} from '#lib/dtos/analyses';
import type { FieldResearchResponse } from '#lib/dtos/fieldresearch';
import { analysesRepository } from '#lib/repositories/analyses';
import { fieldResearchRepository } from '#lib/repositories/fieldresearch';
import { waterBodiesRepository } from '#lib/repositories/waterbodies';
import { getErrorMessage } from '#lib/utils/wrappers/base_result';
import { mediaService } from '#lib/services/media.svelte';

// The BLS scopes GET /field-researches to the logged-in technician
// (JWT researcher_id claim), so the trip list needs no filter.
class TechnicianStore {
	trips = $state<FieldResearchResponse[]>([]);
	waterBodies = $state<Map<string, string>>(new Map());

	loading = $state(false);
	error = $state<string | null>(null);

	flowByResearch = $state<Record<string, FlowAnalysisResponse[]>>({});
	turbidityByResearch = $state<Record<string, TurbidityAnalysisResponse[]>>({});
	samplesLoading = $state<Record<string, boolean>>({});

	evidence = $state<ResearchMediaListResponse | null>(null);
	evidenceLoading = $state(false);
	evidenceUploading = $state(false);
	evidenceError = $state<string | null>(null);

	async loadTrips(): Promise<void> {
		this.loading = true;
		this.error = null;
		try {
			this.trips = (await fieldResearchRepository.list({ pageNumber: 1, pageSize: 500 })).Data;
			await this.#loadWaterBodyNames();
		} catch (err) {
			this.error = getErrorMessage(err);
			this.trips = [];
		} finally {
			this.loading = false;
		}
	}

	async #loadWaterBodyNames(): Promise<void> {
		try {
			const waterBodies = (await waterBodiesRepository.list({ pageNumber: 1, pageSize: 500 })).Data;
			this.waterBodies = new Map(waterBodies.map((waterBody) => [waterBody.id, waterBody.name]));
		} catch {
			// Names fall back to short IDs when the directory cannot be loaded.
		}
	}

	waterBodyName(waterBodyId: string): string {
		return this.waterBodies.get(waterBodyId) ?? waterBodyId.slice(0, 8);
	}

	flowFor(waterBodyResearchId: string): FlowAnalysisResponse[] {
		return this.flowByResearch[waterBodyResearchId] ?? [];
	}

	turbidityFor(waterBodyResearchId: string): TurbidityAnalysisResponse[] {
		return this.turbidityByResearch[waterBodyResearchId] ?? [];
	}

	samplesLoadingFor(waterBodyResearchId: string): boolean {
		return this.samplesLoading[waterBodyResearchId] ?? false;
	}

	async loadSamples(waterBodyResearchId: string): Promise<void> {
		this.samplesLoading = { ...this.samplesLoading, [waterBodyResearchId]: true };
		try {
			const [flow, turbidity] = await Promise.all([
				analysesRepository.listFlow(waterBodyResearchId),
				analysesRepository.listTurbidity(waterBodyResearchId)
			]);
			this.flowByResearch = { ...this.flowByResearch, [waterBodyResearchId]: flow };
			this.turbidityByResearch = { ...this.turbidityByResearch, [waterBodyResearchId]: turbidity };
		} catch (err) {
			this.error = getErrorMessage(err);
		} finally {
			this.samplesLoading = { ...this.samplesLoading, [waterBodyResearchId]: false };
		}
	}

	async #refreshSamples(waterBodyResearchId: string): Promise<void> {
		await this.loadSamples(waterBodyResearchId);
	}

	// --- Flow ---

	async registerFlow(waterBodyResearchId: string, request: Parameters<typeof analysesRepository.registerFlow>[1]): Promise<string | null> {
		try {
			await analysesRepository.registerFlow(waterBodyResearchId, request);
			await this.#refreshSamples(waterBodyResearchId);
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	async updateFlow(waterBodyResearchId: string, analysisId: string, request: Parameters<typeof analysesRepository.updateFlow>[1]): Promise<string | null> {
		try {
			await analysesRepository.updateFlow(analysisId, request);
			await this.#refreshSamples(waterBodyResearchId);
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	async deleteFlow(waterBodyResearchId: string, analysisId: string): Promise<string | null> {
		try {
			await analysesRepository.deleteFlow(analysisId);
			await this.#refreshSamples(waterBodyResearchId);
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	// --- Turbidity ---

	async registerTurbidity(waterBodyResearchId: string, request: Parameters<typeof analysesRepository.registerTurbidity>[1]): Promise<string | null> {
		try {
			await analysesRepository.registerTurbidity(waterBodyResearchId, request);
			await this.#refreshSamples(waterBodyResearchId);
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	async updateTurbidity(waterBodyResearchId: string, analysisId: string, request: Parameters<typeof analysesRepository.updateTurbidity>[1]): Promise<string | null> {
		try {
			await analysesRepository.updateTurbidity(analysisId, request);
			await this.#refreshSamples(waterBodyResearchId);
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	async deleteTurbidity(waterBodyResearchId: string, analysisId: string): Promise<string | null> {
		try {
			await analysesRepository.deleteTurbidity(analysisId);
			await this.#refreshSamples(waterBodyResearchId);
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	// --- Evidence media ---

	async openEvidence(waterBodyResearchId: string): Promise<void> {
		this.evidence = null;
		this.evidenceError = null;
		this.evidenceLoading = true;
		try {
			this.evidence = await analysesRepository.listMedia(waterBodyResearchId);
		} catch (err) {
			this.evidenceError = getErrorMessage(err);
		} finally {
			this.evidenceLoading = false;
		}
	}

	closeEvidence(): void {
		this.evidence = null;
		this.evidenceError = null;
	}

	async uploadEvidence(waterBodyResearchId: string, files: File[]): Promise<void> {
		if (files.length === 0) return;
		this.evidenceUploading = true;
		this.evidenceError = null;
		try {
			await mediaService.uploadAndLink(files, (ids) => analysesRepository.linkMedia(waterBodyResearchId, ids));
			this.evidence = await analysesRepository.listMedia(waterBodyResearchId);
		} catch (err) {
			this.evidenceError = getErrorMessage(err);
		} finally {
			this.evidenceUploading = false;
		}
	}

	async removeEvidence(waterBodyResearchId: string, mediaId: string): Promise<void> {
		this.evidenceError = null;
		try {
			await analysesRepository.unlinkMedia(waterBodyResearchId, mediaId);
			if (this.evidence) {
				this.evidence = {
					...this.evidence,
					media: this.evidence.media.filter((item) => item.id !== mediaId),
					media_ids: this.evidence.media_ids.filter((id) => id !== mediaId)
				};
			}
		} catch (err) {
			this.evidenceError = getErrorMessage(err);
		}
	}
}

export const technicianStore = new TechnicianStore();
