import type {
	CommunityResponse,
	DepartamentoResponse,
	MunicipioResponse
} from '#lib/dtos/locations';
import { locationsRepository } from '#lib/repositories/locations';
import { getErrorMessage } from '#lib/utils/wrappers/base_result';

const LIST_PAGE = { pageNumber: 1, pageSize: 500 };

/**
 * Reactive state for the cascading location hierarchy.
 * Used by /admin/locations and by any form that needs the
 * Departamento -> Municipio -> Community cascading dropdowns.
 */
class LocationsStore {
	departamentos = $state<DepartamentoResponse[]>([]);
	selectedDepartamento = $state<DepartamentoResponse | null>(null);

	municipios = $state<MunicipioResponse[]>([]);
	selectedMunicipio = $state<MunicipioResponse | null>(null);

	communities = $state<CommunityResponse[]>([]);
	selectedCommunity = $state<CommunityResponse | null>(null);

	loading = $state({ departamentos: false, municipios: false, communities: false });
	error = $state<string | null>(null);

	async loadDepartamentos(): Promise<void> {
		this.loading.departamentos = true;
		try {
			this.departamentos = (await locationsRepository.listDepartamentos(LIST_PAGE)).Data;
		} catch (err) {
			this.error = getErrorMessage(err);
		} finally {
			this.loading.departamentos = false;
		}
	}

	async selectDepartamento(departamento: DepartamentoResponse | null): Promise<void> {
		this.selectedDepartamento = departamento;
		this.selectedMunicipio = null;
		this.selectedCommunity = null;
		this.municipios = [];
		this.communities = [];
		if (departamento) await this.loadMunicipios();
	}

	async loadMunicipios(): Promise<void> {
		if (!this.selectedDepartamento) return;
		this.loading.municipios = true;
		try {
			this.municipios = (
				await locationsRepository.listMunicipios(this.selectedDepartamento.id, LIST_PAGE)
			).Data;
		} catch (err) {
			this.error = getErrorMessage(err);
		} finally {
			this.loading.municipios = false;
		}
	}

	async selectMunicipio(municipio: MunicipioResponse | null): Promise<void> {
		this.selectedMunicipio = municipio;
		this.selectedCommunity = null;
		this.communities = [];
		if (municipio) await this.loadCommunities();
	}

	async loadCommunities(): Promise<void> {
		if (!this.selectedMunicipio) return;
		this.loading.communities = true;
		try {
			this.communities = (
				await locationsRepository.listCommunities(this.selectedMunicipio.id, LIST_PAGE)
			).Data;
		} catch (err) {
			this.error = getErrorMessage(err);
		} finally {
			this.loading.communities = false;
		}
	}

	selectCommunity(community: CommunityResponse | null): void {
		this.selectedCommunity = community;
	}

	/** Creates a Departamento. Returns null on success, the error message otherwise. */
	async createDepartamento(name: string): Promise<string | null> {
		try {
			const created = await locationsRepository.createDepartamento({ name: name.trim() });
			this.departamentos = [...this.departamentos, created].sort((a, b) => a.name.localeCompare(b.name));
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	/** Creates a Municipio linked to the selected Departamento. */
	async createMunicipio(name: string): Promise<string | null> {
		if (!this.selectedDepartamento) return 'Select a Departamento first.';
		try {
			const created = await locationsRepository.createMunicipio({
				departamento_id: this.selectedDepartamento.id,
				name: name.trim()
			});
			this.municipios = [...this.municipios, created].sort((a, b) => a.name.localeCompare(b.name));
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}

	/** Creates a Community linked to the selected Municipio. */
	async createCommunity(name: string): Promise<string | null> {
		if (!this.selectedMunicipio) return 'Select a Municipio first.';
		try {
			const created = await locationsRepository.createCommunity({
				municipio_id: this.selectedMunicipio.id,
				name: name.trim()
			});
			this.communities = [...this.communities, created].sort((a, b) => a.name.localeCompare(b.name));
			return null;
		} catch (err) {
			return getErrorMessage(err);
		}
	}
}

export const locationsStore = new LocationsStore();
