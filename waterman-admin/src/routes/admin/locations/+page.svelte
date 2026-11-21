<script lang="ts">
	import { onMount } from 'svelte';
	import Pager from '#lib/components/Pager.svelte';
	import { locationsStore } from '#lib/services/locations.svelte';
	import { toast } from '#lib/services/toast.svelte';

	const store = locationsStore;

	onMount(() => {
		void store.loadDepartamentos();
	});

	let newDepartamento = $state('');
	let newMunicipio = $state('');
	let newCommunity = $state('');
	let saving = $state<'departamento' | 'municipio' | 'comunidad' | null>(null);
	let panelError = $state<string | null>(null);

	async function submitDepartamento(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!newDepartamento.trim() || saving) return;
		saving = 'departamento';
		panelError = await store.createDepartamento(newDepartamento);
		saving = null;
		if (panelError) return;
		newDepartamento = '';
		toast.success('Departamento creado.');
	}

	async function submitMunicipio(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!newMunicipio.trim() || saving) return;
		saving = 'municipio';
		panelError = await store.createMunicipio(newMunicipio);
		saving = null;
		if (panelError) return;
		newMunicipio = '';
		toast.success('Municipio creado.');
	}

	async function submitCommunity(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!newCommunity.trim() || saving) return;
		saving = 'comunidad';
		panelError = await store.createCommunity(newCommunity);
		saving = null;
		if (panelError) return;
		newCommunity = '';
		toast.success('Comunidad creada.');
	}
</script>

<div class="p-4">
	<h1 class="h3 mb-1">Ubicaciones</h1>
	<p class="text-waterman-muted mb-3">
		Los departamentos contienen municipios y los municipios contienen comunidades. Los cuerpos de agua se asocian a una comunidad.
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
							{#each Array.from({ length: 4 }) as _ (0)}
								<li class="list-group-item placeholder-glow">
									<span class="placeholder col-8 bg-secondary-subtle" style="height: 0.8rem;"></span>
								</li>
							{/each}
						{:else if store.departamentos.length === 0}
							<li class="list-group-item text-waterman-muted">Aún no hay departamentos.</li>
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
				<div class="px-3 py-2">
					<Pager
						page={store.departamentoPage}
						pageCount={store.departamentoPageCount}
						disabled={store.loading.departamentos}
						onchange={(page) => void store.goToDepartamentoPage(page)}
					/>
				</div>
				<div class="card-footer">
					<form class="input-group" onsubmit={submitDepartamento}>
						<input
							class="form-control"
							type="text"
							placeholder="Nuevo departamento…"
							bind:value={newDepartamento}
							maxlength={100}
						/>
						<button class="btn btn-primary" type="submit" disabled={saving !== null || !newDepartamento.trim()}>
							Agregar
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
					{#if store.selectedDepartamento}<span class="text-waterman-muted">de {store.selectedDepartamento.name}</span>{/if}
				</div>
				<div class="card-body p-0">
					<ul class="list-group list-group-flush">
						{#if !store.selectedDepartamento}
							<li class="list-group-item text-waterman-muted">Selecciona un departamento primero.</li>
						{:else if store.loading.municipios}
							{#each Array.from({ length: 4 }) as _ (0)}
								<li class="list-group-item placeholder-glow">
									<span class="placeholder col-8 bg-secondary-subtle" style="height: 0.8rem;"></span>
								</li>
							{/each}
						{:else if store.municipios.length === 0}
							<li class="list-group-item text-waterman-muted">Aún no hay municipios.</li>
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
				{#if store.selectedDepartamento}
					<div class="px-3 py-2">
						<Pager
							page={store.municipioPage}
							pageCount={store.municipioPageCount}
							disabled={store.loading.municipios}
							onchange={(page) => void store.goToMunicipioPage(page)}
						/>
					</div>
				{/if}
				<div class="card-footer">
					<form class="input-group" onsubmit={submitMunicipio}>
						<input
							class="form-control"
							type="text"
							placeholder="Nuevo municipio…"
							bind:value={newMunicipio}
							disabled={!store.selectedDepartamento}
							maxlength={100}
						/>
						<button class="btn btn-primary" type="submit" disabled={!store.selectedDepartamento || saving !== null || !newMunicipio.trim()}>
							Agregar
						</button>
					</form>
				</div>
			</div>
		</div>

		<!-- Comunidades -->
		<div class="col-md-4">
			<div class="card shadow-sm h-100">
				<div class="card-header fw-semibold">
					Comunidades
					{#if store.selectedMunicipio}<span class="text-waterman-muted">de {store.selectedMunicipio.name}</span>{/if}
				</div>
				<div class="card-body p-0">
					<ul class="list-group list-group-flush">
						{#if !store.selectedMunicipio}
							<li class="list-group-item text-waterman-muted">Selecciona un municipio primero.</li>
						{:else if store.loading.communities}
							{#each Array.from({ length: 4 }) as _ (0)}
								<li class="list-group-item placeholder-glow">
									<span class="placeholder col-8 bg-secondary-subtle" style="height: 0.8rem;"></span>
								</li>
							{/each}
						{:else if store.communities.length === 0}
							<li class="list-group-item text-waterman-muted">Aún no hay comunidades.</li>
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
				{#if store.selectedMunicipio}
					<div class="px-3 py-2">
						<Pager
							page={store.comunidadPage}
							pageCount={store.comunidadPageCount}
							disabled={store.loading.communities}
							onchange={(page) => void store.goToComunidadPage(page)}
						/>
					</div>
				{/if}
				<div class="card-footer">
					<form class="input-group" onsubmit={submitCommunity}>
						<input
							class="form-control"
							type="text"
							placeholder="Nueva comunidad…"
							bind:value={newCommunity}
							disabled={!store.selectedMunicipio}
							maxlength={100}
						/>
						<button class="btn btn-primary" type="submit" disabled={!store.selectedMunicipio || saving !== null || !newCommunity.trim()}>
							Agregar
						</button>
					</form>
				</div>
			</div>
		</div>
	</div>
</div>
