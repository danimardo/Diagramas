<script lang="ts">
  // 017 · Zona del lienzo que aún no se ha cargado: patrón y texto (UI-SPEC). El
  // texto forma parte del patrón para que se lea en cualquier parte de la zona.
  import type { NodeProps } from "@xyflow/svelte";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  let props: NodeProps = $props();
  const t = usarTraductor().t;
  const patron = $props.id();
</script>

<svg class="zona" role="img" aria-label={t("rendimiento.zona")} data-zona-sin-cargar={props.id}>
  <defs>
    <pattern id={patron} width="480" height="160" patternUnits="userSpaceOnUse">
      <path d="M0 160 L160 0 M160 160 L320 0 M320 160 L480 0" />
      <text x="16" y="28">{t("rendimiento.zona")}</text>
    </pattern>
  </defs>
  <rect width="100%" height="100%" fill="url(#{patron})" />
</svg>

<style>
  .zona {
    display: block;
    width: 100%;
    height: 100%;
    pointer-events: none;
  }
  rect {
    stroke: var(--border-strong);
    stroke-dasharray: var(--space-2);
  }
  path {
    stroke: var(--border);
  }
  text {
    fill: var(--text-secondary);
    font-size: var(--text-body-size);
  }
</style>
