<script lang="ts">
  // 006 · Barra de la vista ER (UI-DEC-009, UI-SPEC T1, T2 y T4): nivel de
  // detalle, vista de trabajo y vistas guardadas, indicadores y sugeridas, la
  // leyenda de los tres trazos y los avisos de previsualización y de vista
  // dinámica desactualizada. Todo operable con teclado.
  import { Button } from "../../design-system";
  import { NIVELES_DETALLE } from "../../shared/contratos-modelo";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import MenuBarra from "../lienzo/MenuBarra.svelte";
  import type { EstadoDbml } from "./estado.svelte";

  interface Props {
    dbml: EstadoDbml;
    soloLectura?: boolean;
  }
  let { dbml, soloLectura = false }: Props = $props();
  const t = usarTraductor().t;

  const opcionesDetalle = $derived([
    { id: "auto", texto: `${t("dbml.detalle.auto")}${dbml.niveles.global === null ? " ✓" : ""}` },
    ...NIVELES_DETALLE.map((n) => ({ id: n, texto: `${t(`dbml.nivel.${n}` as ClaveTexto)}${dbml.niveles.global === n ? " ✓" : ""}` })),
  ]);

  const nombreVista = (id: string) => dbml.vistas.find((v) => v.id === id)?.nombre ?? "";
  function alElegirVista(id: string) {
    if (id === "") dbml.volverAlModelo();
    else void dbml.abrirVista(id);
  }
</script>

<div class="dbml" role="group" aria-label={t("dbml.barra")} data-region="dbml-barra">
  <div class="dbml__fila">
    <MenuBarra id="dbml-detalle" etiqueta={t("dbml.detalle")} opciones={opcionesDetalle} onElegir={(id) => dbml.fijarNivelGlobal(id === "auto" ? null : (id as (typeof NIVELES_DETALLE)[number]))} />
    <label class="dbml__vista">
      <span>{t("dbml.vista")}</span>
      <select aria-label={t("dbml.vista")} value={dbml.vistaActiva ?? ""} onchange={(e) => alElegirVista(e.currentTarget.value)}>
        <option value="">{t("dbml.vista.modelo")}</option>
        {#each dbml.vistas as v (v.id)}
          <option value={v.id}>{v.desactualizada ? t("dbml.vista.desactualizada", { nombre: v.nombre }) : v.nombre}</option>
        {/each}
      </select>
    </label>
    <Button variant="secondary" size="sm" disabled={soloLectura} onclick={() => (dbml.dialogoVista = true)}>{t("dbml.vista.guardar")}</Button>
    <Button variant="secondary" size="sm" disabled={dbml.tablasVista === null} onclick={() => dbml.volverAlModelo()}>{t("dbml.vista.volver")}</Button>
    <Button variant="secondary" size="sm" aria-pressed={!dbml.ocultarIndicadores} onclick={() => (dbml.ocultarIndicadores = !dbml.ocultarIndicadores)}>{t("dbml.indicadores")}</Button>
    <Button variant="secondary" size="sm" aria-pressed={!dbml.ocultarSugeridas} onclick={() => (dbml.ocultarSugeridas = !dbml.ocultarSugeridas)}>{t("dbml.sugeridas")}</Button>
    {#if dbml.vistasBd.length > 0}
      <Button variant="secondary" size="sm" aria-pressed={!dbml.ocultarVistasBd} onclick={() => (dbml.ocultarVistasBd = !dbml.ocultarVistasBd)}>{t("dbml.vistabd.mostrar")}</Button>
    {/if}
    <ul class="dbml__leyenda" aria-label={t("dbml.leyenda")}>
      {#each [["fisica", ""], ["logica", "10 6"], ["sugerida", "2 5"], ...(dbml.vistasBd.length > 0 ? [["vista", "12 4 2 4"]] : [])] as [tipo, trazo] (tipo)}
        <li data-trazo={tipo}>
          <svg width="28" height="8" aria-hidden="true"><line x1="0" y1="4" x2="28" y2="4" stroke="currentColor" stroke-width="2" stroke-dasharray={trazo} /></svg>
          <span>{t(`dbml.leyenda.${tipo}` as ClaveTexto)}</span>
        </li>
      {/each}
    </ul>
  </div>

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
    padding: var(--space-1) var(--space-2);
    border-bottom: 1px solid var(--border);
  }
  .dbml__fila {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
  .dbml__vista {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
  }
  .dbml__leyenda {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    margin: 0;
    padding: 0;
    list-style: none;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .dbml__leyenda li {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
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
