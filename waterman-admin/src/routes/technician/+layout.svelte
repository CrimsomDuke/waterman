<script lang="ts">
	import { goto } from '$app/navigation';
	import Sidebar from '#lib/components/Sidebar.svelte';
	import { session } from '#lib/services/session.svelte';
	import type { LayoutProps } from './$types';

	// Route guard: unauthenticated -> /auth/login, administrators -> /admin.
	$effect(() => {
		if (!session.isAuthenticated) {
			void goto('/auth/login');
		} else if (session.role !== 'TECHNICIAN') {
			void goto('/admin');
		}
	});

	const items = [{ label: 'Mis Salidas', href: '/technician' }];

	let { children }: LayoutProps = $props();
</script>

<div class="d-flex">
	<Sidebar {items} />
	<main class="flex-grow-1" style="min-width: 0;">
		{@render children()}
	</main>
</div>
