<script lang="ts">
  // 005 · Nodo genérico del motor de grafos: título, líneas de detalle según el
  // nivel por zoom, alfiler de fijado y estilo resuelto de Go.
  import { Handle, Position, useViewport, type NodeProps } from "@xyflow/svelte";
  import { Icon } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { nivelPorZoom, type Descripcion, type Lenguaje } from "./extensiones";
  import type { EstiloElemento } from "./motor";

  interface Datos extends Record<string, unknown> {
    descripcion: Descripcion;
    estilo: EstiloElemento;
    fijado: boolean;
    contenedor: boolean;
    lenguaje: Lenguaje | undefined;
  }
  let { data, selected = false }: NodeProps = $props();
  const d = $derived(data as Datos);
  const t = usarTraductor().t;
  const vp = useViewport();
  const nivel = $derived(nivelPorZoom(d.lenguaje, vp.current.zoom));
  const lineas = $derived(nivel === "completo" ? (d.descripcion.lineas ?? []) : []);
  const nombre = $derived(d.fijado ? t("lienzo.fijadoNombre", { nombre: d.descripcion.titulo }) : d.descripcion.titulo);
</script>

<div
  class="nodo"
  class:nodo--sel={selected}
  class:nodo--contenedor={d.contenedor}
  data-nivel={nivel}
  data-fijado={d.fijado ? "1" : undefined}
  aria-label={nombre}
  style:background={d.contenedor ? "transparent" : d.estilo.relleno}
  style:border-color={d.estilo.borde}
  style:border-width={d.estilo.grosor ? `${d.estilo.grosor}px` : undefined}
  style:color={d.estilo.texto}
>
  <Handle type="target" position={Position.Left} isConnectable={false} />
  <div class="nodo__cab">
    <span class="nodo__titulo">{d.descripcion.titulo}</span>
    {#if d.fijado}<span class="nodo__alfiler" title={t("lienzo.fijado")}><Icon name="lock" /></span>{/if}
  </div>
  {#if nivel !== "esquematico" && d.descripcion.subtitulo}<div class="nodo__sub">{d.descripcion.subtitulo}</div>{/if}
  {#each lineas as l, i (i)}<div class="nodo__linea">{l}</div>{/each}
  <Handle type="source" position={Position.Right} isConnectable={false} />
</div>

<style>
  .nodo {
    box-sizing: border-box;
    width: 100%;
    height: 100%;
    overflow: hidden;
    background: var(--surface-raised);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    font-size: var(--text-body-sm-size);
    color: var(--text-primary);
  }
  .nodo--contenedor {
    border-style: dashed;
  }
  .nodo--sel {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: 1px;
  }
  .nodo__cab {
    display: flex;
    justify-content: space-between;
    gap: var(--space-2);
    padding: var(--space-1) var(--space-2);
    font-weight: 600;
  }
  .nodo__sub,
  .nodo__linea {
    padding: 0 var(--space-2);
    color: var(--text-secondary);
  }
  .nodo__alfiler {
    display: inline-flex;
  }
  :global(.svelte-flow__handle) {
    opacity: 0;
    pointer-events: none;
  }
</style>
