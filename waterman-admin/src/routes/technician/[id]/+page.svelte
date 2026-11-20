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

	// --- Sampling modal (flow | turbidity), also used for editing ---
	let modalMode = $state<'flow' | 'turbidity' | null>(null);
	let modalResearchId = $state<string | null>(null);
	let editingFlow = $state<FlowAnalysisResponse | null>(null);
	let editingTurbidity = $state<TurbidityAnalysisResponse | null>(null);
	let busy = $state(false);
	let formError = $state<string | null>(null);

	// Flow inputs
	let width = $state('');
	let height = $state('');
	let speed = $state('');
	// Turbidity inputs
	let ntu = $state('');

	// Live previews mirror the backend formulas before submission.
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
		const value = Number(ntu);
		return Number.isFinite(value) && ntu.trim() !== '' && value >= 0 ? turbidityQualityStatus(value) : null;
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
				error = 'Width, height and water speed must be positive numbers.';
			} else if (editingFlow) {
				error = await store.updateFlow(editingFlow.id, {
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
			if (!(value >= 0) || ntu.trim() === '') {
				error = 'Enter a valid NTU value.';
			} else if (editingTurbidity) {
				error = await store.updateTurbidity(editingTurbidity.id, { ntu: value });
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

	// --- Evidence gallery ---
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
		await store.deleteFlow(entry.id);
	}

	async function deleteTurbidityEntry(entry: TurbidityAnalysisResponse): Promise<void> {
		await store.deleteTurbidity(entry.id);
	}
</script>

<div class="p-4">
	{#if !trip}
		{#if store.loading}
			<p class="text-waterman-muted">Loading trip…</p>
		{:else}
			<div class="alert alert-warning">Trip not found. <a href="/technician">Back to my trips</a></div>
		{/if}
	{:else}
		<a class="btn btn-sm btn-outline-secondary mb-3" href="/technician">← My trips</a>
		<h1 class="h3 mb-1">{trip.name}</h1>
		<p class="text-waterman-muted">
			{new Date(trip.start_date).toLocaleDateString()}
			{trip.end_date ? `→ ${new Date(trip.end_date).toLocaleDateString()}` : ''}
			— {trip.description || 'No description'}
		</p>

		{#if store.error}
			<div class="alert alert-danger" role="alert">{store.error}</div>
		{/if}

		<div class="alert alert-warning small">
			Records created in this session can be edited or deleted below. The backend keeps the
			authoritative history; the list refreshes from the server after publication.
		</div>

		<div class="row g-3">
			{#each trip.water_body_researches as research (research.id)}
				<div class="col-lg-6">
					<div class="card shadow-sm h-100">
						<div class="card-body">
							<div class="d-flex justify-content-between align-items-start mb-3">
								<h2 class="h5 mb-0">{store.waterBodyName(research.water_body_id)}</h2>
								<span class="badge {research.is_published ? 'text-bg-success' : 'text-bg-light border'}">
									{research.is_published ? 'Published' : 'Draft'}
								</span>
							</div>

							<h6 class="small text-uppercase text-waterman-muted">Flow measurements (m³/s)</h6>
							{#if store.flowFor(research.id).length === 0}
								<p class="text-waterman-muted small">None recorded in this session.</p>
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
												<button class="btn btn-outline-primary" onclick={() => openFlow(research.id, entry)}>Edit</button>
												<button class="btn btn-outline-danger" onclick={() => void deleteFlowEntry(entry)}>Delete</button>
											</span>
										</li>
									{/each}
								</ul>
							{/if}

							<h6 class="small text-uppercase text-waterman-muted">Turbidity (NTU)</h6>
							{#if store.turbidityFor(research.id).length === 0}
								<p class="text-waterman-muted small">None recorded in this session.</p>
							{:else}
								<ul class="list-group list-group-flush mb-3">
									{#each store.turbidityFor(research.id) as entry (entry.id)}
										<li class="list-group-item d-flex justify-content-between align-items-center px-0">
											<span class="small">
												<strong>{entry.ntu} NTU</strong>
												<span class="text-waterman-muted">— {entry.quality_status}</span>
											</span>
											<span class="btn-group btn-group-sm">
												<button class="btn btn-outline-primary" onclick={() => openTurbidity(research.id, entry)}>Edit</button>
												<button class="btn btn-outline-danger" onclick={() => void deleteTurbidityEntry(entry)}>Delete</button>
											</span>
										</li>
									{/each}
								</ul>
							{/if}
						</div>
						<div class="card-footer bg-transparent d-flex gap-2">
							<button class="btn btn-sm btn-primary" onclick={() => openFlow(research.id)}>Record Flow</button>
							<button class="btn btn-sm btn-primary" onclick={() => openTurbidity(research.id)}>Record Turbidity</button>
							<button class="btn btn-sm btn-outline-secondary ms-auto" onclick={() => openEvidence(research.id)}>
								Evidence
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
								{editingFlow ? 'Edit flow measurement' : 'Record flow measurement'}
							{:else}
								{editingTurbidity ? 'Edit turbidity measurement' : 'Record turbidity measurement'}
							{/if}
						</h5>
						<button type="button" class="btn-close" aria-label="Close" onclick={closeModal}></button>
					</div>
					<div class="modal-body">
						{#if formError}
							<div class="alert alert-danger py-2" role="alert">{formError}</div>
						{/if}

						{#if modalMode === 'flow'}
							<div class="row">
								<div class="col-4 mb-3">
									<label class="form-label" for="flow-width">Width (m)</label>
									<input id="flow-width" class="form-control" type="number" step="0.01" min="0" bind:value={width} required />
								</div>
								<div class="col-4 mb-3">
									<label class="form-label" for="flow-height">Height (m)</label>
									<input id="flow-height" class="form-control" type="number" step="0.01" min="0" bind:value={height} required />
								</div>
								<div class="col-4 mb-3">
									<label class="form-label" for="flow-speed">Speed (m/s)</label>
									<input id="flow-speed" class="form-control" type="number" step="0.01" min="0" bind:value={speed} required />
								</div>
							</div>
							<div class="alert alert-light border mb-0" role="status">
								<div class="small text-waterman-muted">Live preview</div>
								<div>
									Area A = <strong>{section === null ? '—' : `${section.toFixed(3)} m²`}</strong>
									<span class="text-waterman-muted"> (width × height)</span>
								</div>
								<div>
									Flow Q = <strong>{flow === null ? '—' : `${flow.toFixed(3)} m³/s`}</strong>
									<span class="text-waterman-muted"> (A × V)</span>
								</div>
							</div>
						{:else}
							<div class="mb-3">
								<label class="form-label" for="turbidity-ntu">NTU value</label>
								<input id="turbidity-ntu" class="form-control" type="number" step="0.01" min="0" bind:value={ntu} required />
							</div>
							<div class="alert alert-light border mb-0" role="status">
								<div class="small text-waterman-muted">Live preview</div>
								{#if quality}
									Quality: <strong>{quality}</strong>
								{:else}
									Quality: <span class="text-waterman-muted">—</span>
								{/if}
							</div>
						{/if}
					</div>
					<div class="modal-footer">
						<button type="button" class="btn btn-outline-secondary" onclick={closeModal}>Cancel</button>
						<button type="submit" class="btn btn-primary" disabled={busy}>
							{busy ? 'Saving…' : editingFlow || editingTurbidity ? 'Save changes' : 'Record'}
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
					<h5 class="modal-title">Field evidence</h5>
					<button type="button" class="btn-close" aria-label="Close" onclick={closeEvidence}></button>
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
						<p class="text-waterman-muted">Loading evidence…</p>
					{:else if !store.evidence || store.evidence.media.length === 0}
						<p class="text-waterman-muted mb-0">No evidence attached yet.</p>
					{:else}
						<div class="row g-2">
							{#each store.evidence.media as item (item.id)}
								<div class="col-4 col-md-3">
									<div class="position-relative border rounded overflow-hidden">
										<img src={item.url} alt="Evidence {item.id}" class="w-100" style="height: 120px; object-fit: cover;" />
										<button
											type="button"
											class="btn btn-sm btn-danger position-absolute top-0 end-0 m-1"
											aria-label="Remove evidence"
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
					<button type="button" class="btn btn-outline-secondary" onclick={closeEvidence}>Close</button>
				</div>
			</div>
		</div>
	</div>
	<div class="modal-backdrop fade show"></div>
{/if}
