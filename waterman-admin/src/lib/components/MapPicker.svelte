<script lang="ts">
	import L from 'leaflet';
	import { onMount } from 'svelte';
	import markerIcon2x from 'leaflet/dist/images/marker-icon-2x.png';
	import markerIcon from 'leaflet/dist/images/marker-icon.png';
	import markerShadow from 'leaflet/dist/images/marker-shadow.png';
	import 'leaflet/dist/leaflet.css';

	interface Props {
		lat?: number;
		long?: number;
		height?: number;
	}

	let { lat = $bindable(-16.5), long = $bindable(-68.15), height = 320 }: Props = $props();

	let container: HTMLDivElement;
	let map: L.Map;
	let marker: L.Marker;

	onMount(() => {
		L.Icon.Default.mergeOptions({
			iconUrl: markerIcon,
			iconRetinaUrl: markerIcon2x,
			shadowUrl: markerShadow
		});

		const hasPin = lat !== 0 || long !== 0;
		map = L.map(container).setView([lat, long], hasPin ? 14 : 6);
		L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
			attribution: '&copy; OpenStreetMap contributors',
			maxZoom: 19
		}).addTo(map);

		marker = L.marker([lat, long], { draggable: true }).addTo(map);
		marker.on('dragend', () => {
			const position = marker.getLatLng();
			lat = position.lat;
			long = position.lng;
		});
		map.on('click', (event: L.LeafletMouseEvent) => {
			lat = event.latlng.lat;
			long = event.latlng.lng;
		});

		return () => {
			map.remove();
		};
	});

	// Keep the marker in sync when the coordinates change from the inputs.
	$effect(() => {
		if (marker) marker.setLatLng([lat, long]);
	});
</script>

<div bind:this={container} class="rounded border" style="height: {height}px; z-index: 0;"></div>
<p class="text-waterman-muted small mt-2 mb-0">
	Haz clic en el mapa o arrastra el pin para fijar las coordenadas del muestreo.
</p>
