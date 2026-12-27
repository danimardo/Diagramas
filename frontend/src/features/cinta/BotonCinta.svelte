<script lang="ts">
  // 005 · Botón de la cinta (RF-152): icono y texto, con su globo de ayuda
  // (RF-153). Apagado, sigue siendo enfocable, explica el motivo y no actúa.
  // El estado activado se ve con fondo, borde y marca, no solo con color.
  import type { HTMLButtonAttributes } from "svelte/elements";
  import { Icon, Tooltip, type NombreIcono } from "../../design-system";

  interface Props extends Omit<HTMLButtonAttributes, "type"> {
    icono: NombreIcono;
    /** Nombre accesible completo. */
    nombre: string;
    /** Texto visible si es más corto que el nombre. */
    texto?: string | undefined;
    grande?: boolean;
    pulsado?: boolean | undefined;
    menu?: boolean;
    motivo?: string | undefined;
    ayuda?: string | undefined;
    atajo?: string | undefined;
    onclick?: ((e: MouseEvent & { currentTarget: EventTarget & HTMLButtonElement }) => void) | null | undefined;
  }
  let { icono, nombre, texto, grande = false, pulsado, menu = false, motivo, ayuda, atajo, onclick, ...resto }: Props = $props();
</script>

<Tooltip {nombre} {atajo} frase={ayuda} {motivo}>
  {#snippet children(globo)}
    <button
      {...resto}
      {...globo}
      type="button"
      class="boton-cinta"
      class:boton-cinta--grande={grande}
      aria-label={nombre}
      aria-pressed={pulsado}
      aria-disabled={motivo ? "true" : undefined}
      onclick={(e) => {
        if (motivo) e.preventDefault();
        else onclick?.(e);
      }}
    >
      <span class="boton-cinta__icono" aria-hidden="true">
        <Icon name={icono} />
        {#if pulsado}<span class="boton-cinta__marca">✓</span>{/if}
      </span>
      <span class="boton-cinta__texto" aria-hidden="true">{texto ?? nombre}{menu ? " ▾" : ""}</span>
    </button>
  {/snippet}
</Tooltip>

<style>
  .boton-cinta {
    display: inline-flex;
    align-items: center;
    justify-content: flex-start;
    gap: var(--space-1);
    min-height: var(--space-6);
    min-width: var(--space-6);
    width: 100%;
    padding: 0 var(--space-2);
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--text-primary);
    font: inherit;
    font-size: var(--text-caption-size);
    line-height: var(--text-caption-leading);
    white-space: nowrap;
    cursor: pointer;
  }
  .boton-cinta:hover {
    background: var(--surface-sunken);
  }
  .boton-cinta:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: calc(var(--focus-width) * -1);
  }
  .boton-cinta[aria-pressed="true"] {
    background: var(--surface-accent-subtle);
    border-color: var(--indicator-accent);
  }
  .boton-cinta[aria-disabled="true"] {
    color: var(--text-muted);
    cursor: default;
  }
  .boton-cinta[aria-disabled="true"]:hover {
    background: none;
  }
  .boton-cinta__icono {
    display: inline-flex;
    align-items: center;
    position: relative;
  }
  .boton-cinta__marca {
    font-size: var(--text-caption-size);
  }
  .boton-cinta--grande {
    flex-direction: column;
    justify-content: center;
    height: 100%;
    gap: var(--space-1);
  }
  .boton-cinta--grande .boton-cinta__icono {
    font-size: var(--space-5);
  }
  /* Plegada: solo iconos en una fila. */
  :global([data-compacta="1"]) .boton-cinta {
    flex-direction: row;
    justify-content: center;
    width: auto;
    height: auto;
    min-height: var(--space-8);
    min-width: var(--space-8);
    padding: 0 var(--space-1);
    font-size: var(--text-body-size);
  }
  :global([data-compacta="1"]) .boton-cinta__texto {
    display: none;
  }
  :global([data-compacta="1"]) .boton-cinta--grande .boton-cinta__icono {
    font-size: inherit;
  }
</style>
