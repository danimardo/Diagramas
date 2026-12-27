<script lang="ts">
  import type { Punta } from "./puntas";
  let { puntas }: { puntas: readonly Punta[] } = $props();
</script>

<svg width="0" height="0" aria-hidden="true" focusable="false" style="position: absolute">
  <defs>
    {#each puntas as p (p.id)}
      <marker id={p.id} viewBox="0 0 12 12" refX="11" refY="6" markerWidth="13" markerHeight="13" markerUnits="userSpaceOnUse" orient="auto-start-reverse">
        {#if p.tipo === "flecha"}
          <path d="M2,2L11,6L2,10Z" style:fill={p.color} />
        {:else if p.tipo === "flecha-abierta"}
          <path d="M2,2L11,6L2,10" style:fill="none" style:stroke={p.color} />
        {:else if p.tipo === "defecto"}
          <path d="M7,11L2,1" style:fill="none" style:stroke={p.color} />
        {:else if p.tipo === "triangulo"}
          <path d="M2,1L11,6L2,11Z" style:fill="var(--canvas)" style:stroke={p.color} />
        {:else if p.tipo === "rombo" || p.tipo === "rombo-hueco"}
          <path d="M1,6L6,2L11,6L6,10Z" style:fill={p.tipo === "rombo" ? p.color : "var(--canvas)"} style:stroke={p.color} />
        {:else if p.tipo === "circulo"}
          <circle cx="7" cy="6" r="4" style:fill="var(--canvas)" style:stroke={p.color} />
        {:else}
          <path d="M4,2L11,10M11,2L4,10" style:fill="none" style:stroke={p.color} />
        {/if}
      </marker>
    {/each}
  </defs>
</svg>
