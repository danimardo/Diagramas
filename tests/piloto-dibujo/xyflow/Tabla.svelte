<script>
  import { Handle, Position, useViewport } from "@xyflow/svelte";
  import { CAMPOS } from "../datos.js";
  let { data } = $props();
  // Nivel de detalle por zoom (RF-054): esquemático por debajo del umbral. El
  // booleano derivado solo cambia al cruzar el umbral, no en cada fotograma.
  const vp = useViewport();
  const esquema = $derived(data.detalle && vp.current.zoom < data.umbral);
</script>

<div class="tabla" class:esq={esquema}>
  <Handle type="target" position={Position.Left} />
  <div class="cab">{data.titulo}</div>
  {#if !esquema}{#each CAMPOS as c (c)}<div class="col">{c}</div>{/each}{/if}
  <Handle type="source" position={Position.Right} />
</div>

<style>
  .tabla { width: 180px; height: 120px; box-sizing: border-box; background: #fff; border: 1px solid #6a6e76; border-radius: 6px; font: 12px sans-serif; overflow: hidden; }
  .esq { background: #e5e2dc; }
  .cab { background: #e5e2dc; padding: 4px 8px; font-weight: 600; }
  .col { padding: 2px 8px; border-top: 1px solid #eee; }
</style>
