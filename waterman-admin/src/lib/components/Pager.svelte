<script lang="ts">
	interface Props {
		page: number;
		pageCount: number;
		disabled?: boolean;
		onchange: (page: number) => void;
	}

	let { page, pageCount, disabled = false, onchange }: Props = $props();
</script>

<nav class="d-flex align-items-center justify-content-between mt-3" aria-label="Paginación">
	<span class="text-waterman-muted small">
		Página {page} de {Math.max(1, pageCount)}
	</span>
	<div class="btn-group">
		<button
			class="btn btn-sm btn-outline-secondary"
			disabled={disabled || page <= 1}
			onclick={() => onchange(page - 1)}
		>
			Anterior
		</button>
		<button
			class="btn btn-sm btn-outline-secondary"
			disabled={disabled || page >= pageCount}
			onclick={() => onchange(page + 1)}
		>
			Siguiente
		</button>
	</div>
</nav>
