<script lang="ts">
	// /admin has no page of its own: land on the users directory.
	import { goto } from '$app/navigation';

	$effect(() => {
		void goto('/admin/users');
	});
</script>
