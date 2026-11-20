<script lang="ts">
	import { goto } from '$app/navigation';
	import { session } from '#lib/services/session.svelte';
	import { homePathForRole } from '#lib/services/auth.svelte';

	// Entry point: route each visitor to their role's home (or the login page).
	$effect(() => {
		void goto(session.isAuthenticated ? homePathForRole(session.role) : '/auth/login');
	});
</script>
