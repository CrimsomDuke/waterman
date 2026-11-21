<script lang="ts">
	import { onMount } from 'svelte';
	import LoadingRows from '#lib/components/LoadingRows.svelte';
	import MapPicker from '#lib/components/MapPicker.svelte';
	import Pager from '#lib/components/Pager.svelte';
	import {
		WATER_BODY_TYPES,
		WATER_BODY_TYPE_LABELS,
		waterBodyTypeLabel,
		type WaterBodyResponse,
		type WaterBodyType
	} from '#lib/dtos/waterbodies';
	import { locationsStore } from '#lib/services/locations.svelte';
	import { toast } from '#lib/services/toast.svelte';
	import { waterBodiesStore } from '#lib/services/waterbodies.svelte';

	const store = waterBodiesStore;
	const locations = locationsStore;

	onMount(() => {
		void store.load();
		void locations.loadDepartamentos();
		void locations.ensureIndex();
	});

	function locationLabel(waterBody: WaterBodyResponse): string {
		return locations.communityLabel(waterBody.community_id) ?? '…';
	}

	function search(event: Event): void {
		void store.search((event.currentTarget as HTMLInputElement).value);
	}

	function typeBadge(type: WaterBodyType): string {
		const classes: Record<WaterBodyType, string> = {
			RIVER: 'text-bg-primary',
			STREAM: 'text-bg-info',
			LAKE: 'text-bg-secondary',
			WETLAND: 'text-bg-success'
		};
		return `badge ${classes[type]}`;
	}

	// --- Formulario crear/editar ---
	let showForm = $state(false);
	let editing = $state<WaterBodyResponse | null>(null);
	let saving = $state(false);
	let formError = $state<string | null>(null);

	let formName = $state('');
	let formType = $state<WaterBodyType>('RIVER');
	let formWidth = $state('');
	let formHeight = $state('');
	let formLat = $state(-16.5);
	let formLong = $state(-68.15);

	function openCreate(): void {
		editing = null;
		formName = '';
		formType = 'RIVER';
		formWidth = '';
		formHeight = '';
		formLat = -16.5;
		formLong = -68.15;
		formError = null;
		void locations.selectDepartamento(null);
		showForm = true;
	}

	async function openEdit(waterBody: WaterBodyResponse): Promise<void> {
		editing = waterBody;
		formName = waterBody.name;
		formType = waterBody.type;
		formWidth = waterBody.width?.toString() ?? '';
		formHeight = waterBody.height?.toString() ?? '';
		formLat = waterBody.lat;
		formLong = waterBody.long;
		formError = null;
		await resolveCascade(waterBody.community_id);
		showForm = true;
	}

	// Recorre el índice de ubicaciones para preseleccionar la cascada.
	async function resolveCascade(communityId: string): Promise<void> {
		await Promise.all([locations.loadAllDepartamentos(), locations.ensureIndex()]);
		const entry = locations.hierarchyEntry(communityId);
		if (!entry) return;

		const departamento = locations.departamentos.find((d) => d.id === entry.departamentoId);
		if (!departamento) return;
		await locations.selectDepartamento(departamento, 500);

		const municipio = locations.municipios.find((m) => m.id === entry.municipioId);
		if (!municipio) return;
		await locations.selectMunicipio(municipio, 500);

		locations.selectCommunity(locations.communities.find((c) => c.id === communityId) ?? null);
	}

	function closeForm(): void {
		showForm = false;
		editing = null;
	}

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (saving) return;
		if (!locations.selectedCommunity) {
			formError = 'Selecciona departamento, municipio y comunidad.';
			return;
		}

		const width = formWidth.trim() === '' ? null : Number(formWidth);
		const height = formHeight.trim() === '' ? null : Number(formHeight);
		if (width !== null && (Number.isNaN(width) || width <= 0)) {
			formError = 'El ancho debe ser un número positivo.';
			return;
		}
		if (height !== null && (Number.isNaN(height) || height <= 0)) {
			formError = 'La altura debe ser un número positivo.';
			return;
		}

		saving = true;
		formError = null;
		const error = editing
			? await store.update(editing.id, {
					name: formName.trim(),
					type: formType,
					lat: formLat,
					long: formLong,
					community_id: locations.selectedCommunity.id,
					width,
					height
				})
			: await store.create({
					community_id: locations.selectedCommunity.id,
					name: formName.trim(),
					type: formType,
					lat: formLat,
					long: formLong,
					width,
					height
				});
		saving = false;
		if (error) {
			formError = error;
			return;
		}
		toast.success(editing ? 'Cuerpo de agua actualizado.' : 'Cuerpo de agua creado.');
		closeForm();
	}

	// --- Eliminación ---
	let deleting = $state<WaterBodyResponse | null>(null);
	let deleteBusy = $state(false);
	let deleteError = $state<string | null>(null);

	function askDelete(waterBody: WaterBodyResponse): void {
		deleting = waterBody;
		deleteError = null;
	}

	function cancelDelete(): void {
		deleting = null;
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
		toast.success('Cuerpo de agua eliminado.');
		deleting = null;
	}

	// --- Galería multimedia ---
	let galleryFor = $state<WaterBodyResponse | null>(null);

	function openGallery(waterBody: WaterBodyResponse): void {
		galleryFor = waterBody;
		void store.openGallery(waterBody);
	}

	function closeGallery(): void {
		galleryFor = null;
		store.closeGallery();
	}

	async function uploadFiles(event: Event): Promise<void> {
		const input = event.currentTarget as HTMLInputElement;
		const files = Array.from(input.files ?? []);
		input.value = '';
		if (!galleryFor) return;
		await store.uploadToGallery(galleryFor, files);
		if (!store.galleryError) toast.success('Multimedia subida y vinculada.');
	}
