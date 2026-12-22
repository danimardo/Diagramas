<script lang="ts">
  // 005 · Pinta el árbol de paneles de la Disposicion (RF-017). Cada panel
  // recibe sus vistas por snippets; el separador se mueve con el puntero o con
  // las flechas cuando tiene el foco.
  import type { Snippet } from "svelte";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import AreaDividida from "./AreaDividida.svelte";
  import { ladoDe, type Disposicion, type Lado, type Nodo, type VistaId } from "./disposicion.svelte";

  interface Props {
    disposicion: Disposicion;
    nodo: Nodo;
    vistas: Record<VistaId, Snippet>;
    /** Nombre accesible de cada vista. */
    nombres: Record<VistaId, string>;
    /** Vistas sin contenido que mostrar: su panel se pliega sin desmontar el resto (el editor no debe recrearse). */
    ocultas?: readonly VistaId[];
    /** Se soltó una pestaña fuera de la ventana. Sin función, soltarla fuera no hace nada. */
    onFuera?: ((v: VistaId) => void) | undefined;
  }
  let { disposicion, nodo, vistas, nombres, ocultas = [], onFuera }: Props = $props();
  const oculto = (n: Nodo): boolean => (n.tipo === "panel" ? n.vistas.every((v) => ocultas.includes(v)) : oculto(n.a) && oculto(n.b));
  const t = usarTraductor().t;
  let caja = $state<HTMLElement>();

  // Arrastrar una pestaña (UI-SPEC T4): al borde divide el panel, al centro la
  // junta y fuera de la ventana la lleva a otra. Escape lo cancela.
  const UMBRAL_PX = 6;
  let arrastre = $state<{ vista: VistaId; x: number; y: number; activo: boolean } | null>(null);
  let destino = $state<{ panel: string; lado: Lado; caja: { x: number; y: number; ancho: number; alto: number } } | null>(null);
  const zona = $derived.by(() => {
    if (!destino) return "";
    const { x, y, ancho, alto } = destino.caja;
    const l = destino.lado;
    const h = l === "izquierda" || l === "derecha";
    const v = l === "arriba" || l === "abajo";
    return `left:${x + (l === "derecha" ? ancho / 2 : 0)}px;top:${y + (l === "abajo" ? alto / 2 : 0)}px;width:${h ? ancho / 2 : ancho}px;height:${v ? alto / 2 : alto}px`;
  });
  function empezar(e: PointerEvent, vista: VistaId) {
    if (e.button !== 0) return;
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId); // un movimiento rápido sale de la pestaña antes del umbral
    arrastre = { vista, x: e.clientX, y: e.clientY, activo: false };
  }
  function arrastrar(e: PointerEvent) {
    if (!arrastre) return;
    if (!arrastre.activo) {
      if (Math.hypot(e.clientX - arrastre.x, e.clientY - arrastre.y) < UMBRAL_PX) return;
      arrastre.activo = true;
    }
    const p = document.elementFromPoint(e.clientX, e.clientY)?.closest<HTMLElement>("[data-panel]");
    if (!p?.dataset["panel"]) {
      destino = null;
      return;
    }
    const r = p.getBoundingClientRect();
    destino = { panel: p.dataset["panel"], lado: ladoDe((e.clientX - r.left) / r.width, (e.clientY - r.top) / r.height), caja: { x: r.left, y: r.top, ancho: r.width, alto: r.height } };
  }
  function soltar(e: PointerEvent) {
    const a = arrastre;
    const d = destino;
    arrastre = null;
    destino = null;
    if (!a?.activo) return;
    const fuera = e.clientX < 0 || e.clientY < 0 || e.clientX > window.innerWidth || e.clientY > window.innerHeight;
    if (fuera) onFuera?.(a.vista);
    else if (d) disposicion.soltarEn(a.vista, d.panel, d.lado);
  }
  function cancelarArrastre() {
    arrastre = null;
    destino = null;
  }

  function alMover(e: PointerEvent) {
    if (nodo.tipo !== "division" || !caja) return;
    const r = caja.getBoundingClientRect();
    const f = nodo.direccion === "horizontal" ? (e.clientX - r.left) / r.width : (e.clientY - r.top) / r.height;
    disposicion.ajustarRatio(nodo.id, f);
  }
  function alTeclear(e: KeyboardEvent) {
    if (nodo.tipo !== "division") return;
    const mas = nodo.direccion === "horizontal" ? "ArrowRight" : "ArrowDown";
    const menos = nodo.direccion === "horizontal" ? "ArrowLeft" : "ArrowUp";
    if (e.key === mas) {
      e.preventDefault();
      disposicion.ajustarRatio(nodo.id, nodo.ratio + 0.05);
    } else if (e.key === menos) {
      e.preventDefault();
      disposicion.ajustarRatio(nodo.id, nodo.ratio - 0.05);
    }
  }
