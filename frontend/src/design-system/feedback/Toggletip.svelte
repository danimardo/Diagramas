<script lang="ts">
  /**
   * Toggletip (RF-154): una interrogación que al pulsarla abre una explicación
   * larga, anunciada como región viva. Se cierra con Escape, al volver a
   * pulsarla o al pulsar fuera.
   */
  import type { Snippet } from "svelte";
  import Icon from "../icons/Icon.svelte";
  import { flotar } from "./flotante.js";

  interface Props {
    /** Nombre accesible de la interrogación, ya traducido. */
    nombre: string;
    children: Snippet;
  }
  let { nombre, children }: Props = $props();

  const uid = $props.id();
  const id = `${uid}-explicacion`;
  let abierto = $state(false);
  let raiz = $state<HTMLElement>();
  let boton = $state<HTMLButtonElement>();

  function escape(e: KeyboardEvent) {
    if (e.key !== "Escape" || !abierto) return;
    e.preventDefault();
    e.stopImmediatePropagation();
    abierto = false;
    boton?.focus();
  }
  function fuera(e: PointerEvent) {
    if (abierto && !raiz?.contains(e.target as Node)) abierto = false;
  }
</script>

<svelte:window onkeydowncapture={escape} onpointerdowncapture={fuera} />

<span bind:this={raiz} class="ds-toggletip">
  <button bind:this={boton} type="button" class="ds-toggletip__boton" aria-label={nombre} aria-expanded={abierto} aria-controls={id} onclick={() => (abierto = !abierto)}>
    <Icon name="circle-help" />
  </button>
  <span {id} aria-live="polite" aria-atomic="true">
    {#if abierto}
      <span class="ds-toggletip__panel" use:flotar={{ ancla: () => boton }}>{@render children()}</span>
    {/if}
  </span>
</span>

<style>
  .ds-toggletip {
    display: inline-flex;
  }
  .ds-toggletip__boton {
    display: inline-grid;
    place-items: center;
    width: var(--space-6);
    height: var(--space-6);
    padding: 0;
    border: 0;
    border-radius: var(--radius-full);
    background: transparent;
    color: var(--text-interactive);
    font-size: var(--text-body-size);
    cursor: pointer;
  }
  .ds-toggletip__boton:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: var(--focus-offset);
  }
  .ds-toggletip__panel {
    box-sizing: border-box;
    display: block;
    width: max-content;
    max-width: calc(var(--space-8) * 10);
    padding: var(--space-3) var(--space-4);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    background: var(--surface-raised);
    color: var(--text-primary);
    box-shadow: var(--shadow-floating);
    font-size: var(--text-body-sm-size);
    line-height: var(--text-body-sm-leading);
    text-align: left;
    white-space: normal;
    /* No hereda el formato del título o rótulo junto al que se ponga. */
    font-weight: 400;
    font-style: normal;
    text-transform: none;
    letter-spacing: normal;
  }
</style>
