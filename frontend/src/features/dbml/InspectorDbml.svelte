<script lang="ts">
  // 006 · Inspector de la vista ER (UI-DEC-009 B): nivel de detalle de la tabla
  // seleccionada, exploración de relaciones con previsualización, relacionadas
  // fuera de la vista y decisión sobre una relación sugerida. Los parámetros
  // viven aquí y el lienzo dibuja las candidatas atenuadas.
  import { Button } from "../../design-system";
  import { DIRECCIONES, NIVELES_DETALLE, TIPOS_RELACION, type Direccion, type NivelDetalle, type TipoRelacionModelo } from "../../shared/contratos-modelo";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import type { EstadoDbml } from "./estado.svelte";
  import { idsTablas } from "./modelo";
  import PanelLinaje from "./PanelLinaje.svelte";

  interface Props {
    dbml: EstadoDbml;
    soloLectura?: boolean;
  }
  let { dbml, soloLectura = false }: Props = $props();
  const t = usarTraductor().t;

  const nombreTabla = (id: string) => dbml.completa?.elementos.find((e) => e.id === id)?.etiqueta ?? id.replace(/^tabla:/, "");
  const ids = $derived(dbml.seleccion.ids);
  const tabla = $derived(ids.length === 1 && dbml.completa && idsTablas(dbml.completa).includes(ids[0]!) ? ids[0]! : null);
  const sugerencia = $derived(dbml.sugerencias.find((s) => ids.includes(s.id)));
  const logica = $derived(dbml.logicas.find((l) => ids.includes(l.id)));
  const ausentesTabla = $derived(tabla ? dbml.ausentesDe(tabla) : []);
  const esquemas = $derived([...new Set((dbml.completa ? idsTablas(dbml.completa) : []).map((id) => id.slice("tabla:".length).split(".")[0]!))].sort());  
  const propia = $derived(tabla ? dbml.niveles.porTabla[tabla] : undefined);
  const explorando = $derived(dbml.exploracion.activa);
  // 014 RF-057b: linaje de una tabla, una vista de la base o una columna de cualquiera.
  const conLinaje = $derived(dbml.vistasBd.length > 0 && ids.length === 1 && /^(tabla|vista|vista-materializada|columna):/.test(ids[0]!) ? ids[0]! : null);

  // El texto del nodo va traducido.
  $effect(() => {
    dbml.textoVistaBd = (m) => t(m ? "dbml.vistabd.materializada" : "dbml.vistabd.vista");
  });

  function alTeclear(e: KeyboardEvent) {
    if (e.key === "Escape" && !e.defaultPrevented && dbml.enPrevisualizacion) {
      e.preventDefault();
      dbml.cancelarExploracion();
    }
  }
  function alternar<T extends string>(lista: T[], v: T): T[] {
    return lista.includes(v) ? lista.filter((x) => x !== v) : [...lista, v];
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<section class="idbml" aria-label={t("dbml.panel")} data-seccion="dbml" onkeydown={alTeclear}>
  <h2 class="idbml__titulo">{t("dbml.panel")}</h2>

  {#if tabla}
    <section aria-label={t("dbml.tabla.titulo")} data-bloque="nivel">
      <h3>{t("dbml.tabla.titulo")}: {nombreTabla(tabla)}</h3>
      <label class="idbml__campo">
        <span>{t("dbml.tabla.nivel")}</span>
        <select
          aria-label={t("dbml.tabla.nivel")}
         
          value={propia?.nivel ?? "completo"}
          onchange={(e) => dbml.fijarNivelTabla(tabla, e.currentTarget.value as NivelDetalle, propia?.fijada ?? false)}
        >
          {#each NIVELES_DETALLE as n (n)}<option value={n}>{t(`dbml.nivel.${n}` as ClaveTexto)}</option>{/each}
        </select>
      </label>
      <label class="idbml__check">
        <input type="checkbox" checked={propia?.fijada ?? false} onchange={(e) => dbml.fijarNivelTabla(tabla, propia?.nivel ?? "completo", e.currentTarget.checked)} />
        <span>{t("dbml.tabla.fijar")}</span>
      </label>
    </section>

    <section aria-label={t("dbml.explorar.titulo")} data-bloque="exploracion">
      <h3>{t("dbml.explorar.titulo")}</h3>
      {#if !explorando}
        <Button variant="secondary" size="sm" onclick={() => void dbml.explorar(tabla)}>{t("dbml.explorar.accion")}</Button>
        {#if dbml.ramaDe(tabla).length > 0}
          <Button variant="secondary" size="sm" onclick={() => dbml.contraerRama(tabla)}>{t("dbml.explorar.contraer", { n: dbml.ramaDe(tabla).length })}</Button>
        {/if}
      {/if}
    </section>

    {#if !explorando}
      <section aria-label={t("dbml.ausentes.titulo")} data-bloque="ausentes">
        <h3>{t("dbml.ausentes.titulo")}</h3>
        {#if ausentesTabla.length === 0}
          <p class="idbml__vacio">{t("dbml.ausentes.ninguna")}</p>
        {:else}
          <ul class="idbml__lista">
            {#each ausentesTabla as a (a)}
              {@const nombre = nombreTabla(a)}
              <li>
                <span class="idbml__nombre">{nombre}</span>
                <Button variant="secondary" size="sm" aria-pressed={dbml.previsualizadas.has(a)} onclick={() => (dbml.previsualizadas.has(a) ? dbml.descartarPrevia(a) : dbml.previsualizarTabla(a, tabla))}>{t("dbml.ausentes.previsualizar", { tabla: nombre })}</Button>
                <Button variant="secondary" size="sm" onclick={() => { dbml.previsualizarTabla(a, tabla); void dbml.incorporar(); }}>{t("dbml.ausentes.incorporar", { tabla: nombre })}</Button>
                {#each dbml.vistasQueContienen(a) as v (v.id)}
                  <Button variant="secondary" size="sm" onclick={() => void dbml.abrirVista(v.id)}>{t("dbml.ausentes.ir", { vista: v.nombre, tabla: nombre })}</Button>
                {/each}
              </li>
            {/each}
          </ul>
        {/if}
      </section>
    {/if}
  {/if}

  {#if dbml.vistasBd.length > 0}
    <section aria-label={t("dbml.vistabd.titulo")} data-bloque="vistas-bd">
      <h3>{t("dbml.vistabd.titulo")}</h3>
      <ul class="idbml__lista">
        {#each dbml.vistasBd as v (v.id)}
          <li>
            <Button variant="secondary" size="sm" aria-pressed={ids.includes(v.id)} onclick={() => dbml.seleccion.fijar([v.id])}>{v.esquema}.{v.nombre}</Button>
          </li>
        {/each}
      </ul>
    </section>
  {/if}
  {#if conLinaje}
    <PanelLinaje {dbml} elemento={conLinaje} />
  {/if}

  {#if explorando}
    <section aria-label={t("dbml.explorar.titulo")} data-bloque="parametros">
      <h3>{t("dbml.explorar.desde", { tabla: nombreTabla(dbml.exploracion.origen) })}</h3>
      <label class="idbml__campo">
        <span>{t("dbml.explorar.profundidad")}</span>
        <select aria-label={t("dbml.explorar.profundidad")} value={String(dbml.exploracion.profundidad)} onchange={(e) => void dbml.ajustarExploracion({ profundidad: Number(e.currentTarget.value) })}>
          {#each [1, 2, 3, 4, 5, 6, 7, 8, 9, 10] as n (n)}<option value={String(n)}>{n}</option>{/each}
        </select>
      </label>
      <fieldset class="idbml__grupo">
        <legend>{t("dbml.explorar.direccion")}</legend>
        {#each DIRECCIONES as d (d)}
          <label><input type="radio" name="dbml-direccion" value={d} checked={dbml.exploracion.direccion === d} onchange={() => void dbml.ajustarExploracion({ direccion: d as Direccion })} /> {t(`dbml.dir.${d}` as ClaveTexto)}</label>
        {/each}
      </fieldset>
      <fieldset class="idbml__grupo">
        <legend>{t("dbml.explorar.tipos")}</legend>
        {#each TIPOS_RELACION as r (r)}
          <label><input type="checkbox" checked={dbml.exploracion.tipos.includes(r)} onchange={() => void dbml.ajustarExploracion({ tipos: alternar<TipoRelacionModelo>(dbml.exploracion.tipos, r) })} /> {t(`dbml.tipo.${r}` as ClaveTexto)}</label>
        {/each}
      </fieldset>
      {#if esquemas.length > 1}
        <fieldset class="idbml__grupo">
          <legend>{t("dbml.explorar.esquemas")}</legend>
          {#each esquemas as s (s)}
            <label><input type="checkbox" checked={dbml.exploracion.esquemas.includes(s)} onchange={() => void dbml.ajustarExploracion({ esquemas: alternar(dbml.exploracion.esquemas, s) })} /> {s}</label>
          {/each}
        </fieldset>
      {/if}

      <div role="status" class="idbml__estado" data-estado="resultado-exploracion">
        {#if dbml.error}
          {t("dbml.error", { codigo: dbml.error.codigo })}
        {:else if dbml.previsualizadas.size === 0}
          {t("dbml.explorar.vacio")}
        {:else}
          {t("dbml.explorar.nuevas", { n: dbml.previsualizadas.size })}
        {/if}
        {#if dbml.ciclo}<span data-estado="ciclo"> · {t("dbml.explorar.ciclo", { tabla: nombreTabla(dbml.ciclo) })}</span>{/if}
      </div>

      {#if dbml.previsualizadas.size > 0}
        <ul class="idbml__lista" aria-label={t("dbml.explorar.candidatas")}>
          {#each [...dbml.previsualizadas] as c (c)}
            <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
            <li tabindex="0" aria-label={t("dbml.explorar.candidata", { nombre: nombreTabla(c) })} data-candidata={c}>{nombreTabla(c)}</li>
          {/each}
        </ul>
      {/if}
      <div class="idbml__acciones">
        <Button variant="primary" size="sm" disabled={dbml.previsualizadas.size === 0} onclick={() => void dbml.incorporar()}>{t("dbml.explorar.incorporar")}</Button>
        <Button variant="secondary" size="sm" onclick={() => dbml.cancelarExploracion()}>{t("dbml.explorar.cancelar")} (Esc)</Button>
        <Button variant="secondary" size="sm" disabled={soloLectura} onclick={() => (dbml.dialogoVista = true)}>{t("dbml.vista.guardar")}</Button>
      </div>
    </section>
  {:else if dbml.previsualizadas.size > 0}
    <div class="idbml__acciones">
      <Button variant="primary" size="sm" onclick={() => void dbml.incorporar()}>{t("dbml.explorar.incorporar")}</Button>
      <Button variant="secondary" size="sm" onclick={() => dbml.cancelarExploracion()}>{t("dbml.explorar.cancelar")} (Esc)</Button>
    </div>
  {/if}

  {#if sugerencia}
    <section aria-label={t("dbml.sug.titulo")} data-bloque="sugerencia">
      <h3>{t("dbml.sug.titulo")}</h3>
      <p>{t("dbml.sug.relacion", { origen: `${nombreTabla(sugerencia.origen.tabla)}.${sugerencia.origen.columnas.join(",")}`, destino: `${nombreTabla(sugerencia.destino.tabla)}.${sugerencia.destino.columnas.join(",")}` })}</p>
      <p data-testid="motivo-sugerencia">{t("dbml.sug.motivo", { motivo: ["nombre-tabla-id", "nombre-id-tabla", "nombre-singular-id"].includes(sugerencia.motivo) ? t(`dbml.motivo.${sugerencia.motivo}` as ClaveTexto) : sugerencia.motivo })}</p>
      <p class="idbml__vacio">{t("dbml.sug.nota")}</p>
      {#if !soloLectura}
        <div class="idbml__acciones">
          <Button variant="primary" size="sm" onclick={() => void dbml.decidir(sugerencia.id, "aceptar")}>{t("dbml.sug.aceptar")}</Button>
          <Button variant="secondary" size="sm" onclick={() => void dbml.decidir(sugerencia.id, "rechazar")}>{t("dbml.sug.rechazar")}</Button>
          <Button variant="secondary" size="sm" onclick={() => void dbml.decidir(sugerencia.id, "ocultar")}>{t("dbml.sug.ocultar")}</Button>
        </div>
      {/if}
    </section>
  {:else if logica}
    <section aria-label={t("dbml.logica.titulo")} data-bloque="logica">
      <h3>{t("dbml.logica.titulo")}</h3>
      <p>{t("dbml.sug.relacion", { origen: `${nombreTabla(logica.origen.tabla)}.${logica.origen.columnas.join(",")}`, destino: `${nombreTabla(logica.destino.tabla)}.${logica.destino.columnas.join(",")}` })}</p>
      <p class="idbml__vacio">{t("dbml.logica.nota")}</p>
    </section>
  {/if}
</section>

<style>
  .idbml {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-2);
    border-top: 1px solid var(--border);
  }
  .idbml__titulo {
    margin: 0;
    font-size: var(--text-body-size);
  }
  h3 {
    margin: 0 0 var(--space-1);
    font-size: var(--text-body-sm-size);
    color: var(--text-secondary);
  }
  .idbml__campo,
  .idbml__check {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .idbml__grupo {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    border: 0;
    margin: 0;
    padding: 0;
  }
  .idbml__grupo legend {
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .idbml__lista {
    margin: 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: var(--space-1);
  }
  .idbml__lista li {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1);
  }
  .idbml__lista li[data-candidata] {
    border: var(--focus-width) dashed var(--border);
    border-radius: var(--radius-sm);
    padding: 0 var(--space-2);
  }
  .idbml__lista li[data-candidata]:focus-visible {
    outline: var(--focus-width) solid var(--focus);
  }
  .idbml__nombre {
    font-weight: 600;
  }
  .idbml__acciones {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
  }
  .idbml__vacio,
  .idbml__estado {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
</style>