</script>

<svelte:window onkeydown={(e) => e.key === "Escape" && arrastre && cancelarArrastre()} />
{#if destino}<div class="zona" data-zona={destino.lado} style={zona}></div>{/if}
{#if nodo.tipo === "panel"}
  {@const p = nodo}
  <div class="panel" data-panel={p.id} data-vistas={p.vistas.join(",")} data-enfocado={disposicion.enfocado === p.id ? "1" : undefined} onfocusin={() => (disposicion.enfocado = p.id)}>
    {#if p.vistas.length > 1}
      <div class="panel__pestanas" role="tablist" aria-label={t("paneles.vistas")}>
        {#each p.vistas as v (v)}
          <button type="button" role="tab" aria-selected={p.activa === v} class="panel__pestana" class:panel__pestana--arrastre={arrastre?.activo && arrastre.vista === v} onclick={() => disposicion.activar(p.id, v)} onpointerdown={(e) => empezar(e, v)} onpointermove={arrastrar} onpointerup={soltar} onpointercancel={cancelarArrastre}>{nombres[v]}</button>
        {/each}
      </div>
    {/if}
    <div class="panel__cuerpo" role="region" aria-label={nombres[p.activa]} data-vista={p.activa}>
      {@render vistas[p.activa]()}
    </div>
  </div>
{:else}
  <div
    class="division"
    class:division--v={nodo.direccion === "vertical"}
    class:division--solo-a={oculto(nodo.b)}
    class:division--solo-b={oculto(nodo.a)}
    bind:this={caja}
    style:--ratio={nodo.ratio}
  >
    <div class="division__a"><AreaDividida {disposicion} nodo={nodo.a} {vistas} {nombres} {ocultas} {onFuera} /></div>
    <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
    <div
      class="division__sep"
      hidden={oculto(nodo.a) || oculto(nodo.b)}
      role="separator"
      tabindex="0"
      aria-orientation={nodo.direccion === "horizontal" ? "vertical" : "horizontal"}
      aria-valuenow={Math.round(nodo.ratio * 100)}
      aria-valuemin={10}
      aria-valuemax={90}
      aria-label={t("paneles.separador")}
      onkeydown={alTeclear}
      onpointerdown={(e) => {
        (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
        (e.currentTarget as HTMLElement).onpointermove = alMover;
      }}
      onpointerup={(e) => {
        (e.currentTarget as HTMLElement).onpointermove = null;
        (e.currentTarget as HTMLElement).releasePointerCapture(e.pointerId);
      }}
    ></div>
    <div class="division__b"><AreaDividida {disposicion} nodo={nodo.b} {vistas} {nombres} {ocultas} {onFuera} /></div>
  </div>
{/if}

<style>
  .panel {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    height: 100%;
  }
  .panel__pestanas {
    display: flex;
    border-bottom: 1px solid var(--border);
  }
  .panel__pestana {
    padding: var(--space-1) var(--space-3);
    border: 0;
    background: transparent;
    color: var(--text-secondary);
    font: inherit;
    cursor: pointer;
    touch-action: none;
  }
  .panel__pestana--arrastre {
    cursor: grabbing;
  }
  .zona {
    position: fixed;
    z-index: 5;
    border: var(--focus-width) solid var(--focus);
    background: color-mix(in srgb, var(--focus) 15%, transparent);
    pointer-events: none;
  }
  .panel__pestana[aria-selected="true"] {
    color: var(--text-primary);
    box-shadow: inset 0 -2px var(--focus);
  }
  .panel__cuerpo {
    flex: 1;
    min-height: 0;
    min-width: 0;
  }
  .division {
    display: grid;
    grid-template-columns: calc(var(--ratio) * 100% - var(--space-1) / 2) var(--space-1) 1fr;
    height: 100%;
    min-width: 0;
    min-height: 0;
  }
  .division--v {
    grid-template-columns: none;
    grid-template-rows: calc(var(--ratio) * 100% - var(--space-1) / 2) var(--space-1) 1fr;
  }
  .division--solo-a {
    grid-template-columns: 1fr 0 0;
  }
  .division--solo-b {
    grid-template-columns: 0 0 1fr;
  }
  .division--v.division--solo-a {
    grid-template-columns: none;
    grid-template-rows: 1fr 0 0;
  }
  .division--v.division--solo-b {
    grid-template-columns: none;
    grid-template-rows: 0 0 1fr;
  }
  .division__a,
  .division__b {
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }
  .division__sep {
    background: var(--border);
    cursor: col-resize;
  }
  .division--v > .division__sep {
    cursor: row-resize;
  }
  .division__sep:focus-visible {
    outline: var(--focus-width) solid var(--focus);
  }
</style>
