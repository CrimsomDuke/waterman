<script lang="ts">
	import { onMount } from 'svelte';
	import MapPicker from '#lib/components/MapPicker.svelte';
	import { WATER_BODY_TYPES, type WaterBodyResponse, type WaterBodyType } from '#lib/dtos/waterbodies';
	import { locationsStore } from '#lib/services/locations.svelte';
	import { waterBodiesStore } from '#lib/services/waterbodies.svelte';

	const store = waterBodiesStore;
	const locations = locationsStore;

	onMount(() => {
		void store.load();
		void locations.loadDepartamentos();
	});

	function typeBadge(type: WaterBodyType): string {
		const classes: Record<WaterBodyType, string> = {
			RIVER: 'text-bg-primary',
			STREAM: 'text-bg-info',
			LAKE: 'text-bg-secondary',
			WETLAND: 'text-bg-success'
		};
		return `badge ${classes[type]}`;
	}

	// --- Create / Edit form ---
	let showForm = $state(false);
	let editing = $state<WaterBodyResponse | null>(null);
	let saving = $state(false);
	let formError = $state<string | null>(null);

	let formName = $state('');
	let formType = $state<WaterBodyType>('RIVER');
	let formWidth = $state<string>('');
	let formHeight = $state<string>('');
	let formLat = $state(-16.5);
	let formLong = $state(-68.15);

	// The cascade lives in the shared locationsStore (selectedDepartamento/
	// selectedMunicipio/selectedCommunity).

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

	/** Walks Departamento -> Municipio -> Community to pre-select the cascade. */
	async function resolveCascade(communityId: string): Promise<void> {
		await locations.loadDepartamentos();
		for (const departamento of locations.departamentos) {
			await locations.selectDepartamento(departamento);
			for (const municipio of locations.municipios) {
				await locations.selectMunicipio(municipio);
				const match = locations.communities.find((community) => community.id === communityId);
				if (match) {
					locations.selectCommunity(match);
					return;
				}
			}
		}
	}

	function closeForm(): void {
		showForm = false;
		editing = null;
	}

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (saving) return;
		if (!locations.selectedCommunity) {
			formError = 'Select Departamento, Municipio and Community.';
			return;
		}

		const width = formWidth === '' ? null : Number(formWidth);
		const height = formHeight  === '' ? null : Number(formHeight);
		if (width !== null && (Number.isNaN(width) || width <= 0)) {
			formError = 'Width must be a positive number.';
			return;
		}
		if (height !== null && (Number.isNaN(height) || height <= 0)) {
			formError = 'Height must be a positive number.';
			return;
		}

		saving = true;
		formError = null;
		const error = editing
			? await store.update(editing.id, {
					name: formName,
					type: formType,
					lat: formLat,
					long: formLong,
					community_id: locations.selectedCommunity.id,
					width,
					height
				})
			: await store.create({
					community_id: locations.selectedCommunity.id,
					name: formName,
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
		closeForm();
	}

	// --- Delete ---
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
		deleting = null;
	}

	// --- Gallery ---
	let galleryFor = $state<WaterBodyResponse | null>(null);
	let galleryInput = $state<HTMLDivElement | null>(null);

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
	}
</script>

