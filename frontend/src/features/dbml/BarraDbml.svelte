<script lang="ts">
  // 006 · Avisos de la vista ER sobre el lienzo: previsualización, error y
  // vista dinámica desactualizada. Sus controles están en la cinta (005 RF-152).
  import { Button } from "../../design-system";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import type { EstadoDbml } from "./estado.svelte";

  interface Props {
    dbml: EstadoDbml;
    soloLectura?: boolean;
  }
  let { dbml, soloLectura = false }: Props = $props();
  const t = usarTraductor().t;

  const nombreVista = (id: string) => dbml.vistas.find((v) => v.id === id)?.nombre ?? "";
</script>

<div class="dbml" role="group" aria-label={t("dbml.barra")} data-region="dbml-barra">
  <div class="dbml__avisos" role="status">
    {#if dbml.enPrevisualizacion}
      <span data-estado="previsualizacion">{t("dbml.previa.banda", { n: dbml.previsualizadas.size })}</span>
    {:else if dbml.error}
      <span data-estado="error" data-codigo={dbml.error.codigo}>{t("dbml.error", { codigo: dbml.error.codigo })}</span>
    {/if}
  </div>

  {#if dbml.diferencias && dbml.vistaActiva}
    <div class="dbml__dif" role="region" aria-label={t("dbml.diferencias.titulo", { nombre: nombreVista(dbml.vistaActiva) })} data-estado="vista-desactualizada">
      <strong>{t("dbml.diferencias.titulo", { nombre: nombreVista(dbml.vistaActiva) })}</strong>
      {#if dbml.diferencias.altas.length > 0}<span data-dif="altas">{t("dbml.diferencias.altas", { tablas: dbml.diferencias.altas.map((x) => x.replace(/^tabla:/, "")).join(", ") })}</span>{/if}
      {#if dbml.diferencias.bajas.length > 0}<span data-dif="bajas">{t("dbml.diferencias.bajas", { tablas: dbml.diferencias.bajas.map((x) => x.replace(/^tabla:/, "")).join(", ") })}</span>{/if}
      <Button variant="primary" size="sm" disabled={soloLectura} onclick={() => void dbml.aceptarDiferencias()}>{t("dbml.diferencias.incorporar")}</Button>
      <Button variant="secondary" size="sm" onclick={() => dbml.descartarDiferencias()}>{t("dbml.diferencias.descartar")}</Button>
    </div>
  {/if}
</div>

<style>
  .dbml {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    padding: 0 var(--space-2);
  }
  .dbml__avisos {
    min-height: var(--space-4);
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .dbml__dif {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-1) var(--space-2);
    border: 1px solid var(--status-warning);
    border-radius: var(--radius-sm);
  }
</style>
