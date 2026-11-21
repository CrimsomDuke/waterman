import type {
	CommunityResponse,
	DepartamentoResponse,
	MunicipioResponse
} from '#lib/dtos/locations';
import { locationsRepository } from '#lib/repositories/locations';
import { getErrorMessage } from '#lib/utils/wrappers/base_result';

const PAGE_SIZE = 10;

interface CommunityIndexEntry {
	community: string;
	municipioId: string;
	municipio: string;
	departamentoId: string;
	departamento: string;
}

class LocationsStore {
	departamentos = $state<DepartamentoResponse[]>([]);
	selectedDepartamento = $state<DepartamentoResponse | null>(null);

	municipios = $state<MunicipioResponse[]>([]);
	selectedMunicipio = $state<MunicipioResponse | null>(null);

	communities = $state<CommunityResponse[]>([]);
	selectedCommunity = $state<CommunityResponse | null>(null);

	departamentoPage = $state(1);
	departamentoTotal = $state(0);
	municipioPage = $state(1);
	municipioTotal = $state(0);
	comunidadPage = $state(1);
	comunidadTotal = $state(0);

	loading = $state({ departamentos: false, municipios: false, communities: false });
	error = $state<string | null>(null);

	// Índice communityId -> nombres de toda la jerarquía, construido una vez.
	#hierarchyIndex: Map<string, CommunityIndexEntry> | null = null;
	indexLoading = $state(false);

	#pageCount(total: number): number {
		return Math.max(1, Math.ceil(total / PAGE_SIZE));
	}

	get departamentoPageCount(): number {
		return this.#pageCount(this.departamentoTotal);
	}

	get municipioPageCount(): number {
		return this.#pageCount(this.municipioTotal);
	}

	get comunidadPageCount(): number {
		return this.#pageCount(this.comunidadTotal);
	}

	async loadDepartamentos(page = this.departamentoPage): Promise<void> {
		this.loading.departamentos = true;
		try {
			const result = await locationsRepository.listDepartamentos({ pageNumber: page, pageSize: PAGE_SIZE });
			this.departamentos = result.Data;
			this.departamentoTotal = result.TotalCount;
			this.departamentoPage = result.PageNumber;
		} catch (err) {
			this.error = getErrorMessage(err);
		} finally {
			this.loading.departamentos = false;
		}
	}

	/** Carga todos los departamentos para cascadas de formularios (selects). */
	async loadAllDepartamentos(): Promise<void> {
		try {
			this.departamentos = (await locationsRepository.listDepartamentos({ pageNumber: 1, pageSize: 500 })).Data;
		} catch (err) {
			this.error = getErrorMessage(err);
		}
	}

	async goToDepartamentoPage(page: number): Promise<void> {
		if (page === this.departamentoPage) return;
		await this.loadDepartamentos(page);
	}

	async selectDepartamento(departamento: DepartamentoResponse | null, pageSize = PAGE_SIZE): Promise<void> {
		this.selectedDepartamento = departamento;
		this.selectedMunicipio = null;
		this.selectedCommunity = null;
		this.municipios = [];
		this.communities = [];
		this.municipioPage = 1;
		this.comunidadPage = 1;
		if (departamento) await this.loadMunicipios(1, pageSize);
	}

	async loadMunicipios(page = 1, pageSize = PAGE_SIZE): Promise<void> {
		if (!this.selectedDepartamento) return;
		this.loading.municipios = true;
		try {
			const result = await locationsRepository.listMunicipios(this.selectedDepartamento.id, {
				pageNumber: page,
				pageSize
			});
			this.municipios = result.Data;
			this.municipioTotal = result.TotalCount;
			this.municipioPage = result.PageNumber;
		} catch (err) {
			this.error = getErrorMessage(err);
		} finally {
			this.loading.municipios = false;
		}
	}

	async goToMunicipioPage(page: number): Promise<void> {
		if (page === this.municipioPage) return;
		await this.loadMunicipios(page);
	}

	async selectMunicipio(municipio: MunicipioResponse | null, pageSize = PAGE_SIZE): Promise<void> {
		this.selectedMunicipio = municipio;
		this.selectedCommunity = null;
		this.communities = [];
		this.comunidadPage = 1;
		if (municipio) await this.loadCommunities(1, pageSize);
	}

	async loadCommunities(page = 1, pageSize = PAGE_SIZE): Promise<void> {
		if (!this.selectedMunicipio) return;
		this.loading.communities = true;
		try {
			const result = await locationsRepository.listCommunities(this.selectedMunicipio.id, {
				pageNumber: page,
				pageSize
			});
			this.communities = result.Data;
			this.comunidadTotal = result.TotalCount;
			this.comunidadPage = result.PageNumber;
		} catch (err) {
			this.error = getErrorMessage(err);
		} finally {
			this.loading.communities = false;
		}
	}

	async goToComunidadPage(page: number): Promise<void> {
		if (page === this.comunidadPage) return;
		await this.loadCommunities(page);
	}

	selectCommunity(community: CommunityResponse | null): void {
		this.selectedCommunity = community;
	}

	async createDepartamento(name: string): Promise<string | null> {
		try {
			await locationsRepository.createDepartamento({ name: name.trim() });
			await this.loadDepartamentos(1);
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	async createMunicipio(name: string): Promise<string | null> {
		if (!this.selectedDepartamento) return 'Selecciona un departamento primero.';
		try {
			await locationsRepository.createMunicipio({
				departamento_id: this.selectedDepartamento.id,
				name: name.trim()
			});
			await this.loadMunicipios(1);
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	async createCommunity(name: string): Promise<string | null> {
		if (!this.selectedMunicipio) return 'Selecciona un municipio primero.';
		try {
			await locationsRepository.createCommunity({
				municipio_id: this.selectedMunicipio.id,
				name: name.trim()
			});
			await this.loadCommunities(1);
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	/**
	 * Recorre una vez Departamento -> Municipio -> Comunidad y cachea los
	 * nombres. Lo usan la tabla de cuerpos de agua y el filtro de salidas.
	 */
	async ensureIndex(): Promise<void> {
		if (this.#hierarchyIndex || this.indexLoading) return;
		this.indexLoading = true;
		try {
			const index = new Map<string, CommunityIndexEntry>();
			const departamentos = (await locationsRepository.listDepartamentos({ pageNumber: 1, pageSize: 500 })).Data;
			for (const departamento of departamentos) {
				const municipios = (await locationsRepository.listMunicipios(departamento.id, { pageNumber: 1, pageSize: 500 })).Data;
				for (const municipio of municipios) {
					const communities = (await locationsRepository.listCommunities(municipio.id, { pageNumber: 1, pageSize: 500 })).Data;
					for (const community of communities) {
						index.set(community.id, {
							community: community.name,
							municipioId: municipio.id,
							municipio: municipio.name,
							departamentoId: departamento.id,
							departamento: departamento.name
						});
					}
				}
			}
			this.#hierarchyIndex = index;
		} finally {
			this.indexLoading = false;
		}
	}

	/** "Comunidad, Municipio (Departamento)" o null si aún no hay índice. */
	communityLabel(communityId: string): string | null {
		const entry = this.#hierarchyIndex?.get(communityId);
		return entry ? `${entry.community}, ${entry.municipio} (${entry.departamento})` : null;
	}

	departmentOfCommunity(communityId: string): string | null {
		return this.#hierarchyIndex?.get(communityId)?.departamentoId ?? null;
	}

	hierarchyEntry(communityId: string): CommunityIndexEntry | null {
		return this.#hierarchyIndex?.get(communityId) ?? null;
	}
}

export const locationsStore = new LocationsStore();