<div class="p-4">
	<div class="d-flex align-items-center justify-content-between mb-3">
		<h1 class="h3 mb-0">Water Bodies</h1>
		<button class="btn btn-primary" onclick={openCreate}>Create Water Body</button>
	</div>

	{#if store.error}
		<div class="alert alert-danger" role="alert">{store.error}</div>
	{/if}

	<div class="card shadow-sm">
		<div class="card-body">
			<div class="table-responsive">
				<table class="table table-hover align-middle mb-0">
					<thead class="table-light">
						<tr>
							<th scope="col">Name</th>
							<th scope="col">Type</th>
							<th scope="col">Coordinates</th>
							<th scope="col">Dimensions (m)</th>
							<th scope="col" class="text-end">Actions</th>
						</tr>
					</thead>
					<tbody>
						{#if store.loading}
							<tr><td colspan="5" class="text-center text-waterman-muted py-4">Loading…</td></tr>
						{:else if store.waterBodies.length === 0}
							<tr><td colspan="5" class="text-center text-waterman-muted py-4">No water bodies yet.</td></tr>
						{:else}
							{#each store.waterBodies as waterBody (waterBody.id)}
								<tr>
									<td class="fw-semibold">{waterBody.name}</td>
									<td><span class={typeBadge(waterBody.type)}>{waterBody.type}</span></td>
									<td class="font-monospace small">
										{waterBody.lat.toFixed(5)}, {waterBody.long.toFixed(5)}
									</td>
									<td>
										{waterBody.width ?? '—'} × {waterBody.height ?? '—'}
									</td>
									<td class="text-end">
										<button class="btn btn-sm btn-outline-primary me-1" onclick={() => openGallery(waterBody)}>
											Media
										</button>
										<button class="btn btn-sm btn-outline-primary me-1" onclick={() => void openEdit(waterBody)}>
											Edit
										</button>
										<button class="btn btn-sm btn-outline-danger" onclick={() => askDelete(waterBody)}>
											Delete
										</button>
									</td>
								</tr>
							{/each}
						{/if}
					</tbody>
				</table>
			</div>
		</div>
	</div>
</div>

{#if showForm}
	<div class="modal fade show d-block" tabindex="-1" role="dialog" aria-modal="true">
		<div class="modal-dialog modal-lg modal-dialog-centered modal-dialog-scrollable">
			<div class="modal-content">
				<form onsubmit={save} novalidate>
					<div class="modal-header">
						<h5 class="modal-title">{editing ? `Edit ${editing.name}` : 'Create Water Body'}</h5>
						<button type="button" class="btn-close" aria-label="Close" onclick={closeForm}></button>
					</div>
					<div class="modal-body">
						{#if formError}
							<div class="alert alert-danger py-2" role="alert">{formError}</div>
						{/if}

						<div class="row g-3">
							<div class="col-md-4">
								<label class="form-label" for="wb-name">Name</label>
								<input id="wb-name" class="form-control" type="text" bind:value={formName} required maxlength={150} />
							</div>
							<div class="col-md-4">
								<label class="form-label" for="wb-type">Category</label>
								<select id="wb-type" class="form-select" bind:value={formType}>
									{#each WATER_BODY_TYPES as type (type)}
										<option value={type}>{type}</option>
									{/each}
								</select>
							</div>
							<div class="col-md-2">
								<label class="form-label" for="wb-width">Width (m)</label>
								<input id="wb-width" class="form-control" type="number" step="0.01" min="0" bind:value={formWidth} />
							</div>
							<div class="col-md-2">
								<label class="form-label" for="wb-height">Height (m)</label>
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
									<option value="" disabled>Select…</option>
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
									<option value="" disabled>Select…</option>
									{#each locations.municipios as municipio (municipio.id)}
										<option value={municipio.id}>{municipio.name}</option>
									{/each}
								</select>
							</div>
							<div class="col-md-4">
								<label class="form-label" for="wb-community">Community</label>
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
									<option value="" disabled>Select…</option>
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
						<button type="button" class="btn btn-outline-secondary" onclick={closeForm}>Cancel</button>
						<button type="submit" class="btn btn-primary" disabled={saving}>
							{saving ? 'Saving…' : 'Save'}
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
					<h5 class="modal-title">Delete water body</h5>
					<button type="button" class="btn-close" aria-label="Close" onclick={cancelDelete}></button>
				</div>
				<div class="modal-body">
					{#if deleteError}
						<div class="alert alert-danger py-2 mb-2" role="alert">{deleteError}</div>
					{/if}
					<p class="mb-0">
						Delete <strong>{deleting.name}</strong>? This action cannot be undone.
					</p>
				</div>
				<div class="modal-footer">
					<button type="button" class="btn btn-outline-secondary" onclick={cancelDelete}>Cancel</button>
					<button type="button" class="btn btn-danger" disabled={deleteBusy} onclick={() => void confirmDelete()}>
						{deleteBusy ? 'Deleting…' : 'Delete'}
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
					<h5 class="modal-title">Media gallery — {galleryFor.name}</h5>
					<button type="button" class="btn-close" aria-label="Close" onclick={closeGallery}></button>
				</div>
				<div class="modal-body">
					{#if store.galleryError}
						<div class="alert alert-danger py-2" role="alert">{store.galleryError}</div>
					{/if}

					<div class="input-group mb-3" bind:this={galleryInput}>
						<input
							class="form-control"
							type="file"
							accept="image/*,video/*"
							multiple
							onchange={uploadFiles}
							disabled={store.galleryUploading}
						/>
						<span class="input-group-text text-waterman-muted">
							{store.galleryUploading ? 'Uploading…' : 'Images or videos'}
						</span>
					</div>

					{#if store.galleryLoading}
						<p class="text-waterman-muted">Loading gallery…</p>
					{:else if !store.gallery || store.gallery.media.length === 0}
						<p class="text-waterman-muted mb-0">No media attached yet.</p>
					{:else}
						<div class="row g-2">
							{#each store.gallery.media as item (item.id)}
								<div class="col-4 col-md-3">
									<div class="position-relative border rounded overflow-hidden">
										<img src={item.url} alt="Media {item.id}" class="w-100" style="height: 120px; object-fit: cover;" />
										<button
											type="button"
											class="btn btn-sm btn-danger position-absolute top-0 end-0 m-1"
											aria-label="Remove media"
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
					<button type="button" class="btn btn-outline-secondary" onclick={closeGallery}>Close</button>
				</div>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}
