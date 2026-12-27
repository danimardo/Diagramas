<script lang="ts">
  // 005 · Menú desplegable mínimo de la barra del documento (Reorganizar,
  // Alinear y distribuir): botón con aria-haspopup, elementos de menú con
  // flechas, Escape para cerrar y devolver el foco. La lista va en la capa
  // superior y siempre dentro de la ventana (RF-151).
  import { tick, type Snippet } from "svelte";
  import { Button, flotar } from "../../design-system";

  interface Opcion {
    id: string;
    texto: string;
    deshabilitada?: boolean;
    motivo?: string;
  }
  interface Props {
    etiqueta: string;
    opciones: readonly Opcion[];
    deshabilitado?: boolean;
    onElegir: (id: string) => void;
    id: string;
    /** Botón propio (la cinta): recibe las propiedades que lo convierten en disparador. */
    disparador?: Snippet<[Disparador]> | undefined;
  }
  interface Disparador {
    "aria-haspopup": "menu";
    "aria-expanded": boolean;
    "aria-controls": string;
    onclick: () => void;
    onkeydown: (e: KeyboardEvent) => void;
  }
  let { etiqueta, opciones, deshabilitado = false, onElegir, id, disparador }: Props = $props();
  let abierto = $state(false);
  let lista = $state<HTMLElement>();
  let boton = $state<HTMLElement>();

  async function abrir() {
    abierto = true;
    await tick();
    lista?.querySelector<HTMLElement>('[role="menuitem"]:not([disabled])')?.focus();
  }
  function cerrar(devolver = true) {
    abierto = false;
    if (devolver) boton?.querySelector("button")?.focus();
  }
  const alternar = () => (abierto ? cerrar() : void abrir());
  const propios = $derived<Disparador>({
    "aria-haspopup": "menu",
    "aria-expanded": abierto,
    "aria-controls": `${id}-lista`,
    onclick: () => {
      if (!deshabilitado) alternar();
    },
    onkeydown: (e) => {
      if (deshabilitado || e.key !== "ArrowDown") return;
      e.preventDefault();
      e.stopPropagation();
      void abrir();
    },
  });
  /** Pulsar fuera lo cierra sin mover el foco. */
  function fuera(e: PointerEvent) {
    if (abierto && !boton?.contains(e.target as Node)) cerrar(false);
  }
  function alTeclear(e: KeyboardEvent) {
    const items = [...(lista?.querySelectorAll<HTMLElement>('[role="menuitem"]:not([disabled])') ?? [])];
    const i = items.indexOf(document.activeElement as HTMLElement);
    if (e.key !== "Tab") e.stopPropagation(); // las teclas son del menú, no de la barra que lo contiene
    if (e.key === "Escape") {
      e.preventDefault();
      cerrar();
    } else if (e.key === "Home" || e.key === "End") {
      e.preventDefault();
      items.at(e.key === "Home" ? 0 : -1)?.focus();
    } else if (e.key === "ArrowDown") {
      e.preventDefault();
      items[(i + 1) % items.length]?.focus();
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      items[(i - 1 + items.length) % items.length]?.focus();
    } else if (e.key === "Tab") cerrar(false);
  }
</script>

<svelte:window onpointerdowncapture={fuera} />

<div class="menu" bind:this={boton}>
  {#if disparador}
    {@render disparador(propios)}
  {:else}
    <Button variant="secondary" size="sm" disabled={deshabilitado} aria-haspopup="menu" aria-expanded={abierto} aria-controls={`${id}-lista`} onclick={alternar}>
      {etiqueta}
    </Button>
  {/if}
  {#if abierto}
    <div class="menu__lista" id={`${id}-lista`} role="menu" aria-label={etiqueta} tabindex="-1" bind:this={lista} onkeydown={alTeclear} use:flotar={{ ancla: () => boton }}>
      {#each opciones as o (o.id)}
        <button
          type="button"
          role="menuitem"
          class="menu__item"
          disabled={o.deshabilitada}
          title={o.deshabilitada ? o.motivo : undefined}
          onclick={() => {
            cerrar();
            onElegir(o.id);
          }}>{o.texto}</button
        >
      {/each}
    </div>
  {/if}
</div>

<style>
  .menu {
    position: relative;
    display: inline-block;
  }
  .menu__lista {
    box-sizing: border-box;
    color: var(--text-primary);
    min-width: calc(var(--space-4) * 14);
    display: flex;
    flex-direction: column;
    padding: var(--space-1);
    background: var(--surface-raised);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    box-shadow: var(--shadow-floating);
  }
  .menu__item {
    flex-shrink: 0;
    text-align: left;
    padding: var(--space-1) var(--space-3);
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    cursor: pointer;
  }
  .menu__item:hover:not(:disabled),
  .menu__item:focus-visible {
    background: var(--surface-sunken);
  }
  .menu__item:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: -2px;
  }
  .menu__item:disabled {
    color: var(--text-disabled, var(--text-secondary));
    cursor: not-allowed;
  }
</style>
