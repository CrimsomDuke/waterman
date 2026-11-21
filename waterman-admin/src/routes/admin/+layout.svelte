<script lang="ts">
	import { goto } from '$app/navigation';
	import Sidebar from '#lib/components/Sidebar.svelte';
	import { session } from '#lib/services/session.svelte';
	import type { LayoutProps } from './$types';

	// Route guard: unauthenticated -> /auth/login, TECHNICIAN -> /technician.
	$effect(() => {
		if (!session.isAuthenticated) {
			void goto('/auth/login');
		} else if (session.role !== 'ADMINISTRATOR') {
			void goto('/technician');
		}
	});

	const items = [
		{ label: 'Usuarios', href: '/admin/users' },
		{ label: 'Ubicaciones', href: '/admin/locations' },
		{ label: 'Cuerpos de Agua', href: '/admin/waterbodies' },
		{ label: 'Salidas de Campo', href: '/admin/schedule' },
		{ label: 'Reportes', href: '/admin/reports' }
	];

	let { children }: LayoutProps = $props();
</script>

<div class="d-flex">
	<Sidebar {items} />
	<main class="flex-grow-1" style="min-width: 0;">
		{@render children()}
	</main>
</div>
