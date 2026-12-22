<script lang="ts">
  // Avisos del actualizador en la banda (UI-DEC-016): firma inválida, sin red
  // o sin espacio. Una firma inválida nunca deja indicador de «lista».
  import { Alert } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { EstadoDistribucion } from "./distribucion.svelte";

  interface Props {
    estado: EstadoDistribucion;
  }

  let { estado }: Props = $props();
  const t = usarTraductor().t;
  const a = $derived(estado.actualizacion);
  const r = $derived(estado.restauracion);
</script>

{#if r?.hay}
  <Alert tone="info" title={t("act.restaurado.titulo")} dismissible onDismiss={() => estado.descartarRestauracion()} closeLabel={t("act.restaurado.cerrar")}>
    {t("act.restaurado.texto", { fallida: r.versionFallida ?? "", restaurada: r.versionRestaurada ?? "" })}
  </Alert>
{/if}

{#if a?.estado === "fallo" && a.error === "ACT-FIRMA"}
  <Alert tone="danger" title={t("act.firma.titulo")}>{t("act.firma.texto")}</Alert>
{:else if a?.estado === "fallo" && a.error === "ACT-RED"}
  <Alert tone="warning">{t("act.red")}</Alert>
{:else if a?.estado === "fallo" && a.error === "ACT-ESPACIO"}
  <Alert tone="warning">{t("act.espacio")}</Alert>
{/if}
