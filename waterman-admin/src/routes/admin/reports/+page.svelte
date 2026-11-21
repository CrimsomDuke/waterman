<script lang="ts">
	import { onMount } from 'svelte';
	import type { PublicWaterBodySummary } from '#lib/dtos/public';
	import { waterBodyTypeLabel } from '#lib/dtos/waterbodies';
	import { publicRepository } from '#lib/repositories/public';
	import { locationsStore } from '#lib/services/locations.svelte';
	import { getErrorMessage } from '#lib/utils/wrappers/base_result';

	const locations = locationsStore;

	let summaries = $state<PublicWaterBodySummary[]>([]);
	let loading = $state(false);
	let error = $state<string | null>(null);

	onMount(() => {
		void locations.loadAllDepartamentos();
		void load();
	});

	async function load(): Promise<void> {
		loading = true;
		error = null;
		try {
			summaries = await publicRepository.listWaterBodies();
		} catch (err) {
			error = getErrorMessage(err);
			summaries = [];
		} finally {
			loading = false;
		}
	}

	const report = $derived(
		locations.selectedCommunity
			? summaries.filter((summary) => summary.community_id === locations.selectedCommunity?.id)
			: []
	);

	const sampledCount = $derived(report.filter((summary) => summary.published_research_count > 0).length);

	function statusBadge(qualityStatus: string): string {
		const value = qualityStatus.toLowerCase();
		if (value.includes('muy clara')) return 'badge text-bg-success';
		if (value.includes('clara')) return 'badge text-bg-info';
		if (value.includes('ligeramente')) return 'badge text-bg-warning text-dark';
		return 'badge text-bg-danger';
	}
</script>

<div class="p-4">
	<h1 class="h3 mb-1">Reporte de Análisis por Comunidad</h1>
	<p class="text-waterman-muted mb-3">
		Selecciona departamento, municipio y comunidad para resumir sus cuerpos de agua y su estado de muestreo.
	</p>

	{#if error}
		<div class="alert alert-danger" role="alert">{error}</div>
	{/if}

	<div class="card shadow-sm mb-3">
		<div class="card-body">
			<div class="row g-2">
				<div class="col-md-4">
					<label class="form-label small" for="report-departamento">Departamento</label>
					<select
						id="report-departamento"
						class="form-select"
						value={locations.selectedDepartamento?.id ?? ''}
						onchange={(event) => {
							const selected = locations.departamentos.find((d) => d.id === event.currentTarget.value);
							void locations.selectDepartamento(selected ?? null);
						}}
					>
						<option value="" disabled>Selecciona…</option>
						{#each locations.departamentos as departamento (departamento.id)}
							<option value={departamento.id}>{departamento.name}</option>
						{/each}
					</select>
				</div>
				<div class="col-md-4">
					<label class="form-label small" for="report-municipio">Municipio</label>
					<select
						id="report-municipio"
						class="form-select"
						disabled={!locations.selectedDepartamento}
						value={locations.selectedMunicipio?.id ?? ''}
						onchange={(event) => {
							const selected = locations.municipios.find((m) => m.id === event.currentTarget.value);
							void locations.selectMunicipio(selected ?? null);
						}}
					>
						<option value="" disabled>Selecciona…</option>
						{#each locations.municipios as municipio (municipio.id)}
							<option value={municipio.id}>{municipio.name}</option>
						{/each}
					</select>
				</div>
				<div class="col-md-4">
					<label class="form-label small" for="report-community">Comunidad</label>
					<select
						id="report-community"
						class="form-select"
						disabled={!locations.selectedMunicipio}
						value={locations.selectedCommunity?.id ?? ''}
						onchange={(event) => {
							const selected = locations.communities.find((c) => c.id === event.currentTarget.value);
							locations.selectCommunity(selected ?? null);
						}}
					>
						<option value="" disabled>Selecciona…</option>
						{#each locations.communities as community (community.id)}
							<option value={community.id}>{community.name}</option>
						{/each}
					</select>
				</div>
			</div>
		</div>
	</div>

	{#if !locations.selectedCommunity}
		<div class="alert alert-info mb-0">Selecciona una comunidad para generar el reporte.</div>
	{:else if loading}
		<p class="text-waterman-muted">Cargando reporte…</p>
	{:else}
		<div class="d-flex gap-3 mb-3">
			<div class="card text-center flex-grow-1">
				<div class="card-body py-3">
					<div class="h3 mb-0">{report.length}</div>
					<div class="text-waterman-muted small">Cuerpos de agua</div>
				</div>
			</div>
			<div class="card text-center flex-grow-1">
				<div class="card-body py-3">
					<div class="h3 mb-0">{sampledCount}</div>
					<div class="text-waterman-muted small">Con investigación publicada</div>
				</div>
			</div>
		</div>

		<div class="card shadow-sm">
			<div class="card-body">
				<div class="table-responsive">
					<table class="table table-hover align-middle mb-0">
						<thead class="table-light">
							<tr>
								<th scope="col">Cuerpo de agua</th>
								<th scope="col">Categoría</th>
								<th scope="col">Estado del agua</th>
								<th scope="col">Última NTU</th>
								<th scope="col">Última muestra</th>
								<th scope="col">Investigaciones publicadas</th>
							</tr>
						</thead>
						<tbody>
							{#if report.length === 0}
								<tr><td colspan="6" class="text-center text-waterman-muted py-4">No hay cuerpos de agua en esta comunidad.</td></tr>
							{:else}
								{#each report as summary (summary.id)}
									<tr>
										<td class="fw-semibold">{summary.name}</td>
										<td>{waterBodyTypeLabel(summary.type)}</td>
										<td><span class={statusBadge(summary.quality_status)}>{summary.quality_status}</span></td>
										<td>{summary.latest_ntu ?? '—'}</td>
										<td>{summary.latest_sample_date ? new Date(summary.latest_sample_date).toLocaleDateString('es-BO') : '—'}</td>
										<td><span class="badge text-bg-light border">{summary.published_research_count}</span></td>
									</tr>
								{/each}
							{/if}
						</tbody>
					</table>
				</div>
			</div>
		</div>
	{/if}
</div>
