<script lang="ts">
  // 017 · Progreso de la carga por zonas del lienzo, con detener y continuar.
  // El avance va en una barra de progreso, no en una región viva: no se anuncia
  // cada lote (UX-A11Y-006).
  import { Button } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { CargaProgresiva } from "./carga.svelte";

  interface Props {
    carga: CargaProgresiva;
  }
  let { carga }: Props = $props();
  const t = usarTraductor().t;
  const datos = $derived({ n: String(carga.cargados), total: String(carga.total) });
  const texto = $derived(t(carga.detenida ? "rendimiento.cargaDetenida" : "rendimiento.carga", datos));
</script>

{#if !carga.completa}
  <div class="carga" data-carga={carga.detenida ? "detenida" : "en-curso"}>
    <progress value={carga.cargados} max={carga.total} aria-label={texto}></progress>
    <span aria-hidden="true">{texto}</span>
    <Button variant="secondary" size="sm" onclick={() => (carga.detenida ? carga.reanudar() : carga.detener())}>
      {t(carga.detenida ? "rendimiento.continuar" : "rendimiento.detener")}
    </Button>
  </div>
{/if}

<style>
  .carga {
    position: absolute;
    left: var(--space-3);
    bottom: var(--space-3);
    z-index: 5;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-1) var(--space-2);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--surface-raised);
    color: var(--text-primary);
    font-size: var(--text-body-sm-size);
  }
</style>
