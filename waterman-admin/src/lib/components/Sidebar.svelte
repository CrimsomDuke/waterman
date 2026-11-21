<script lang="ts">
	import { page } from '$app/state';
	import { logout } from '#lib/services/auth.svelte';
	import { session } from '#lib/services/session.svelte';

	interface NavItem {
		label: string;
		href: string;
	}

	let { items = [] }: { items?: NavItem[] } = $props();
</script>

<aside class="wm-sidebar">
	<div class="wm-brand">Waterman BOLIVIA</div>
	<div class="wm-user">
		{session.username || 'desconocido'}
		({session.role === 'ADMINISTRATOR' ? 'administrador' : session.role === 'TECHNICIAN' ? 'técnico' : 'invitado'})
	</div>

	<nav class="nav flex-column gap-1">
		{#each items as item (item.href)}
			<a class="nav-link" class:active={page.url.pathname.startsWith(item.href)} href={item.href}>
				{item.label}
			</a>
		{/each}
	</nav>

	<div class="mt-auto px-2">
		<button class="btn btn-outline-light btn-sm w-100" onclick={() => void logout()}>
			Cerrar sesión
		</button>
	</div>
</aside>
