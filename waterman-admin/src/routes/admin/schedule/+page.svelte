<script lang="ts">
	import { onMount } from 'svelte';
	import LoadingRows from '#lib/components/LoadingRows.svelte';
	import Pager from '#lib/components/Pager.svelte';
	import type { FieldResearchResponse, WaterBodyResearchSummary } from '#lib/dtos/fieldresearch';
	import { waterBodyTypeLabel } from '#lib/dtos/waterbodies';
	import { locationsStore } from '#lib/services/locations.svelte';
	import { scheduleStore } from '#lib/services/schedule.svelte';
	import { toast } from '#lib/services/toast.svelte';

	const store = scheduleStore;
	const locations = locationsStore;

	onMount(() => {
		void store.load();
		void store.loadAssignmentSources();
		void locations.loadDepartamentos();
	});

	function resetAndLoad(): void {
		store.pageNumber = 1;
		void store.load();
	}

	function technicianName(researcherId: string): string {
		const technician = store.technicians.find((user) => user.id === researcherId);
		if (!technician) return researcherId.slice(0, 8);
		const fullName = `${technician.first_name} ${technician.last_name}`.trim();
		return fullName || technician.username;
	}

	function waterBodyName(waterBodyId: string): string {
		return store.waterBodies.find((wb) => wb.id === waterBodyId)?.name ?? waterBodyId.slice(0, 8);
	}

	function waterBodyType(waterBodyId: string): string {
		const waterBody = store.waterBodies.find((wb) => wb.id === waterBodyId);
		return waterBody ? waterBodyTypeLabel(waterBody.type) : '';
	}

	function formatDate(value?: string | null): string {
		if (!value) return '—';
		return new Date(value).toLocaleDateString('es-BO');
	}

	// --- Formulario crear/editar ---
	let showForm = $state(false);
	let editing = $state<FieldResearchResponse | null>(null);
	let saving = $state(false);
	let formError = $state<string | null>(null);

	let formName = $state('');
	let formStartDate = $state('');
	let formEndDate = $state('');
	let formDescription = $state('');
	let formTechnicianId = $state('');

	function openCreate(): void {
		editing = null;
		formName = '';
		formStartDate = '';
		formEndDate = '';
		formDescription = '';
		formTechnicianId = '';
		formError = null;
		showForm = true;
	}

	function openEdit(trip: FieldResearchResponse): void {
		editing = trip;
		formName = trip.name;
		formStartDate = trip.start_date.slice(0, 10);
		formEndDate = trip.end_date?.slice(0, 10) ?? '';
		formDescription = trip.description;
		formTechnicianId = trip.researcher_id;
		formError = null;
		showForm = true;
	}

	function closeForm(): void {
		showForm = false;
		editing = null;
	}

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (saving) return;
		if (!formName.trim() || !formStartDate) {
			formError = 'El nombre y la fecha de inicio son obligatorios.';
			return;
		}
		if (!editing && !formTechnicianId) {
			formError = 'Selecciona un técnico para la salida.';
			return;
		}

		saving = true;
		formError = null;
		const error = editing
			? await store.update(editing.id, formName, formStartDate, formEndDate.trim() || null, formDescription)
			: await store.create(formName, formStartDate, formTechnicianId, formDescription);
		saving = false;

		// Un bloqueo de dominio 400 (salida ya muestreada) se muestra aquí.
		if (error) {
			formError = error;
			return;
		}
		toast.success(editing ? 'Salida actualizada.' : 'Salida programada.');
		closeForm();
	}

	// --- Eliminación ---
	let deleting = $state<FieldResearchResponse | null>(null);
	let deleteBusy = $state(false);
	let deleteError = $state<string | null>(null);

	function askDelete(trip: FieldResearchResponse): void {
		deleting = trip;
		deleteError = null;
	}

	async function confirmDelete(): Promise<void> {
		if (!deleting || deleteBusy) return;
		deleteBusy = true;
		const error = await store.remove(deleting.id);
		deleteBusy = false;
		if (error) {
			deleteError = error;
			return;
		}
		toast.success('Salida eliminada.');
		deleting = null;
	}

	// --- Modal de revisión (muestras + artículo + publicación + asignación) ---
	let reviewing = $state<FieldResearchResponse | null>(null);
	let activeResearch = $state<WaterBodyResearchSummary | null>(null);
	let articleDraft = $state('');
	let articleBusy = $state(false);
	let articleError = $state<string | null>(null);
	let assignWaterBodyId = $state('');
	let assignError = $state<string | null>(null);
	let assigning = $state(false);

	function openReview(trip: FieldResearchResponse): void {
		reviewing = trip;
		activeResearch = null;
		articleError = null;
		assignError = null;
		assignWaterBodyId = '';
		store.reviewFlow = [];
		store.reviewTurbidity = [];
	}

	function closeReview(): void {
		reviewing = null;
		activeResearch = null;
	}

	async function selectResearch(research: WaterBodyResearchSummary): Promise<void> {
		activeResearch = research;
		articleDraft = research.information_article;
		articleError = null;
		await store.loadReviewSamples(research);
	}

	async function saveArticle(): Promise<void> {
		if (!activeResearch || articleBusy) return;
		articleBusy = true;
		const error = await store.saveArticle(activeResearch, articleDraft);
		articleBusy = false;
		if (error) {
			articleError = error;
			return;
		}
		articleError = null;
		toast.success('Artículo guardado.');
	}

	async function togglePublish(): Promise<void> {
		if (!activeResearch || articleBusy) return;
		articleBusy = true;
		const error = await store.setPublished(activeResearch, !activeResearch.is_published);
		articleBusy = false;
		if (error) {
			articleError = error;
			return;
		}
		toast.success(activeResearch.is_published ? 'Investigación publicada.' : 'Investigación despublicada.');
	}

	async function assignWaterBody(): Promise<void> {
		if (!reviewing || !assignWaterBodyId || assigning) return;
		assigning = true;
		assignError = await store.assignWaterBody(reviewing, assignWaterBodyId);
		assigning = false;
		if (assignError) return;
		assignWaterBodyId = '';
		toast.success('Cuerpo de agua asignado a la salida.');
	}

	const assignedIds = $derived(new Set(reviewing?.water_body_ids ?? []));
