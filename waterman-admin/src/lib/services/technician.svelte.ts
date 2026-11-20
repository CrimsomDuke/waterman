import type {
	CreateFlowAnalysisRequest,
	CreateTurbidityAnalysisRequest,
	FlowAnalysisResponse,
	ResearchMediaListResponse,
	TurbidityAnalysisResponse,
	UpdateFlowAnalysisRequest,
	UpdateTurbidityAnalysisRequest
} from '#lib/dtos/analyses';
import type { FieldResearchResponse } from '#lib/dtos/fieldresearch';
import { analysesRepository } from '#lib/repositories/analyses';
import { fieldResearchRepository } from '#lib/repositories/fieldresearch';
import { waterBodiesRepository } from '#lib/repositories/waterbodies';
import { getErrorMessage } from '#lib/utils/wrappers/base_result';
import { mediaService } from '#lib/services/media.svelte';

/**
 * Technician-side state for field sampling (/technician).
 *
 * The BLS scopes `GET /field-researches` to the logged-in technician
 * (JWT `researcher_id` claim), so no filter is needed here.
 *
 * Backend note: there is no endpoint to LIST analyses of a sampling site,
 * so records created in this session are tracked locally and can be
 * edited/deleted by ID; they disappear on reload.
 */
class TechnicianStore {
	trips = $state<FieldResearchResponse[]>([]);
	waterBodies = $state<Map<string, string>>(new Map());

	loading = $state(false);
	error = $state<string | null>(null);

	// Session-scoped sampling records, per water body research.
	flowEntries = $state<FlowAnalysisResponse[]>([]);
	turbidityEntries = $state<TurbidityAnalysisResponse[]>([]);

	// Evidence gallery state.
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
			// Names stay as short IDs when the directory cannot be loaded.
		}
	}

	waterBodyName(waterBodyId: string): string {
		return this.waterBodies.get(waterBodyId) ?? waterBodyId.slice(0, 8);
	}

	flowFor(waterBodyResearchId: string): FlowAnalysisResponse[] {
		return this.flowEntries.filter((entry) => entry.water_body_research_id === waterBodyResearchId);
	}

	turbidityFor(waterBodyResearchId: string): TurbidityAnalysisResponse[] {
		return this.turbidityEntries.filter((entry) => entry.water_body_research_id === waterBodyResearchId);
	}

	// --- Flow analyses ---

	async registerFlow(waterBodyResearchId: string, request: CreateFlowAnalysisRequest): Promise<string | null> {
		try {
			const created = await analysesRepository.registerFlow(waterBodyResearchId, request);
			this.flowEntries = [...this.flowEntries, created];
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	async updateFlow(analysisId: string, request: UpdateFlowAnalysisRequest): Promise<string | null> {
		try {
			const updated = await analysesRepository.updateFlow(analysisId, request);
			this.flowEntries = this.flowEntries.map((entry) => (entry.id === analysisId ? updated : entry));
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	async deleteFlow(analysisId: string): Promise<string | null> {
		try {
			await analysesRepository.deleteFlow(analysisId);
			this.flowEntries = this.flowEntries.filter((entry) => entry.id !== analysisId);
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	// --- Turbidity analyses ---

	async registerTurbidity(waterBodyResearchId: string, request: CreateTurbidityAnalysisRequest): Promise<string | null> {
		try {
			const created = await analysesRepository.registerTurbidity(waterBodyResearchId, request);
			this.turbidityEntries = [...this.turbidityEntries, created];
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	async updateTurbidity(analysisId: string, request: UpdateTurbidityAnalysisRequest): Promise<string | null> {
		try {
			const updated = await analysesRepository.updateTurbidity(analysisId, request);
			this.turbidityEntries = this.turbidityEntries.map((entry) => (entry.id === analysisId ? updated : entry));
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	async deleteTurbidity(analysisId: string): Promise<string | null> {
		try {
			await analysesRepository.deleteTurbidity(analysisId);
			this.turbidityEntries = this.turbidityEntries.filter((entry) => entry.id !== analysisId);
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

	/** Uploads field evidence and attaches it to the sampling site. */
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
