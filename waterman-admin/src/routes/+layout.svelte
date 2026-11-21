<script lang="ts">
	import 'bootstrap/dist/css/bootstrap.min.css';
	import '#lib/assets/waterman.css';
	import favicon from '#lib/assets/favicon.svg';
	import Toasts from '#lib/components/Toasts.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<title>Waterman BOLIVIA</title>
</svelte:head>

{@render children()}
<Toasts />
