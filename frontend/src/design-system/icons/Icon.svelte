<script lang="ts">
	/**
	 * Icon — icono lineal de 24×24 con trazo `currentColor`.
	 * Sin `label` es decorativo (aria-hidden); con `label` se anuncia como imagen.
	 */
	import { ICONOS, type NombreIcono } from "./catalog.js";

	interface Props {
		name: NombreIcono;
		size?: string | number;
		label?: string;
		strokeWidth?: string | number;
		class?: string;
	}

	let { name, size = "1em", label, strokeWidth = 2, class: className = "" }: Props = $props();
	let dim = $derived(typeof size === "number" ? `${size}px` : size);
</script>

<svg
	class="ds-icon {className}"
	viewBox="0 0 24 24"
	width={dim}
	height={dim}
	fill="none"
	stroke="currentColor"
	stroke-width={strokeWidth}
	stroke-linecap="round"
	stroke-linejoin="round"
	role={label ? "img" : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : "true"}
	focusable="false"
>
	<!-- eslint-disable-next-line svelte/no-at-html-tags -- trazos estáticos del catálogo propio, nunca datos externos -->
	{@html ICONOS[name]}
</svg>

<style>
	.ds-icon {
		flex-shrink: 0;
		display: inline-block;
		vertical-align: middle;
	}
</style>
