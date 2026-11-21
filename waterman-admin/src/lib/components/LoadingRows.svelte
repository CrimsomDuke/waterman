<script lang="ts">
	interface Props {
		cols: number;
		rows?: number;
	}

	let { cols, rows = 4 }: Props = $props();
</script>

{#each Array.from({ length: rows }) as _ (0)}
	<tr>
		{#each Array.from({ length: cols }) as _ (0)}
			<td>
				<span class="placeholder-glow">
					<span class="placeholder col-12 bg-secondary-subtle" style="height: 1rem;"></span>
				</span>
			</td>
		{/each}
	</tr>
{/each}