</script>

<div class="p-4">
	<div class="d-flex align-items-center justify-content-between mb-3">
		<h1 class="h3 mb-0">Cuerpos de Agua</h1>
		<button class="btn btn-primary" onclick={openCreate}>Crear cuerpo de agua</button>
	</div>

	{#if store.error}
		<div class="alert alert-danger" role="alert">{store.error}</div>
	{/if}

	<div class="card shadow-sm">
		<div class="card-body">
			<input
				class="form-control mb-3"
				type="search"
				placeholder="Buscar cuerpo de agua…"
				value={store.searchTerm}
				oninput={search}
				aria-label="Buscar cuerpos de agua"
			/>

			<div class="table-responsive">
				<table class="table table-hover align-middle mb-0">
					<thead class="table-light">
						<tr>
							<th scope="col">Nombre</th>
							<th scope="col">Categoría</th>
							<th scope="col">Ubicación</th>
							<th scope="col">Coordenadas</th>
							<th scope="col">Dimensiones (m)</th>
							<th scope="col" class="text-end">Acciones</th>
						</tr>
					</thead>
					<tbody>
						{#if store.loading}
							<LoadingRows cols={6} />
						{:else if store.waterBodies.length === 0}
							<tr><td colspan="6" class="text-center text-waterman-muted py-4">Aún no hay cuerpos de agua.</td></tr>
						{:else}
							{#each store.waterBodies as waterBody (waterBody.id)}
								<tr>
									<td class="fw-semibold">{waterBody.name}</td>
									<td><span class={typeBadge(waterBody.type)}>{waterBodyTypeLabel(waterBody.type)}</span></td>
									<td class="small">{locationLabel(waterBody)}</td>
									<td class="font-monospace small">
										{waterBody.lat.toFixed(5)}, {waterBody.long.toFixed(5)}
									</td>
									<td>
										{waterBody.width ?? '—'} × {waterBody.height ?? '—'}
									</td>
									<td class="text-end">
										<button class="btn btn-sm btn-outline-primary me-1" onclick={() => openGallery(waterBody)}>
											Multimedia
										</button>
										<button class="btn btn-sm btn-outline-primary me-1" onclick={() => void openEdit(waterBody)}>
											Editar
										</button>
										<button class="btn btn-sm btn-outline-danger" onclick={() => askDelete(waterBody)}>
											Eliminar
										</button>
									</td>
								</tr>
							{/each}
						{/if}
					</tbody>
				</table>
			</div>

			<Pager page={store.pageNumber} pageCount={store.pageCount} disabled={store.loading} onchange={(page) => void store.goToPage(page)} />
		</div>
	</div>
</div>

{#if showForm}
	<div class="modal fade show d-block" tabindex="-1" role="dialog" aria-modal="true">
		<div class="modal-dialog modal-lg modal-dialog-centered modal-dialog-scrollable">
			<div class="modal-content">
				<form onsubmit={save} novalidate>
					<div class="modal-header">
						<h5 class="modal-title">{editing ? `Editar ${editing.name}` : 'Crear cuerpo de agua'}</h5>
						<button type="button" class="btn-close" aria-label="Cerrar" onclick={closeForm}></button>
					</div>
					<div class="modal-body">
						{#if formError}
							<div class="alert alert-danger py-2" role="alert">{formError}</div>
						{/if}

						<div class="row g-3">
							<div class="col-md-4">
								<label class="form-label" for="wb-name">Nombre</label>
								<input id="wb-name" class="form-control" type="text" bind:value={formName} required maxlength={150} />
							</div>
							<div class="col-md-4">
								<label class="form-label" for="wb-type">Categoría</label>
								<select id="wb-type" class="form-select" bind:value={formType}>
									{#each WATER_BODY_TYPES as type (type)}
										<option value={type}>{WATER_BODY_TYPE_LABELS[type]}</option>
									{/each}
								</select>
							</div>
							<div class="col-md-2">
								<label class="form-label" for="wb-width">Ancho (m)</label>
								<input id="wb-width" class="form-control" type="number" step="0.01" min="0" bind:value={formWidth} />
							</div>
							<div class="col-md-2">
								<label class="form-label" for="wb-height">Profundidad (m)</label>
								<input id="wb-height" class="form-control" type="number" step="0.01" min="0" bind:value={formHeight} />
							</div>

							<div class="col-md-4">
								<label class="form-label" for="wb-departamento">Departamento</label>
								<select
									id="wb-departamento"
									class="form-select"
									onchange={(event) => {
										const selected = locations.departamentos.find((d) => d.id === event.currentTarget.value);
										void locations.selectDepartamento(selected ?? null);
									}}
									value={locations.selectedDepartamento?.id ?? ''}
								>
									<option value="" disabled>Selecciona…</option>
									{#each locations.departamentos as departamento (departamento.id)}
										<option value={departamento.id}>{departamento.name}</option>
									{/each}
								</select>
							</div>
							<div class="col-md-4">
								<label class="form-label" for="wb-municipio">Municipio</label>
								<select
									id="wb-municipio"
									class="form-select"
									disabled={!locations.selectedDepartamento}
									onchange={(event) => {
										const selected = locations.municipios.find((m) => m.id === event.currentTarget.value);
										void locations.selectMunicipio(selected ?? null);
									}}
									value={locations.selectedMunicipio?.id ?? ''}
								>
									<option value="" disabled>Selecciona…</option>
									{#each locations.municipios as municipio (municipio.id)}
										<option value={municipio.id}>{municipio.name}</option>
									{/each}
								</select>
							</div>
							<div class="col-md-4">
								<label class="form-label" for="wb-community">Comunidad</label>
								<select
									id="wb-community"
									class="form-select"
									disabled={!locations.selectedMunicipio}
									onchange={(event) => {
										const selected = locations.communities.find((c) => c.id === event.currentTarget.value);
										locations.selectCommunity(selected ?? null);
									}}
									value={locations.selectedCommunity?.id ?? ''}
								>
									<option value="" disabled>Selecciona…</option>
									{#each locations.communities as community (community.id)}
										<option value={community.id}>{community.name}</option>
									{/each}
								</select>
							</div>

							<div class="col-12">
								<MapPicker bind:lat={formLat} bind:long={formLong} />
							</div>
							<div class="col-12">
								<span class="text-waterman-muted small font-monospace">
									Lat: {formLat.toFixed(6)} — Long: {formLong.toFixed(6)}
								</span>
							</div>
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
					<h5 class="modal-title">Eliminar cuerpo de agua</h5>
					<button type="button" class="btn-close" aria-label="Cerrar" onclick={cancelDelete}></button>
				</div>
				<div class="modal-body">
					{#if deleteError}
						<div class="alert alert-danger py-2 mb-2" role="alert">{deleteError}</div>
					{/if}
					<p class="mb-0">
						¿Eliminar <strong>{deleting.name}</strong>? Esta acción no se puede deshacer.
					</p>
				</div>
				<div class="modal-footer">
					<button type="button" class="btn btn-outline-secondary" onclick={cancelDelete}>Cancelar</button>
					<button type="button" class="btn btn-danger" disabled={deleteBusy} onclick={() => void confirmDelete()}>
						{deleteBusy ? 'Eliminando…' : 'Eliminar'}
					</button>
				</div>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}

{#if galleryFor}
	<div class="modal fade show d-block" tabindex="-1" role="dialog" aria-modal="true">
		<div class="modal-dialog modal-lg modal-dialog-centered modal-dialog-scrollable">
			<div class="modal-content">
				<div class="modal-header">
					<h5 class="modal-title">Galería multimedia — {galleryFor.name}</h5>
					<button type="button" class="btn-close" aria-label="Cerrar" onclick={closeGallery}></button>
				</div>
				<div class="modal-body">
					{#if store.galleryError}
						<div class="alert alert-danger py-2" role="alert">{store.galleryError}</div>
					{/if}

					<div class="input-group mb-3">
						<input
							class="form-control"
							type="file"
							accept="image/*,video/*"
							multiple
							onchange={uploadFiles}
							disabled={store.galleryUploading}
						/>
						<span class="input-group-text text-waterman-muted">
							{store.galleryUploading ? 'Subiendo…' : 'Imágenes o videos'}
						</span>
					</div>

					{#if store.galleryLoading}
						<p class="text-waterman-muted">Cargando galería…</p>
					{:else if !store.gallery || store.gallery.media.length === 0}
						<p class="text-waterman-muted mb-0">Aún no hay multimedia adjunta.</p>
					{:else}
						<div class="row g-2">
							{#each store.gallery.media as item (item.id)}
								<div class="col-4 col-md-3">
									<div class="position-relative border rounded overflow-hidden">
										<img src={item.url} alt="Multimedia {item.id}" class="w-100" style="height: 120px; object-fit: cover;" />
										<button
											type="button"
											class="btn btn-sm btn-danger position-absolute top-0 end-0 m-1"
											aria-label="Quitar multimedia"
											onclick={() => {
												if (!galleryFor) return;
												void store.removeFromGallery(galleryFor, item.id);
											}}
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
					<button type="button" class="btn btn-outline-secondary" onclick={closeGallery}>Cerrar</button>
				</div>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}
