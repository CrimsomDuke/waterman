<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import type { FlowAnalysisResponse, TurbidityAnalysisResponse } from '#lib/dtos/analyses';
	import { flowRate, sampleSiteSection, turbidityQualityStatus } from '#lib/services/calculations';
	import { technicianStore } from '#lib/services/technician.svelte';

	const store = technicianStore;

	const tripId = $derived(page.params.id ?? '');
	const trip = $derived(store.trips.find((t) => t.id === tripId) ?? null);

	onMount(() => {
		void store.loadTrips();
	});

	// --- Modal de muestreo (caudal | turbiedad), también para editar ---
	let modalMode = $state<'flow' | 'turbidity' | null>(null);
	let modalResearchId = $state<string | null>(null);
	let editingFlow = $state<FlowAnalysisResponse | null>(null);
	let editingTurbidity = $state<TurbidityAnalysisResponse | null>(null);
	let busy = $state(false);
	let formError = $state<string | null>(null);

	let width = $state('');
	let height = $state('');
	let speed = $state('');
	let ntu = $state('');

	// Vista previa en vivo: refleja las fórmulas del backend antes de guardar.
	const section = $derived.by(() => {
		const w = Number(width);
		const h = Number(height);
		return Number.isFinite(w) && Number.isFinite(h) && w > 0 && h > 0 ? sampleSiteSection(w, h) : null;
	});
	const flow = $derived.by(() => {
		const v = Number(speed);
		return section !== null && Number.isFinite(v) && v > 0 ? flowRate(section, v) : null;
	});
	const quality = $derived.by(() => {
		const raw = String(ntu ?? '').trim();
		const value = Number(raw);
		return raw !== '' && Number.isFinite(value) && value >= 0 ? turbidityQualityStatus(value) : null;
	});

	function openFlow(researchId: string, entry: FlowAnalysisResponse | null = null): void {
		modalMode = 'flow';
		modalResearchId = researchId;
		editingFlow = entry;
		editingTurbidity = null;
		width = entry ? String(entry.width_sample_site) : '';
		height = entry ? String(entry.height_sample_site) : '';
		speed = entry ? String(entry.recorded_water_speed) : '';
		ntu = '';
		formError = null;
	}

	function openTurbidity(researchId: string, entry: TurbidityAnalysisResponse | null = null): void {
		modalMode = 'turbidity';
		modalResearchId = researchId;
		editingTurbidity = entry;
		editingFlow = null;
		ntu = entry ? String(entry.ntu) : '';
		width = '';
		height = '';
		speed = '';
		formError = null;
	}

	function closeModal(): void {
		modalMode = null;
		modalResearchId = null;
		editingFlow = null;
		editingTurbidity = null;
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy || !modalResearchId) return;

		busy = true;
		formError = null;
		let error: string | null = null;

		if (modalMode === 'flow') {
			const w = Number(width);
			const h = Number(height);
			const v = Number(speed);
			if (!(w > 0) || !(h > 0) || !(v > 0)) {
				error = 'El ancho, la altura y la velocidad del agua deben ser números positivos.';
			} else if (editingFlow) {
				error = await store.updateFlow(modalResearchId, editingFlow.id, {
					recorded_water_speed: v,
					width_sample_site: w,
					height_sample_site: h
				});
			} else {
				error = await store.registerFlow(modalResearchId, {
					recorded_water_speed: v,
					width_sample_site: w,
					height_sample_site: h
				});
			}
		} else if (modalMode === 'turbidity') {
			const value = Number(ntu);
			if (!(value >= 0) || String(ntu ?? '').trim() === '') {
				error = 'Ingresa un valor NTU válido.';
			} else if (editingTurbidity) {
				error = await store.updateTurbidity(modalResearchId, editingTurbidity.id, { ntu: value });
			} else {
				error = await store.registerTurbidity(modalResearchId, { ntu: value });
			}
		}

		busy = false;
		if (error) {
			formError = error;
			return;
		}
		closeModal();
	}

	// --- Galería de evidencia ---
	let evidenceFor = $state<string | null>(null);

	function openEvidence(researchId: string): void {
		evidenceFor = researchId;
		void store.openEvidence(researchId);
	}

	function closeEvidence(): void {
		evidenceFor = null;
		store.closeEvidence();
	}

	async function uploadEvidence(event: Event): Promise<void> {
		const input = event.currentTarget as HTMLInputElement;
		const files = Array.from(input.files ?? []);
		input.value = '';
		if (!evidenceFor) return;
		await store.uploadEvidence(evidenceFor, files);
	}

	async function removeEvidence(mediaId: string): Promise<void> {
		if (!evidenceFor) return;
		await store.removeEvidence(evidenceFor, mediaId);
	}

	async function deleteFlowEntry(entry: FlowAnalysisResponse): Promise<void> {
		if (!modalResearchId) return;
		await store.deleteFlow(modalResearchId, entry.id);
	}

	async function deleteTurbidityEntry(entry: TurbidityAnalysisResponse): Promise<void> {
		if (!modalResearchId) return;
		await store.deleteTurbidity(modalResearchId, entry.id);
	}
