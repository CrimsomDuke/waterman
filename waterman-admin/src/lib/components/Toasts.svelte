<script lang="ts">
	import { toast } from '#lib/services/toast.svelte';

	const variants = {
		success: 'text-bg-success',
		danger: 'text-bg-danger',
		info: 'text-bg-info'
	};
</script>

<div class="toast-container position-fixed top-0 end-0 p-3" style="z-index: 2000;">
	{#each toast.toasts as item (item.id)}
		<div
			class="toast show align-items-center {variants[item.variant]} border-0 mb-2"
			role={item.variant === 'danger' ? 'alert' : 'status'}
		>
			<div class="d-flex">
				<div class="toast-body">{item.message}</div>
				<button
					type="button"
					class="btn-close btn-close-white me-2 m-auto"
					aria-label="Cerrar"
					onclick={() => toast.dismiss(item.id)}
				></button>
			</div>
		</div>
	{/each}
</div>
