<script lang="ts">
	import { onMount } from 'svelte';
	import { technicianStore } from '#lib/services/technician.svelte';

	const store = technicianStore;

	onMount(() => {
		void store.loadTrips();
	});
</script>

<div class="p-4">
	<h1 class="h3 mb-4">Mis Salidas de Campo</h1>

	{#if store.error}
		<div class="alert alert-danger" role="alert">{store.error}</div>
	{/if}

	{#if store.loading}
		<p class="text-waterman-muted">Cargando salidas…</p>
	{:else if store.trips.length === 0}
		<div class="alert alert-info">No tienes salidas de campo asignadas.</div>
	{:else}
		<div class="row g-3">
			{#each store.trips as trip (trip.id)}
				<div class="col-md-6 col-xl-4">
					<div class="card shadow-sm h-100">
						<div class="card-body">
							<h2 class="h5 card-title mb-1">{trip.name}</h2>
							<p class="text-waterman-muted small mb-2">
								{new Date(trip.start_date).toLocaleDateString('es-BO')}
								{trip.end_date ? `→ ${new Date(trip.end_date).toLocaleDateString('es-BO')}` : ''}
							</p>
							<p class="card-text small">{trip.description || 'Sin descripción'}</p>
							<span class="badge text-bg-light border">{trip.water_body_ids.length} cuerpo(s) de agua</span>
						</div>
						<div class="card-footer bg-transparent">
							<a class="btn btn-sm btn-primary" href={`/technician/${trip.id}`}>Abrir salida</a>
						</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
