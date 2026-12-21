<script lang="ts">
  // Entorno de una conexión: icono, etiqueta y nombre de la categoría. El
  // color de la categoría acompaña, nunca va solo (RF-CONEX-02, UI-DEC-017).
  import { Icon } from "../../design-system";
  import type { Categoria } from "../../shared/contratos-conexiones";
  import { colorSeguro, iconoDeCategoria } from "./estado.svelte";

  interface Props {
    categoria: Categoria | undefined;
    /** Con `compacta` se omite el nombre largo (queda en el nombre accesible). */
    compacta?: boolean;
  }

  let { categoria, compacta = false }: Props = $props();
  const color = $derived(colorSeguro(categoria?.color));
</script>

{#if categoria}
  <span
    class="insignia"
    class:insignia--produccion={categoria.clase === "produccion"}
    data-clase={categoria.clase}
    data-entorno={categoria.id}
    style={color ? `--insignia-color: ${color}` : undefined}
  >
    <Icon name={iconoDeCategoria(categoria.icono)} />
    <span class="insignia__etiqueta">{categoria.etiqueta}</span>
    {#if !compacta}<span class="insignia__nombre">{categoria.nombre}</span>{/if}
  </span>
{/if}

<style>
  .insignia {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    padding: 0 var(--space-2);
    border: 1px solid var(--insignia-color, var(--border));
    border-radius: var(--radius-sm);
    background: var(--surface-raised);
    font-size: var(--text-body-sm-size);
    white-space: nowrap;
  }
  .insignia--produccion {
    border-width: var(--focus-width);
    font-weight: var(--text-overline-weight);
  }
  .insignia__etiqueta {
    font-weight: var(--text-overline-weight);
  }
  .insignia__nombre {
    color: var(--text-secondary);
  }
</style>
