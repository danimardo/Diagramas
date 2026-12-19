<script>
  import { Handle, Position } from "@xyflow/svelte";
  import { CAMPOS } from "../datos.js";
  let { data } = $props();
</script>

<div class="tabla">
  <Handle type="target" position={Position.Left} />
  <div class="cab">{data.titulo}</div>
  {#each CAMPOS as c (c)}<div class="col">{c}</div>{/each}
  <Handle type="source" position={Position.Right} />
</div>

<style>
  .tabla { width: 180px; height: 120px; box-sizing: border-box; background: #fff; border: 1px solid #6a6e76; border-radius: 6px; font: 12px sans-serif; overflow: hidden; }
  .cab { background: #e5e2dc; padding: 4px 8px; font-weight: 600; }
  .col { padding: 2px 8px; border-top: 1px solid #eee; }
</style>
