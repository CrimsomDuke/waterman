import type {
	FlowAnalysisResponse,
	TurbidityAnalysisResponse
} from '#lib/dtos/analyses';
import type { FieldResearchResponse, WaterBodyResearchSummary } from '#lib/dtos/fieldresearch';
import type { UserResponse } from '#lib/dtos/users';
import type { WaterBodyResponse } from '#lib/dtos/waterbodies';
import { analysesRepository } from '#lib/repositories/analyses';
import { fieldResearchRepository, type FieldResearchListQuery } from '#lib/repositories/fieldresearch';
import { usersRepository } from '#lib/repositories/users';
import { waterBodiesRepository } from '#lib/repositories/waterbodies';
import { getErrorMessage } from '#lib/utils/wrappers/base_result';
import { locationsStore } from '#lib/services/locations.svelte';

const LIST_PAGE = { pageNumber: 1, pageSize: 500 };

/**
 * Admin-side state for field research scheduling (/admin/schedule).
 * Filters mirror the tracker: Departamento, Water Body, Technician.
 * (Departamento filtering requires resolving community -> water body
 * client-side; the BLS accepts waterBodyId/technicianId directly.)
 */
class ScheduleStore {
	trips = $state<FieldResearchResponse[]>([]);
	technicians = $state<UserResponse[]>([]);
	waterBodies = $state<WaterBodyResponse[]>([]);

	technicianFilter = $state<string>('');
	waterBodyFilter = $state<string>('');
	departamentoFilter = $state<string>('');

	pageNumber = $state(1);
	pageSize = $state(10);
	totalCount = $state(0);

	loading = $state(false);
	error = $state<string | null>(null);

	get pageCount(): number {
		return Math.max(1, Math.ceil(this.totalCount / this.pageSize));
	}

	async load(): Promise<void> {
		this.loading = true;
		this.error = null;
		try {
			const query: FieldResearchListQuery = {
				technicianId: this.technicianFilter || undefined,
				waterBodyId: this.waterBodyFilter || undefined,
				pageNumber: this.pageNumber,
				pageSize: this.pageSize
			};
			const result = await fieldResearchRepository.list(query);
			let trips = result.Data;
			this.totalCount = result.TotalCount;

			// El filtro por departamento es client-side (la salida no lleva geo);
			// sin paginación real en ese caso, se trae una página grande.
			if (this.departamentoFilter) {
				await locationsStore.ensureIndex();
				trips = trips.filter((trip) =>
					trip.water_body_ids.some((waterBodyId) => {
						const waterBody = this.waterBodies.find((wb) => wb.id === waterBodyId);
						return (
							waterBody !== undefined &&
							locationsStore.departmentOfCommunity(waterBody.community_id) === this.departamentoFilter
						);
					})
				);
			}

			this.trips = trips;
		} catch (err) {
			this.error = getErrorMessage(err);
			this.trips = [];
		} finally {
			this.loading = false;
		}
	}

	async goToPage(page: number): Promise<void> {
		if (page < 1 || page > this.pageCount || page === this.pageNumber) return;
		this.pageNumber = page;
		await this.load();
	}

	/** Loads the assignment sources: technicians + water bodies. */
	async loadAssignmentSources(): Promise<void> {
		try {
			this.technicians = (await usersRepository.list({ role: 'TECHNICIAN', ...LIST_PAGE })).Data;
			this.waterBodies = (await waterBodiesRepository.list(LIST_PAGE)).Data;
		} catch (err) {
			this.error = getErrorMessage(err);
		}
	}

	/** Creates a trip. Returns null on success, the error message otherwise. */
	async create(name: string, startDate: string, technicianId: string, description: string): Promise<string | null> {
		try {
			await fieldResearchRepository.create({
				name: name.trim(),
				start_date: new Date(startDate).toISOString(),
				technician_id: technicianId,
				description: description.trim()
			});
			await this.load();
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	/** Updates a trip. Returns null on success, the error message otherwise. */
	async update(
		id: string,
		name: string,
		startDate: string,
		endDate: string | null,
		description: string
	): Promise<string | null> {
		try {
			await fieldResearchRepository.update(id, {
				name: name.trim(),
				start_date: new Date(startDate).toISOString(),
				end_date: endDate ? new Date(endDate).toISOString() : null,
				description: description.trim()
			});
			await this.load();
			return null;
		} catch (err) {
			// Domain lock: trips with recorded analyses cannot be altered.
			return getErrorMessage(err);
		}
	}

	/** Deletes a trip. Returns null on success, the error message otherwise. */
	async remove(id: string): Promise<string | null> {
		try {
			await fieldResearchRepository.remove(id);
			await this.load();
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	/** Assigns a water body to a trip. Returns null on success. */
	async assignWaterBody(trip: FieldResearchResponse, waterBodyId: string): Promise<string | null> {
		try {
			const updated = await fieldResearchRepository.assignWaterBody(trip.id, waterBodyId);
			const index = this.trips.findIndex((t) => t.id === trip.id);
			if (index >= 0) this.trips[index] = updated;
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	// --- Review: samples + article + publish ---

	reviewFlow = $state<FlowAnalysisResponse[]>([]);
	reviewTurbidity = $state<TurbidityAnalysisResponse[]>([]);
	reviewLoading = $state(false);

	/** Loads the technician's recorded samples for the Review modal. */
	async loadReviewSamples(research: WaterBodyResearchSummary): Promise<void> {
		this.reviewLoading = true;
		try {
			const [flow, turbidity] = await Promise.all([
				analysesRepository.listFlow(research.id),
				analysesRepository.listTurbidity(research.id)
			]);
			this.reviewFlow = flow;
			this.reviewTurbidity = turbidity;
		} catch (err) {
			this.error = getErrorMessage(err);
			this.reviewFlow = [];
			this.reviewTurbidity = [];
		} finally {
			this.reviewLoading = false;
		}
	}

	/** Saves the informative article of a WaterBodyResearch. */
	async saveArticle(research: WaterBodyResearchSummary, article: string): Promise<string | null> {
		try {
			await analysesRepository.setInformationArticle(research.id, article);
			this.#patchResearch(research, (r) => ({ ...r, information_article: article }));
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	/** Toggles IsPublished. Returns null on success. */
	async setPublished(research: WaterBodyResearchSummary, published: boolean): Promise<string | null> {
		try {
			if (published) {
				await analysesRepository.publish(research.id);
			} else {
				await analysesRepository.unpublish(research.id);
			}
			this.#patchResearch(research, (r) => ({ ...r, is_published: published }));
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	#patchResearch(
		target: WaterBodyResearchSummary,
		patch: (summary: WaterBodyResearchSummary) => WaterBodyResearchSummary
	): void {
		this.trips = this.trips.map((trip) => ({
			...trip,
			water_body_researches: trip.water_body_researches.map((r) => (r.id === target.id ? patch(r) : r))
		}));
	}
}

export const scheduleStore = new ScheduleStore();