</script>

<div class="p-4">
	{#if !trip}
		{#if store.loading}
			<p class="text-waterman-muted">Cargando salida…</p>
		{:else}
			<div class="alert alert-warning">Salida no encontrada. <a href="/technician">Volver a mis salidas</a></div>
		{/if}
	{:else}
		<a class="btn btn-sm btn-outline-secondary mb-3" href="/technician">← Mis salidas</a>
		<h1 class="h3 mb-1">{trip.name}</h1>
		<p class="text-waterman-muted">
			{new Date(trip.start_date).toLocaleDateString('es-BO')}
			{trip.end_date ? `→ ${new Date(trip.end_date).toLocaleDateString('es-BO')}` : ''}
			— {trip.description || 'Sin descripción'}
		</p>

		{#if store.error}
			<div class="alert alert-danger" role="alert">{store.error}</div>
		{/if}

		<div class="row g-3">
			{#each trip.water_body_researches as research (research.id)}
				<div class="col-lg-6">
					<div class="card shadow-sm h-100">
						<div class="card-body">
							<div class="d-flex justify-content-between align-items-start mb-3">
								<h2 class="h5 mb-0">{store.waterBodyName(research.water_body_id)}</h2>
								<span class="badge {research.is_published ? 'text-bg-success' : 'text-bg-light border'}">
									{research.is_published ? 'Publicado' : 'Borrador'}
								</span>
							</div>

							<h6 class="small text-uppercase text-waterman-muted">Mediciones de caudal (m³/s)</h6>
							{#if store.samplesLoadingFor(research.id)}
								<p class="text-waterman-muted small">Cargando mediciones…</p>
							{:else if store.flowFor(research.id).length === 0}
								<p class="text-waterman-muted small">Sin registros de caudal.</p>
							{:else}
								<ul class="list-group list-group-flush mb-3">
									{#each store.flowFor(research.id) as entry (entry.id)}
										<li class="list-group-item d-flex justify-content-between align-items-center px-0">
											<span class="small">
												<strong>{entry.calculated_flow_q.toFixed(3)}</strong> m³/s
												<span class="text-waterman-muted">
													(A = {entry.sample_site_section.toFixed(2)} m², V = {entry.recorded_water_speed} m/s)
												</span>
											</span>
											<span class="btn-group btn-group-sm">
												<button class="btn btn-outline-primary" onclick={() => openFlow(research.id, entry)}>Editar</button>
												<button class="btn btn-outline-danger" onclick={() => void deleteFlowEntry(entry)}>Eliminar</button>
											</span>
										</li>
									{/each}
								</ul>
							{/if}

							<h6 class="small text-uppercase text-waterman-muted">Turbiedad (NTU)</h6>
							{#if store.turbidityFor(research.id).length === 0}
								<p class="text-waterman-muted small">Sin registros de turbiedad.</p>
							{:else}
								<ul class="list-group list-group-flush mb-3">
									{#each store.turbidityFor(research.id) as entry (entry.id)}
										<li class="list-group-item d-flex justify-content-between align-items-center px-0">
											<span class="small">
												<strong>{entry.ntu} NTU</strong>
												<span class="text-waterman-muted">— {entry.quality_status}</span>
											</span>
											<span class="btn-group btn-group-sm">
												<button class="btn btn-outline-primary" onclick={() => openTurbidity(research.id, entry)}>Editar</button>
												<button class="btn btn-outline-danger" onclick={() => void deleteTurbidityEntry(entry)}>Eliminar</button>
											</span>
										</li>
									{/each}
								</ul>
							{/if}
						</div>
						<div class="card-footer bg-transparent d-flex gap-2">
							<button
								class="btn btn-sm btn-primary"
								onclick={() => {
									void store.loadSamples(research.id);
									openFlow(research.id);
								}}
							>
								Registrar Caudal
							</button>
							<button
								class="btn btn-sm btn-primary"
								onclick={() => {
									void store.loadSamples(research.id);
									openTurbidity(research.id);
								}}
							>
								Registrar Turbiedad
							</button>
							<button class="btn btn-sm btn-outline-secondary ms-auto" onclick={() => openEvidence(research.id)}>
								Evidencia
							</button>
						</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

{#if modalMode && modalResearchId}
	<div class="modal fade show d-block" tabindex="-1" role="dialog" aria-modal="true">
		<div class="modal-dialog modal-dialog-centered">
			<div class="modal-content">
				<form onsubmit={submit} novalidate>
					<div class="modal-header">
						<h5 class="modal-title">
							{#if modalMode === 'flow'}
								{editingFlow ? 'Editar medición de caudal' : 'Registrar medición de caudal'}
							{:else}
								{editingTurbidity ? 'Editar medición de turbiedad' : 'Registrar medición de turbiedad'}
							{/if}
						</h5>
						<button type="button" class="btn-close" aria-label="Cerrar" onclick={closeModal}></button>
					</div>
					<div class="modal-body">
						{#if formError}
							<div class="alert alert-danger py-2" role="alert">{formError}</div>
						{/if}

						{#if modalMode === 'flow'}
							<div class="row">
								<div class="col-4 mb-3">
									<label class="form-label" for="flow-width">Ancho (m)</label>
									<input id="flow-width" class="form-control" type="number" step="0.01" min="0" bind:value={width} required />
								</div>
								<div class="col-4 mb-3">
									<label class="form-label" for="flow-height">Profundidad (m)</label>
									<input id="flow-height" class="form-control" type="number" step="0.01" min="0" bind:value={height} required />
								</div>
								<div class="col-4 mb-3">
									<label class="form-label" for="flow-speed">Velocidad (m/s)</label>
									<input id="flow-speed" class="form-control" type="number" step="0.01" min="0" bind:value={speed} required />
								</div>
							</div>
							<div class="alert alert-light border mb-0" role="status">
								<div class="small text-waterman-muted">Vista previa</div>
								<div>
									Área A = <strong>{section === null ? '—' : `${section.toFixed(3)} m²`}</strong>
									<span class="text-waterman-muted"> (ancho × profundidad)</span>
								</div>
								<div>
									Caudal Q = <strong>{flow === null ? '—' : `${flow.toFixed(3)} m³/s`}</strong>
									<span class="text-waterman-muted"> (A × V)</span>
								</div>
							</div>
						{:else}
							<div class="mb-3">
								<label class="form-label" for="turbidity-ntu">Valor NTU</label>
								<input id="turbidity-ntu" class="form-control" type="number" step="0.01" min="0" bind:value={ntu} required />
							</div>
							<div class="alert alert-light border mb-0" role="status">
								<div class="small text-waterman-muted">Vista previa</div>
								{#if quality}
									Calidad del agua: <strong>{quality}</strong>
								{:else}
									Calidad del agua: <span class="text-waterman-muted">—</span>
								{/if}
							</div>
						{/if}
					</div>
					<div class="modal-footer">
						<button type="button" class="btn btn-outline-secondary" onclick={closeModal}>Cancelar</button>
						<button type="submit" class="btn btn-primary" disabled={busy}>
							{busy ? 'Guardando…' : editingFlow || editingTurbidity ? 'Guardar cambios' : 'Registrar'}
						</button>
					</div>
				</form>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}

{#if evidenceFor}
	<div class="modal fade show d-block" tabindex="-1" role="dialog" aria-modal="true">
		<div class="modal-dialog modal-lg modal-dialog-centered modal-dialog-scrollable">
			<div class="modal-content">
				<div class="modal-header">
					<h5 class="modal-title">Evidencia de campo</h5>
					<button type="button" class="btn-close" aria-label="Cerrar" onclick={closeEvidence}></button>
				</div>
				<div class="modal-body">
					{#if store.evidenceError}
						<div class="alert alert-danger py-2" role="alert">{store.evidenceError}</div>
					{/if}

					<input
						class="form-control mb-3"
						type="file"
						accept="image/*,video/*"
						multiple
						onchange={uploadEvidence}
						disabled={store.evidenceUploading}
					/>

					{#if store.evidenceLoading}
						<p class="text-waterman-muted">Cargando evidencia…</p>
					{:else if !store.evidence || store.evidence.media.length === 0}
						<p class="text-waterman-muted mb-0">Aún no hay evidencia adjunta.</p>
					{:else}
						<div class="row g-2">
							{#each store.evidence.media as item (item.id)}
								<div class="col-4 col-md-3">
									<div class="position-relative border rounded overflow-hidden">
										<img src={item.url} alt="Evidencia {item.id}" class="w-100" style="height: 120px; object-fit: cover;" />
										<button
											type="button"
											class="btn btn-sm btn-danger position-absolute top-0 end-0 m-1"
											aria-label="Quitar evidencia"
											onclick={() => void removeEvidence(item.id)}
										>
											×
										</button>
									</div>
								</div>
							{/each}
						</div>
					{/if}
				</div>
				<div class="modal-footer">
					<button type="button" class="btn btn-outline-secondary" onclick={closeEvidence}>Cerrar</button>
				</div>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}
