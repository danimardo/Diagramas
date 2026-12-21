<script lang="ts">
  // 005 · Parte del motor de grafos que necesita el contexto de @xyflow/svelte:
  // minimapa operable con flechas (PAR-015) y centrado en el elemento pedido.
  import { MiniMap, useSvelteFlow } from "@xyflow/svelte";
  import { untrack } from "svelte";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { Caja } from "./geometria";
  import type { Seleccion } from "./seleccion.svelte";

  interface Props {
    seleccion: Seleccion;
    /** Caja del nodo que dibuja un elemento, esté o no cargado (017). */
    cajaDe: (id: string) => Caja | undefined;
    minimapa: boolean;
    movimientoReducido: boolean;
  }
  let { seleccion, cajaDe, minimapa, movimientoReducido }: Props = $props();
  const t = usarTraductor().t;
  const flujo = useSvelteFlow();
  const duracion = $derived(movimientoReducido ? 0 : 200);

  // Con las flechas, el minimapa desplaza la vista una décima del área visible.
  function alTeclear(e: KeyboardEvent) {
    const paso = e.shiftKey ? 0.5 : 0.1;
    const dx = e.key === "ArrowLeft" ? -1 : e.key === "ArrowRight" ? 1 : 0;
    const dy = e.key === "ArrowUp" ? -1 : e.key === "ArrowDown" ? 1 : 0;
    if (!dx && !dy) return;
    e.preventDefault();
    const v = flujo.getViewport();
    const caja = (e.currentTarget as HTMLElement).closest(".svelte-flow")?.getBoundingClientRect();
    const w = caja?.width ?? 800;
    const h = caja?.height ?? 600;
    void flujo.setViewport({ x: v.x - dx * w * paso, y: v.y - dy * h * paso, zoom: v.zoom }, { duration: duracion });
  }

  // Centrar el elemento que la vista estructurada pide mostrar (RF-105).
  $effect(() => {
    const r = seleccion.revelar;
    if (!r) return;
    untrack(() => {
      const c = cajaDe(r.id);
      // Sin zoom, @xyflow salta al máximo: se conserva el actual si se lee bien.
      if (c) void flujo.setCenter(c.x + c.ancho / 2, c.y + c.alto / 2, { duration: duracion, zoom: Math.max(flujo.getViewport().zoom, 0.5) });
    });
  });
</script>

{#if minimapa}
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div class="minimapa" role="group" aria-label={`${t("lienzo.minimapa")} · ${t("lienzo.minimapa.ayuda")}`} tabindex="0" onkeydown={alTeclear} data-testid="minimapa">
    <MiniMap pannable zoomable ariaLabel={null} />
  </div>
{/if}

<style>
  .minimapa {
    position: absolute;
    right: var(--space-3);
    bottom: var(--space-3);
    z-index: 5;
    border-radius: var(--radius-sm);
  }
  .minimapa:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: var(--focus-offset);
  }
  .minimapa :global(.svelte-flow__minimap) {
    position: static;
    margin: 0;
  }
</style>