</script>

<div class="p-4">
	<div class="d-flex align-items-center justify-content-between mb-3">
		<h1 class="h3 mb-0">Salidas de Campo</h1>
		<button class="btn btn-primary" onclick={openCreate}>Programar salida</button>
	</div>

	{#if store.error}
		<div class="alert alert-danger" role="alert">{store.error}</div>
	{/if}

	<div class="card shadow-sm mb-3">
		<div class="card-body">
			<div class="row g-2">
				<div class="col-md-4">
					<label class="form-label small" for="filter-departamento">Departamento</label>
					<select
						id="filter-departamento"
						class="form-select"
						value={store.departamentoFilter}
						onchange={(event) => {
							store.departamentoFilter = event.currentTarget.value;
							resetAndLoad();
						}}
					>
						<option value="">Todos los departamentos</option>
						{#each locations.departamentos as departamento (departamento.id)}
							<option value={departamento.id}>{departamento.name}</option>
						{/each}
					</select>
				</div>
				<div class="col-md-4">
					<label class="form-label small" for="filter-waterbody">Cuerpo de agua</label>
					<select
						id="filter-waterbody"
						class="form-select"
						value={store.waterBodyFilter}
						onchange={(event) => {
							store.waterBodyFilter = event.currentTarget.value;
							resetAndLoad();
						}}
					>
						<option value="">Todos los cuerpos de agua</option>
						{#each store.waterBodies as waterBody (waterBody.id)}
							<option value={waterBody.id}>{waterBody.name}</option>
						{/each}
					</select>
				</div>
				<div class="col-md-4">
					<label class="form-label small" for="filter-technician">Técnico</label>
					<select
						id="filter-technician"
						class="form-select"
						value={store.technicianFilter}
						onchange={(event) => {
							store.technicianFilter = event.currentTarget.value;
							resetAndLoad();
						}}
					>
						<option value="">Todos los técnicos</option>
						{#each store.technicians as technician (technician.id)}
							<option value={technician.id}>{technician.username} — {technician.first_name} {technician.last_name}</option>
						{/each}
					</select>
				</div>
			</div>
		</div>
	</div>

	<div class="card shadow-sm">
		<div class="card-body">
			<div class="table-responsive">
				<table class="table table-hover align-middle mb-0">
					<thead class="table-light">
						<tr>
							<th scope="col">Salida</th>
							<th scope="col">Inicio</th>
							<th scope="col">Fin</th>
							<th scope="col">Técnico</th>
							<th scope="col">Cuerpos de agua</th>
							<th scope="col" class="text-end">Acciones</th>
						</tr>
					</thead>
					<tbody>
						{#if store.loading}
							<LoadingRows cols={6} />
						{:else if store.trips.length === 0}
							<tr><td colspan="6" class="text-center text-waterman-muted py-4">No hay salidas de campo programadas.</td></tr>
						{:else}
							{#each store.trips as trip (trip.id)}
								<tr>
									<td>
										<div class="fw-semibold">{trip.name}</div>
										<div class="text-waterman-muted small text-truncate" style="max-width: 22rem;">
											{trip.description || 'Sin descripción'}
										</div>
									</td>
									<td>{formatDate(trip.start_date)}</td>
									<td>{formatDate(trip.end_date)}</td>
									<td>{technicianName(trip.researcher_id)}</td>
									<td><span class="badge text-bg-light border">{trip.water_body_ids.length}</span></td>
									<td class="text-end">
										<button class="btn btn-sm btn-outline-primary me-1" onclick={() => openReview(trip)}>
											Revisar
										</button>
										<button class="btn btn-sm btn-outline-primary me-1" onclick={() => openEdit(trip)}>
											Editar
										</button>
										<button class="btn btn-sm btn-outline-danger" onclick={() => askDelete(trip)}>
											Eliminar
										</button>
									</td>
								</tr>
							{/each}
						{/if}
					</tbody>
				</table>
			</div>

			{#if !store.departamentoFilter}
				<Pager
					page={store.pageNumber}
					pageCount={store.pageCount}
					disabled={store.loading}
					onchange={(page) => void store.goToPage(page)}
				/>
			{/if}
		</div>
	</div>
</div>

{#if showForm}
	<div class="modal fade show d-block" tabindex="-1" role="dialog" aria-modal="true">
		<div class="modal-dialog modal-dialog-centered">
			<div class="modal-content">
				<form onsubmit={save} novalidate>
					<div class="modal-header">
						<h5 class="modal-title">{editing ? `Editar ${editing.name}` : 'Programar salida de campo'}</h5>
						<button type="button" class="btn-close" aria-label="Cerrar" onclick={closeForm}></button>
					</div>
					<div class="modal-body">
						{#if formError}
							<div class="alert alert-danger py-2" role="alert">{formError}</div>
						{/if}

						<div class="mb-3">
							<label class="form-label" for="trip-name">Nombre de la salida</label>
							<input id="trip-name" class="form-control" type="text" bind:value={formName} required maxlength={150} />
						</div>
						<div class="row">
							<div class="col mb-3">
								<label class="form-label" for="trip-start">Fecha de inicio</label>
								<input id="trip-start" class="form-control" type="date" bind:value={formStartDate} required />
							</div>
							<div class="col mb-3">
								<label class="form-label" for="trip-end">Fecha de fin (opcional)</label>
								<input id="trip-end" class="form-control" type="date" bind:value={formEndDate} />
							</div>
						</div>
						{#if !editing}
							<div class="mb-3">
								<label class="form-label" for="trip-technician">Técnico asignado</label>
								<select id="trip-technician" class="form-select" bind:value={formTechnicianId} required>
									<option value="" disabled>Selecciona…</option>
									{#each store.technicians as technician (technician.id)}
										<option value={technician.id}>
											{technician.username} — {technician.first_name} {technician.last_name}
										</option>
									{/each}
								</select>
							</div>
						{/if}
						<div class="mb-0">
							<label class="form-label" for="trip-description">Descripción</label>
							<textarea id="trip-description" class="form-control" rows="3" bind:value={formDescription}></textarea>
						</div>
					</div>
					<div class="modal-footer">
						<button type="button" class="btn btn-outline-secondary" onclick={closeForm}>Cancelar</button>
						<button type="submit" class="btn btn-primary" disabled={saving}>
							{saving ? 'Guardando…' : 'Guardar'}
						</button>
					</div>
				</form>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}

{#if deleting}
	<div class="modal fade show d-block" tabindex="-1" role="dialog" aria-modal="true">
		<div class="modal-dialog modal-dialog-centered modal-sm">
			<div class="modal-content">
				<div class="modal-header">
					<h5 class="modal-title">Eliminar salida</h5>
					<button type="button" class="btn-close" aria-label="Cerrar" onclick={() => (deleting = null)}></button>
				</div>
				<div class="modal-body">
					{#if deleteError}
						<div class="alert alert-danger py-2 mb-2" role="alert">{deleteError}</div>
					{/if}
					<p class="mb-0">
						¿Eliminar <strong>{deleting.name}</strong>? Las salidas con mediciones registradas no se pueden eliminar.
					</p>
				</div>
				<div class="modal-footer">
					<button type="button" class="btn btn-outline-secondary" onclick={() => (deleting = null)}>Cancelar</button>
					<button type="button" class="btn btn-danger" disabled={deleteBusy} onclick={() => void confirmDelete()}>
						{deleteBusy ? 'Eliminando…' : 'Eliminar'}
					</button>
				</div>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}

{#if reviewing}
	<div class="modal fade show d-block" tabindex="-1" role="dialog" aria-modal="true">
		<div class="modal-dialog modal-lg modal-dialog-centered modal-dialog-scrollable">
			<div class="modal-content">
				<div class="modal-header">
					<h5 class="modal-title">Revisar — {reviewing.name}</h5>
					<button type="button" class="btn-close" aria-label="Cerrar" onclick={closeReview}></button>
				</div>
				<div class="modal-body">
					{#if assignError}
						<div class="alert alert-danger py-2" role="alert">{assignError}</div>
					{/if}

					<h6 class="mb-2">Cuerpos de agua asignados</h6>
					{#if reviewing.water_body_researches.length === 0}
						<p class="text-waterman-muted">Aún no hay cuerpos de agua asignados.</p>
					{:else}
						<div class="list-group mb-3">
							{#each reviewing.water_body_researches as research (research.id)}
								<button
									type="button"
									class="list-group-item list-group-item-action d-flex justify-content-between align-items-center"
									class:active={activeResearch?.id === research.id}
									onclick={() => void selectResearch(research)}
								>
									<span>
										{waterBodyName(research.water_body_id)}
										{#if waterBodyType(research.water_body_id)}
											<span class="text-waterman-muted">({waterBodyType(research.water_body_id)})</span>
										{/if}
									</span>
									<span class="badge {research.is_published ? 'text-bg-success' : 'text-bg-light border'}">
										{research.is_published ? 'Publicado' : 'Borrador'}
									</span>
								</button>
							{/each}
						</div>
					{/if}

					{#if activeResearch}
						<div class="border rounded p-3 mb-3">
							<h6 class="mb-2">Muestras registradas — {waterBodyName(activeResearch.water_body_id)}</h6>
							{#if store.reviewLoading}
								<p class="text-waterman-muted small mb-3">Cargando muestras…</p>
							{:else}
								<div class="row g-3 mb-3">
									<div class="col-md-6">
										<span class="small text-uppercase text-waterman-muted">Caudal (m³/s)</span>
										{#if store.reviewFlow.length === 0}
											<p class="text-waterman-muted small mb-0">Sin registros.</p>
										{:else}
											<ul class="list-group list-group-flush small">
												{#each store.reviewFlow as entry (entry.id)}
													<li class="list-group-item px-0">
														<strong>{entry.calculated_flow_q.toFixed(3)}</strong> m³/s
														<span class="text-waterman-muted">
															(A = {entry.sample_site_section.toFixed(2)} m², V = {entry.recorded_water_speed} m/s,
															{new Date(entry.date).toLocaleDateString('es-BO')})
														</span>
													</li>
												{/each}
											</ul>
										{/if}
									</div>
									<div class="col-md-6">
										<span class="small text-uppercase text-waterman-muted">Turbiedad (NTU)</span>
										{#if store.reviewTurbidity.length === 0}
											<p class="text-waterman-muted small mb-0">Sin registros.</p>
										{:else}
											<ul class="list-group list-group-flush small">
												{#each store.reviewTurbidity as entry (entry.id)}
													<li class="list-group-item px-0">
														<strong>{entry.ntu} NTU</strong>
														<span class="text-waterman-muted">— {entry.quality_status}</span>
													</li>
												{/each}
											</ul>
										{/if}
									</div>
								</div>
							{/if}

							<div class="d-flex justify-content-between align-items-center mb-2">
								<h6 class="mb-0">Artículo informativo</h6>
								<div class="form-check form-switch">
									<input
										class="form-check-input"
										type="checkbox"
										role="switch"
										id="publish-switch"
										checked={activeResearch.is_published}
										onchange={() => void togglePublish()}
										disabled={articleBusy}
									/>
									<label class="form-check-label small" for="publish-switch">Publicar</label>
								</div>
							</div>
							{#if articleError}
								<div class="alert alert-danger py-2" role="alert">{articleError}</div>
							{/if}
							<textarea class="form-control mb-2" rows="5" bind:value={articleDraft}
								placeholder="Escribe el artículo informativo para la comunidad…"></textarea>
							<button class="btn btn-sm btn-primary" disabled={articleBusy} onclick={() => void saveArticle()}>
								{articleBusy ? 'Guardando…' : 'Guardar artículo'}
							</button>
						</div>
					{/if}

					<h6 class="mb-2">Asignar cuerpo de agua</h6>
					<div class="input-group">
						<select class="form-select" bind:value={assignWaterBodyId} aria-label="Cuerpo de agua a asignar">
							<option value="" disabled>Selecciona un cuerpo de agua…</option>
							{#each store.waterBodies.filter((wb) => !assignedIds.has(wb.id)) as waterBody (waterBody.id)}
								<option value={waterBody.id}>{waterBody.name} ({waterBodyTypeLabel(waterBody.type)})</option>
							{/each}
						</select>
						<button class="btn btn-primary" disabled={!assignWaterBodyId || assigning} onclick={() => void assignWaterBody()}>
							{assigning ? 'Asignando…' : 'Asignar'}
						</button>
					</div>
				</div>
				<div class="modal-footer">
					<button type="button" class="btn btn-outline-secondary" onclick={closeReview}>Cerrar</button>
				</div>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}
