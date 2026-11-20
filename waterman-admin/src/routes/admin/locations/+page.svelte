<script lang="ts">
	import { onMount } from 'svelte';
	import type { CommunityResponse, DepartamentoResponse, MunicipioResponse } from '#lib/dtos/locations';
	import { locationsStore } from '#lib/services/locations.svelte';

	const store = locationsStore;

	onMount(() => {
		void store.loadDepartamentos();
	});

	// --- Inline "create" forms (one per panel) ---
	let newDepartamento = $state('');
	let newMunicipio = $state('');
	let newCommunity = $state('');
	let saving = $state<'departamento' | 'municipio' | 'community' | null>(null);
	let panelError = $state<string | null>(null);

	async function submitDepartamento(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!newDepartamento.trim() || saving) return;
		saving = 'departamento';
		panelError = await store.createDepartamento(newDepartamento);
		saving = null;
		if (!panelError) newDepartamento = '';
	}

	async function submitMunicipio(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!newMunicipio.trim() || saving) return;
		saving = 'municipio';
		panelError = await store.createMunicipio(newMunicipio);
		saving = null;
		if (!panelError) newMunicipio = '';
	}

	async function submitCommunity(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!newCommunity.trim() || saving) return;
		saving = 'community';
		panelError = await store.createCommunity(newCommunity);
		saving = null;
		if (!panelError) newCommunity = '';
	}
</script>

<div class="p-4">
	<h1 class="h3 mb-1">Locations</h1>
	<p class="text-waterman-muted mb-3">
		Departamentos contain Municipios, which contain Communities. Water bodies attach to a Community.
	</p>

	{#if panelError}
		<div class="alert alert-danger" role="alert">{panelError}</div>
	{/if}

	<div class="row g-3">
		<!-- Departamentos -->
		<div class="col-md-4">
			<div class="card shadow-sm h-100">
				<div class="card-header fw-semibold">Departamentos</div>
				<div class="card-body p-0">
					<ul class="list-group list-group-flush">
						{#if store.loading.departamentos}
							<li class="list-group-item text-waterman-muted">Loading…</li>
						{:else if store.departamentos.length === 0}
							<li class="list-group-item text-waterman-muted">No departamentos yet.</li>
						{:else}
							{#each store.departamentos as departamento (departamento.id)}
								<button
									type="button"
									class="list-group-item list-group-item-action"
									class:active={store.selectedDepartamento?.id === departamento.id}
									onclick={() => void store.selectDepartamento(departamento)}
								>
									{departamento.name}
								</button>
							{/each}
						{/if}
					</ul>
				</div>
				<div class="card-footer">
					<form class="input-group" onsubmit={submitDepartamento}>
						<input
							class="form-control"
							type="text"
							placeholder="New Departamento…"
							bind:value={newDepartamento}
							maxlength={100}
						/>
						<button class="btn btn-primary" type="submit" disabled={saving !== null || !newDepartamento.trim()}>
							Add
						</button>
					</form>
				</div>
			</div>
		</div>

		<!-- Municipios -->
		<div class="col-md-4">
			<div class="card shadow-sm h-100">
				<div class="card-header fw-semibold">
					Municipios
					{#if store.selectedDepartamento}<span class="text-waterman-muted">in {store.selectedDepartamento.name}</span>{/if}
				</div>
				<div class="card-body p-0">
					<ul class="list-group list-group-flush">
						{#if !store.selectedDepartamento}
							<li class="list-group-item text-waterman-muted">Select a Departamento first.</li>
						{:else if store.loading.municipios}
							<li class="list-group-item text-waterman-muted">Loading…</li>
						{:else if store.municipios.length === 0}
							<li class="list-group-item text-waterman-muted">No municipios yet.</li>
						{:else}
							{#each store.municipios as municipio (municipio.id)}
								<button
									type="button"
									class="list-group-item list-group-item-action"
									class:active={store.selectedMunicipio?.id === municipio.id}
									onclick={() => void store.selectMunicipio(municipio)}
								>
									{municipio.name}
								</button>
							{/each}
						{/if}
					</ul>
				</div>
				<div class="card-footer">
					<form class="input-group" onsubmit={submitMunicipio}>
						<input
							class="form-control"
							type="text"
							placeholder="New Municipio…"
							bind:value={newMunicipio}
							disabled={!store.selectedDepartamento}
							maxlength={100}
						/>
						<button class="btn btn-primary" type="submit" disabled={!store.selectedDepartamento || saving !== null || !newMunicipio.trim()}>
							Add
						</button>
					</form>
				</div>
			</div>
		</div>

		<!-- Communities -->
		<div class="col-md-4">
			<div class="card shadow-sm h-100">
				<div class="card-header fw-semibold">
					Communities
					{#if store.selectedMunicipio}<span class="text-waterman-muted">in {store.selectedMunicipio.name}</span>{/if}
				</div>
				<div class="card-body p-0">
					<ul class="list-group list-group-flush">
						{#if !store.selectedMunicipio}
							<li class="list-group-item text-waterman-muted">Select a Municipio first.</li>
						{:else if store.loading.communities}
							<li class="list-group-item text-waterman-muted">Loading…</li>
						{:else if store.communities.length === 0}
							<li class="list-group-item text-waterman-muted">No communities yet.</li>
						{:else}
							{#each store.communities as community (community.id)}
								<button
									type="button"
									class="list-group-item list-group-item-action"
									class:active={store.selectedCommunity?.id === community.id}
									onclick={() => store.selectCommunity(community)}
								>
									{community.name}
								</button>
							{/each}
						{/if}
					</ul>
				</div>
				<div class="card-footer">
					<form class="input-group" onsubmit={submitCommunity}>
						<input
							class="form-control"
							type="text"
							placeholder="New Community…"
							bind:value={newCommunity}
							disabled={!store.selectedMunicipio}
							maxlength={100}
						/>
						<button class="btn btn-primary" type="submit" disabled={!store.selectedMunicipio || saving !== null || !newCommunity.trim()}>
							Add
						</button>
					</form>
				</div>
			</div>
		</div>
	</div>
</div>
