<script lang="ts" module>
  export type NombreDibujo = "documento" | "proyecto" | "archivo" | "carpeta" | "dbml" | "mermaid" | "plantuml" | "diagrams" | "bpmn";
</script>

<script lang="ts">
  /**
   * Dibujos decorativos de Inicio y de Nuevo documento (UI-DEC-044). Los de
   * acción usan `--ficha` (color de la ficha) sobre papel; los de lenguaje,
   * `currentColor`. El texto de al lado ya dice lo que representan.
   */
  let { nombre, ancho }: { nombre: NombreDibujo; ancho: number } = $props();
  const lenguaje = $derived(!["documento", "proyecto", "archivo", "carpeta"].includes(nombre));
</script>

{#snippet hoja(x: number, y: number, w: number, h: number)}
  <path class="papel" transform={`translate(${x} ${y})`} d={`M0 5a5 5 0 0 1 5-5h${w - 19}l14 14v${h - 19}a5 5 0 0 1-5 5H5a5 5 0 0 1-5-5z`} />
  <path class="linea" transform={`translate(${x} ${y})`} d={`M${w - 14} 0v9a5 5 0 0 0 5 5h9`} />
{/snippet}
{#snippet caja(x: number, y: number, w: number, h: number)}
  <rect class="suave" {x} {y} width={w} height={h} rx="2.5" />
{/snippet}

<svg class="dibujo" class:dibujo--lenguaje={lenguaje} width={ancho} height={(ancho * (lenguaje ? 48 : 104)) / (lenguaje ? 64 : 150)} viewBox={lenguaje ? "0 0 64 48" : "0 0 150 104"} fill="none" aria-hidden="true" focusable="false">
  {#if nombre === "documento"}
    {@render hoja(39, 8, 72, 88)}
    <g transform="translate(39 8)">
      {@render caja(10, 24, 20, 13)}
      {@render caja(42, 24, 20, 13)}
      <rect class="lleno" x="26" y="56" width="20" height="13" rx="3" />
      <path class="linea" d="M20 37v9h32v-9M36 46v10" />
    </g>
    <circle class="papel borde" cx="112" cy="84" r="15" />
    <path class="linea gruesa" d="M112 77v14M105 84h14" />
  {:else if nombre === "proyecto"}
    <g transform="rotate(-9 45 40)">{@render hoja(28, 12, 42, 52)}</g>
    <g transform="rotate(8 105 40)">{@render hoja(82, 10, 42, 52)}</g>
    {@render hoja(53, 4, 46, 56)}
    <path class="linea" d="M62 26h20M62 34h26" />
    <path class="papel borde" d="M22 50a5 5 0 0 1 5-5h28l8 8h60a5 5 0 0 1 5 5v35a5 5 0 0 1-5 5H27a5 5 0 0 1-5-5z" />
    <path class="linea gruesa" d="M75 68v18M66 77h18" />
  {:else if nombre === "archivo"}
    {@render hoja(39, 8, 72, 88)}
    <path class="linea" d="M51 32h26M51 42h40M51 52h32" />
    <path class="halo" d="M58 82h42M86 68l15 14-15 14" />
    <path class="linea flecha" d="M58 82h42M86 68l15 14-15 14" />
  {:else if nombre === "carpeta"}
    <path class="papel fondo" d="M24 20a6 6 0 0 1 6-6h28l9 10h47a6 6 0 0 1 6 6v12H24z" />
    <path class="papel" d="M37 42h98a4 4 0 0 1 4 5l-12 42a6 6 0 0 1-6 4H27a5 5 0 0 1-5-6l10-41a6 6 0 0 1 5-4z" />
    <path class="linea" d="M54 57v22h12M54 65h12" />
    <rect class="lleno" x="48" y="51" width="12" height="7" rx="2" />
    {@render caja(67, 61, 36, 8)}
    {@render caja(67, 75, 28, 8)}
  {:else if nombre === "dbml"}
    {@render caja(4, 6, 22, 26)}
    {@render caja(38, 16, 22, 26)}
    <path class="linea" d="M4 14h22M9 20h12M9 26h9M38 24h22M43 30h12M43 36h9M26 22h6v11h6" />
  {:else if nombre === "mermaid"}
    {@render caja(20, 3, 24, 11)}
    {@render caja(3, 34, 18, 11)}
    {@render caja(43, 34, 18, 11)}
    <path class="linea" d="M32 14v5M32 19l9 7-9 7-9-7zM23 26H12v8M41 26h11v8" />
  {:else if nombre === "plantuml"}
    {@render caja(4, 3, 16, 9)}
    {@render caja(24, 3, 16, 9)}
    {@render caja(44, 3, 16, 9)}
    <path class="linea discontinua" d="M12 12v33M32 12v33M52 12v33" />
    <path class="linea" d="M12 20h18M27 17l4 3-4 3M32 29h18M47 26l4 3-4 3M52 38H14M17 35l-4 3 4 3" />
  {:else if nombre === "diagrams"}
    {@render caja(6, 3, 20, 10)}
    {@render caja(38, 3, 20, 10)}
    <path class="linea discontinua" d="M16 13v32M48 13v32" />
    <path class="linea" d="M16 23h30M43 20l4 3-4 3M48 35H18M21 32l-4 3 4 3" />
  {:else}
    {@render caja(18, 16, 18, 16)}
    <circle class="linea" cx="8" cy="24" r="5" />
    <path class="linea" d="M13 24h5M36 24h4M47 17l7 7-7 7-7-7zM54 24h3" />
    <circle class="lleno" cx="60" cy="24" r="2.6" />
  {/if}
</svg>

<style>
  .dibujo {
    --trazo: var(--ficha);
    display: block;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .dibujo--lenguaje {
    --trazo: currentColor;
  }
  .papel {
    fill: var(--surface-raised);
  }
  .fondo {
    opacity: 0.72;
  }
  .linea,
  .borde {
    stroke: var(--trazo);
    stroke-width: 2.2;
  }
  .borde,
  .gruesa {
    stroke-width: 3;
  }
  .flecha {
    stroke-width: 4.5;
  }
  .halo {
    stroke: var(--surface-raised);
    stroke-width: 11;
  }
  .discontinua {
    stroke-dasharray: 3 4;
  }
  .suave {
    fill: var(--trazo);
    fill-opacity: 0.2;
    stroke: var(--trazo);
    stroke-width: 2.2;
  }
  .lleno {
    fill: var(--trazo);
  }
</style>
