<script lang="ts" module>
  // El globo solo sigue al foco si llegó con el teclado: un foco puesto por
  // código (al abrir un diálogo o cerrar un menú) no debe abrirlo.
  let porTeclado = false;
  const TECLAS_DE_FOCO = new Set(["Tab", "ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "Home", "End"]);
  if (typeof window !== "undefined") {
    window.addEventListener("keydown", (e) => (porTeclado = TECLAS_DE_FOCO.has(e.key)), true);
    window.addEventListener("pointerdown", () => (porTeclado = false), true);
  }
  /** Solo hay un globo abierto a la vez. */
  let cerrarAbierto: (() => void) | undefined;
</script>

<script lang="ts">
  /**
   * Tooltip (RF-153, WCAG 1.4.13): nombre, atajo, una frase y, en un control
   * apagado, el motivo. Se asocia con `aria-describedby`: el control recibe las
   * propiedades que entrega `children`. Sustituye a `title`.
   */
  import { onDestroy, type Snippet } from "svelte";
  import { flotar, type Lado } from "./flotante.js";

  interface Props {
    nombre: string;
    atajo?: string | undefined;
    frase?: string | undefined;
    /** Por qué está apagado el control. El control debe usar `aria-disabled`, no `disabled`. */
    motivo?: string | undefined;
    lado?: Lado | undefined;
    class?: string | undefined;
    children: Snippet<[{ "aria-describedby": string }]>;
  }
  let { nombre, atajo, frase, motivo, lado = "abajo", class: clase = "", children }: Props = $props();

  const RETARDO = 500;
  const GRACIA = 150;
  const uid = $props.id();
  const id = `${uid}-globo`;
  let abierto = $state(false);
  let envoltura = $state<HTMLElement>();
  let reloj: ReturnType<typeof setTimeout> | undefined;

  function parar() {
    clearTimeout(reloj);
    reloj = undefined;
  }
  function cerrar() {
    parar();
    if (cerrarAbierto === cerrar) cerrarAbierto = undefined;
    abierto = false;
  }
  /** El globo nunca tapa un menú abierto ni el desplegable de su propio botón. */
  function estorba(): boolean {
    if (envoltura?.querySelector("[aria-expanded='true']")) return true;
    return [...document.querySelectorAll("[role='menu'][data-abierto]")].some((m) => !m.contains(envoltura ?? null));
  }
  function abrir() {
    parar();
    if (estorba()) return;
    if (cerrarAbierto !== cerrar) cerrarAbierto?.();
    cerrarAbierto = cerrar;
    abierto = true;
  }
  function encima(e: PointerEvent) {
    if (e.pointerType === "touch") return;
    parar();
    if (!abierto) reloj = setTimeout(abrir, RETARDO);
  }
  function fuera() {
    parar();
    if (abierto) reloj = setTimeout(cerrar, GRACIA);
  }
  function enfocado() {
    if (porTeclado) abrir();
  }
  function desenfocado(e: FocusEvent) {
    if (!envoltura?.contains(e.relatedTarget as Node | null)) cerrar();
  }
  function pulsado(e: PointerEvent) {
    // Pulsar dentro del globo (para copiar su texto) no lo cierra.
    if (!(e.target as Element).closest("[role='tooltip']")) cerrar();
  }
  /** Escape cierra el globo y no hace nada más. */
  function escape(e: KeyboardEvent) {
    if (e.key !== "Escape" || !abierto) return;
    e.preventDefault();
    e.stopImmediatePropagation();
    cerrar();
  }
  onDestroy(cerrar);
</script>

<svelte:window onkeydowncapture={escape} />

<!-- svelte-ignore a11y_no_static_element_interactions -->
<span bind:this={envoltura} class="ds-tooltip {clase}" onpointerover={encima} onpointerleave={fuera} onpointerdown={pulsado} onfocusin={enfocado} onfocusout={desenfocado}>
  {@render children({ "aria-describedby": id })}
  <span {id} role="tooltip" class="ds-tooltip__globo" use:flotar={abierto ? { lado, ancla: () => envoltura } : null}>
    <span class="ds-tooltip__cabecera">
      <strong>{nombre}</strong>
      {#if atajo}<kbd class="ds-tooltip__atajo">{atajo}</kbd>{/if}
    </span>
    {#if frase}<span class="ds-tooltip__frase">{frase}</span>{/if}
    {#if motivo}<span class="ds-tooltip__motivo">{motivo}</span>{/if}
  </span>
</span>

<style>
  .ds-tooltip {
    display: inline-flex;
    flex-shrink: 0;
  }
  .ds-tooltip__globo {
    display: none;
    box-sizing: border-box;
    width: max-content;
    max-width: calc(var(--space-8) * 9);
    padding: var(--space-2) var(--space-3);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-md);
    background: var(--text-primary);
    color: var(--surface-raised);
    box-shadow: var(--shadow-floating);
    font-family: var(--font-sans);
    font-size: var(--text-caption-size);
    font-weight: var(--text-caption-weight);
    line-height: var(--text-caption-leading);
    text-align: left;
    white-space: normal;
    cursor: auto;
  }
  /* `data-abierto` lo pone `flotar`. */
  .ds-tooltip__globo:global([data-abierto]) {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
  .ds-tooltip__cabecera {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
  .ds-tooltip__atajo {
    padding: 0 var(--space-1);
    border: 1px solid currentColor;
    border-radius: var(--radius-sm);
    font-family: var(--font-mono);
  }
  .ds-tooltip__motivo {
    border-top: 1px solid currentColor;
    padding-top: var(--space-1);
  }
</style>
