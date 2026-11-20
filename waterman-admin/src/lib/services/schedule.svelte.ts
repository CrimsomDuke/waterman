import type { FieldResearchResponse, WaterBodyResearchSummary } from '#lib/dtos/fieldresearch';
import type { UserResponse } from '#lib/dtos/users';
import type { WaterBodyResponse } from '#lib/dtos/waterbodies';
import { analysesRepository } from '#lib/repositories/analyses';
import { fieldResearchRepository, type FieldResearchListQuery } from '#lib/repositories/fieldresearch';
import { locationsRepository } from '#lib/repositories/locations';
import { usersRepository } from '#lib/repositories/users';
import { waterBodiesRepository } from '#lib/repositories/waterbodies';
import { getErrorMessage } from '#lib/utils/wrappers/base_result';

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

	/** communityId -> departamentoId, built once for the Departamento filter. */
	#communityDepartamentos: Map<string, string> | null = null;

	loading = $state(false);
	error = $state<string | null>(null);

	async load(): Promise<void> {
		this.loading = true;
		this.error = null;
		try {
			const query: FieldResearchListQuery = {
				technicianId: this.technicianFilter || undefined,
				waterBodyId: this.waterBodyFilter || undefined,
				...LIST_PAGE
			};
			let trips = (await fieldResearchRepository.list(query)).Data;

			// Departamento filter: trips carry water body IDs only, so we
			// keep trips whose water bodies map into that departamento.
			if (this.departamentoFilter) {
				const index = await this.#resolveCommunityDepartamentos();
				trips = trips.filter((trip) =>
					trip.water_body_ids.some((waterBodyId) => {
						const waterBody = this.waterBodies.find((wb) => wb.id === waterBodyId);
						return waterBody !== undefined && index.get(waterBody.community_id) === this.departamentoFilter;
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

	/** Walks Departamentos -> Municipios -> Communities once, caching the map. */
	async #resolveCommunityDepartamentos(): Promise<Map<string, string>> {
		if (this.#communityDepartamentos) return this.#communityDepartamentos;

		const map = new Map<string, string>();
		const departamentos = (await locationsRepository.listDepartamentos(LIST_PAGE)).Data;
		for (const departamento of departamentos) {
			const municipios = (await locationsRepository.listMunicipios(departamento.id, LIST_PAGE)).Data;
			for (const municipio of municipios) {
				const communities = (await locationsRepository.listCommunities(municipio.id, LIST_PAGE)).Data;
				for (const community of communities) {
					map.set(community.id, departamento.id);
				}
			}
		}
		this.#communityDepartamentos = map;
		return map;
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

	// --- Review: article + publish (Admin-only endpoints) ---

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
