<script lang="ts">
  // 017 · Indicador del modo de rendimiento en UI-REG-010: texto, motivo en la
  // información emergente y, al pulsarlo, qué se reduce (UI-TEST-051). Vive en
  // la región viva de la barra de estado, que lo anuncia una vez al aparecer.
  import { Button, Dialog, Icon, Tooltip } from "../../design-system";
  import type { ModoRendimiento } from "../../shared/contratos-rendimiento";
  import { usarTraductor } from "../../shared/i18n/index.svelte";

  interface Props {
    modo: ModoRendimiento;
  }
  let { modo }: Props = $props();
  const t = usarTraductor().t;
  let abierto = $state(false);
  const motivo = $derived(modo.motivo ? t(`rendimiento.motivo.${modo.motivo}`) : "");
</script>

{#if modo.activo}
  <Tooltip nombre={t("rendimiento.titulo")} frase={motivo}>
    {#snippet children(globo)}
      <button type="button" class="indicador" data-indicador="rendimiento" aria-haspopup="dialog" {...globo} onclick={() => (abierto = true)}>
        <Icon name="info" />{t("rendimiento.titulo")}
      </button>
    {/snippet}
  </Tooltip>
  <Dialog bind:open={abierto} title={t("rendimiento.titulo")} closeLabel={t("acerca.cerrar")} size="md">
    <p>{motivo} {t("rendimiento.explicacion")}</p>
    <ul>
      <li>{t("rendimiento.reduce.efectos")}</li>
      <li>{t("rendimiento.reduce.zonas")}</li>
      <li>{t("rendimiento.reduce.detalle")}</li>
    </ul>
    <p>{t("rendimiento.conserva")}</p>
    <div class="acciones"><Button variant="secondary" onclick={() => (abierto = false)}>{t("acerca.cerrar")}</Button></div>
  </Dialog>
{/if}

<style>
  .indicador {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    cursor: pointer;
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    margin-top: var(--space-4);
  }
</style>
