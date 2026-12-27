<script lang="ts" module>
	// Un icono del catálogo como máscara CSS compartida: para las celdas que se
	// repiten miles de veces (campos de tabla) no hay un SVG por celda.
	import { ICONOS, type NombreIcono } from "./catalog.js";

	// eslint-disable-next-line svelte/prefer-svelte-reactivity -- registro de módulo, no se dibuja
	const definidas = new Set<NombreIcono>();
	let hoja: HTMLStyleElement | undefined;

	function definir(nombre: NombreIcono): void {
		if (definidas.has(nombre) || typeof document === "undefined") return;
		definidas.add(nombre);
		if (!hoja?.isConnected) {
			hoja = document.head.appendChild(document.createElement("style"));
			definidas.clear();
			definidas.add(nombre);
		}
		const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${ICONOS[nombre]}</svg>`;
		hoja.append(`.ds-mascara[data-icono="${nombre}"]{--ds-mascara:url("data:image/svg+xml,${encodeURIComponent(svg)}")}`);
	}
</script>

<script lang="ts">
	interface Props {
		name: NombreIcono;
	}
	let { name }: Props = $props();
	$effect.pre(() => definir(name));
</script>

<span class="ds-mascara" data-icono={name} aria-hidden="true"></span>

<style>
	.ds-mascara {
		display: inline-block;
		flex: none;
		width: 1em;
		height: 1em;
		background-color: currentColor;
		-webkit-mask: var(--ds-mascara) center / contain no-repeat;
		mask: var(--ds-mascara) center / contain no-repeat;
	}
</style>
