<script lang="ts">
  // Comparación entre dos orígenes (015 T015, UI-SCR-003, RF-062a/d). La lista
  // y el mapa muestran las mismas diferencias, distinguibles sin color: cada
  // tipo lleva texto y símbolo. Elegir una la resalta en ambos. Vincular dos
  // columnas se hace solo con teclado (dos selectores y un botón).
  import { untrack } from "svelte";
  import { Button, Input, Select } from "../../design-system";
  import type { ComparacionCmp, Correspondencia, DiferenciaCmp, OrigenRef } from "../../shared/contratos-migraciones";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import type { PuertosMigraciones } from "../../shared/puertos-migraciones";
  import GraficoParalelo from "./GraficoParalelo.svelte";
  import { SIMBOLO } from "./grafico";
  import ActualizarModelo from "./ActualizarModelo.svelte";
  import ResumenMigracion from "./ResumenMigracion.svelte";

  interface Props {
    puertos: PuertosMigraciones;
    proyectoId: string;
    origen: OrigenRef;
    destino: OrigenRef;
    /** Importación original: compara a tres bandas (RF-060). */
    base?: OrigenRef | undefined;
    /** Dos vistas guardadas del mismo modelo, en vez de dos orígenes (RF-062a). */
    vistas?: { documentoId: string; a: string; b: string } | undefined;
    elegirDestino?: ((nombre: string) => Promise<string | null>) | undefined;
    onPreparar?: (comparacionId: string) => void;
    onComparada?: (comparacionId: string) => void;
    /** Al volver a verse, recoge lo que se haya aplicado desde la biblioteca. */
    visible?: boolean;
    /** Comparación guardada: se reabre sin fuentes y solo para consultarla (RF-062j). */
    guardada?: string | undefined;
    onGuardada?: () => void;
  }
  let { puertos, proyectoId, origen, destino, base, vistas, elegirDestino, onPreparar, onComparada, visible = true, guardada, onGuardada }: Props = $props();
  const t = usarTraductor().t;

  let datos = $state<ComparacionCmp | null>(null);
  let elegida = $state<string | null>(null);
  let error = $state<string | null>(null);
  let vinculado = $state("");
  let propuestas = $state<Correspondencia[]>([]);
  let filtro = $state("");
  let manual = $state<Record<string, string>>({});
  let marcados = $state<Record<string, boolean>>({});
  let exportado = $state("");
  /** El modelo ya no es el comparado (RF-060b): no se prepara desde aquí. */
  let modeloCambiado = $state(false);
  let vez = $state(0);
  const delCatalogo = $derived((datos?.resumenMigracion ?? []).filter((c) => c.consecuencia === "solo-modelo"));
  const seleccionados = $derived(datos?.conflictos.filter((c) => marcados[c.id]).map((c) => c.id) ?? []);
  const TIPOS = ["alta", "baja", "cambio", "renombrado"] as const;
  const visibles = $derived(datos?.diferencias.filter((d) => !filtro || d.tipo === filtro) ?? []);
  const rotulo = (d: DiferenciaCmp) => (d.elementoTipo === "tabla" || !d.tabla ? d.nombre : `${d.tabla.replace(/^tabla:/, "")}.${d.nombre}`);
  // Se vincula una baja con un alta del mismo tipo (tabla con tabla, columna con columna).
  const vinculables = (tipo: string) => datos?.diferencias.filter((d) => d.tipo === tipo && (d.elementoTipo === "tabla" || d.elementoTipo === "columna")) ?? [];
  let colOrigen = $state("");
  let colDestino = $state("");
  const bajas = $derived(vinculables("baja"));
  const altas = $derived(vinculables("alta").filter((d) => !colOrigen || d.elementoTipo === bajas.find((x) => x.objeto === colOrigen)?.elementoTipo));

  const titulos = $derived({
    antes: t(vistas || datos?.informe ? "cmpr.vistas.a" : base || datos?.resumenMigracion ? "cmpr.grafico.baseDatos" : "cmpr.grafico.actual"),
    despues: t(vistas || datos?.informe ? "cmpr.vistas.b" : "cmpr.grafico.modelo"),
  });

  const fallo = (e: unknown) => (error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO");
  const pedir = (id: string, x: { accion: "listar" | "confirmar" | "pendiente" | "enlazar"; diferenciaId?: string; origen?: string; destino?: string }) =>
    puertos.comparacion.correspondencias({ proyectoId, comparacionId: id, ...x });
  // Las correspondencias y la migración son de la comparación de dos lados.
  const simple = $derived(!base && !vistas && !guardada);
  let entrada = $state<{ nombre: string; creada: string } | null>(null);
  let nombre = $state("");
  let aviso = $state("");
  $effect(() => {
    void vez;
    if (guardada) {
      void puertos.comparacion
        .abrir(proyectoId, guardada)
        .then((g) => {
          entrada = g;
          datos = g.comparacion;
        })
        .catch(fallo);
      return;
    }
    void (vistas ? puertos.comparacion.compararVistas(proyectoId, vistas.documentoId, vistas.a, vistas.b) : puertos.comparacion.comparar(proyectoId, origen, destino, base))
      .then(async (c) => {
        datos = c;
        if (vistas) return;
        onComparada?.(c.id);
        if (simple) propuestas = (await pedir(c.id, { accion: "listar" })).propuestas;
      })
      .catch(fallo);
  });
  async function refrescar() {
    // Una comparación de vistas no cambia desde la biblioteca.
    if (!datos || vistas || guardada) return;
    const id = datos.id;
    datos = await puertos.comparacion.resolver(id, [], "pendiente");
    if (!simple) return;
    propuestas = (await pedir(id, { accion: "listar" })).propuestas;
  }
  $effect(() => {
    if (visible) untrack(() => void refrescar().catch(fallo));
  });

  async function guardar() {
    if (!datos) return;
    error = null;
    try {
      await puertos.comparacion.guardar(proyectoId, datos.id, nombre);
      aviso = t("cmpr.guardada.hecha");
      nombre = "";
      onGuardada?.();
    } catch (e) {
      fallo(e);
    }
  }
  async function vincular() {
    const o = bajas.find((d) => d.objeto === colOrigen);
    const d = altas.find((x) => x.objeto === colDestino);
    if (!datos || !o || !d) return;
    error = null;
    try {
      await pedir(datos.id, { accion: "enlazar", origen: o.objeto, destino: d.objeto });
      vinculado = t("cmpr.vinculado", { origen: rotulo(o), destino: rotulo(d) });
      colOrigen = colDestino = "";
      await refrescar();
    } catch (e) {
      fallo(e);
    }
  }
  async function decidir(p: Correspondencia, accion: "confirmar" | "pendiente") {
    if (!datos || !p.diferenciaId) return;
    error = null;
    try {
      await pedir(datos.id, { accion, diferenciaId: p.diferenciaId });
      await refrescar();
    } catch (e) {
      fallo(e);
    }
  }
  async function resolver(ids: string[], resolucion: string, valor?: string) {
    if (!datos) return;
    error = null;
    try {
      datos = await puertos.comparacion.resolver(datos.id, ids, resolucion, valor);
      marcados = {};
    } catch (e) {
      fallo(e);
    }
  }
  async function exportar() {
    if (!vistas || !elegirDestino) return;
    error = null;
    exportado = "";
    try {
      const ruta = await elegirDestino("comparacion-vistas.txt");
      if (!ruta) return;
      await puertos.comparacion.compararVistas(proyectoId, vistas.documentoId, vistas.a, vistas.b, ruta);
      exportado = t("cmpr.vistas.exportado");
    } catch (e) {
      fallo(e);
    }
  }
</script>

<section class="comparador" aria-label={t("cmpr.titulo")}>
  <h2>{t("cmpr.titulo")}</h2>
  {#if datos}
    {#if entrada}<p role="note">{t("cmpr.guardada.consulta", { nombre: entrada.nombre, fecha: new Date(entrada.creada).toLocaleString() })}</p>{/if}
    <p role="note">{t("cmpr.alcance")}</p>
    {#if datos.noComparados?.length}
      <h3 id="cmpr-no-comparado">{t("cmpr.noComparado")}</h3>
      <ul aria-labelledby="cmpr-no-comparado">
        {#each datos.noComparados as a (a)}<li>{t(`cmpr.noComparado.${a}` as "cmpr.noComparado.vistas")}</li>{/each}
      </ul>
    {/if}
    {#if datos.sinDiferencias}<p role="status">{t("cmpr.sinDiferencias")}</p>{/if}
    <label class="filtro">{t("cmpr.filtro")}
      <Select bind:value={filtro}>
        <option value="">{t("cmpr.filtro.todos", { n: String(datos.diferencias.length) })}</option>
        {#each TIPOS as f (f)}<option value={f}>{t(`cmpr.tipo.${f}`)} ({datos.diferencias.filter((d) => d.tipo === f).length})</option>{/each}
        {#if datos.conflictos.length}<option value="conflicto">{t("cmpr.tipo.conflicto")} ({datos.conflictos.length})</option>{/if}
      </Select>
    </label>
      <ul class="lista" aria-label={t("cmpr.lista")}>
        {#each visibles as d (d.id)}
          <li class:elegida={elegida === d.id}>
            <button type="button" aria-pressed={elegida === d.id} onclick={() => (elegida = d.id)}>
              <span aria-hidden="true" class="simbolo">{SIMBOLO[d.tipo as "alta"] ?? "?"}</span>
              <strong>{t(`cmpr.tipo.${d.tipo}` as "cmpr.tipo.alta")}</strong>
              {rotulo(d)}{d.aspecto ? ` · ${d.aspecto}: ${d.valorAntes ?? ""} → ${d.valorDespues ?? ""}` : ""}
              {#if d.origen}<span class="marca">{t(`cmpr.${d.origen}` as "cmpr.local")}</span>{/if}
            </button>
          </li>
        {/each}
      </ul>
    <GraficoParalelo {datos} {filtro} {elegida} {titulos} onElegir={(id) => (elegida = id)} />
    {#if datos.fueraDeVista?.length}
      <h3 id="cmpr-fuera">{t("cmpr.vistas.fuera")}</h3>
      <ul aria-labelledby="cmpr-fuera">
        {#each datos.fueraDeVista as n (n)}<li>{n}</li>{/each}
      </ul>
    {/if}
    {#if datos.sinConfirmar?.length}
      <h3 id="cmpr-sin-confirmar">{t("cmpr.vistas.sinConfirmar")}</h3>
      <ul aria-labelledby="cmpr-sin-confirmar">
        {#each datos.sinConfirmar as n (n)}<li>{n}</li>{/each}
      </ul>
    {/if}
    {#if datos.conflictos.length > 0}
      <h3>{t("cmpr.conflictos")}</h3>
      <ul class="conflictos" aria-label={t("cmpr.conflictos")}>
        {#each datos.conflictos as c (c.id)}
          <li>
            <label>{#if !guardada}<input type="checkbox" checked={marcados[c.id] ?? false} onchange={(e) => (marcados[c.id] = e.currentTarget.checked)} />{/if}
              {c.objeto} · {c.aspecto}: {t("cmpr.base")} {c.base} / {t("cmpr.local")} {c.local} / {t("cmpr.remoto")} {c.remoto}</label>
            {#if c.resolucion && c.resolucion !== "pendiente"}
              <span class="marca">{t(`cmpr.resolucion.${c.resolucion}` as "cmpr.resolucion.local")}{c.manual ? `: ${c.manual}` : ""}</span>
              {#if !guardada}<Button variant="secondary" onclick={() => resolver([c.id], "pendiente")}>{t("cmpr.dejarPendiente")}</Button>{/if}
            {:else if guardada}
              <span class="marca">{t("cmpr.pendiente")}</span>
            {:else}
              <span class="marca">{t("cmpr.pendiente")}</span>
              <Button variant="secondary" onclick={() => resolver([c.id], "local")}>{t("cmpr.usarLocal")}</Button>
              <Button variant="secondary" onclick={() => resolver([c.id], "remoto")}>{t("cmpr.usarRemoto")}</Button>
              <Input aria-label={t("cmpr.valorManual", { objeto: c.objeto })} value={manual[c.id] ?? ""} oninput={(e: Event) => (manual[c.id] = (e.currentTarget as HTMLInputElement).value)} />
              <Button variant="secondary" disabled={!manual[c.id]} onclick={() => resolver([c.id], "manual", manual[c.id])}>{t("cmpr.usarManual")}</Button>
            {/if}
          </li>
        {/each}
      </ul>
      {#if seleccionados.length > 0}
        <div class="acciones" role="group" aria-label={t("cmpr.seleccionados", { n: String(seleccionados.length) })}>
          <span>{t("cmpr.seleccionados", { n: String(seleccionados.length) })}</span>
          <Button variant="secondary" size="sm" onclick={() => resolver(seleccionados, "local")}>{t("cmpr.usarLocal")}</Button>
          <Button variant="secondary" size="sm" onclick={() => resolver(seleccionados, "remoto")}>{t("cmpr.usarRemoto")}</Button>
          <Button variant="secondary" size="sm" onclick={() => resolver(seleccionados, "pendiente")}>{t("cmpr.dejarPendiente")}</Button>
        </div>
      {/if}
    {/if}
    {#if propuestas.length > 0}
      <h3>{t("cmpr.propuestas")}</h3>
      <ul aria-label={t("cmpr.propuestas")}>
        {#each propuestas as p (p.diferenciaId)}
          <li>
            {p.origen.nombre} → {p.destino.nombre}
            <span class="marca">{t("cmpr.confianza", { nivel: t(`cmpr.confianza.${p.nivel}`) })}</span>
            {#if p.estado === "confirmada"}
              <span class="marca">{t("cmpr.confirmada")}</span>
              <Button variant="secondary" size="sm" onclick={() => decidir(p, "pendiente")}>{t("cmpr.dejarPendiente")}</Button>
            {:else}
              <span class="marca">{t("cmpr.pendiente")}</span>
              <Button variant="secondary" size="sm" onclick={() => decidir(p, "confirmar")}>{t("cmpr.confirmar")}</Button>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
    {#if simple}
      <fieldset class="vincular">
        <legend>{t("cmpr.vincular")}</legend>
        <label>{t("cmpr.colOrigen")}
          <Select bind:value={colOrigen}>
            <option value="">—</option>
            {#each bajas as o (o.objeto)}<option value={o.objeto}>{rotulo(o)}</option>{/each}
          </Select>
        </label>
        <label>{t("cmpr.colDestino")}
          <Select bind:value={colDestino}>
            <option value="">—</option>
            {#each altas as o (o.objeto)}<option value={o.objeto}>{rotulo(o)}</option>{/each}
          </Select>
        </label>
        <Button variant="secondary" onclick={vincular} disabled={!colOrigen || !colDestino}>{t("cmpr.vincularAccion")}</Button>
        <p role="status">{vinculado}</p>
      </fieldset>
      <div class="acciones">
        <Button onclick={() => datos && onPreparar?.(datos.id)}>{t("cmpr.preparar")}</Button>
      </div>
    {:else if guardada}
      {#if datos.resumenMigracion}<ResumenMigracion cambios={datos.resumenMigracion} />{/if}
    {:else if base}
      <ResumenMigracion cambios={datos.resumenMigracion ?? []} />
      {#if delCatalogo.length || modeloCambiado}
        <!-- Cambiar una resolución descarta la propuesta a la vista. -->
        {#key `${datos.id} ${delCatalogo.map((c) => `${c.id} ${c.aspecto ?? ""}`).join()}`}
          <ActualizarModelo
            {puertos}
            comparacionId={datos.id}
            onActualizada={() => (modeloCambiado = true)}
            onRecomparar={() => {
              modeloCambiado = false;
              vez++;
            }}
          />
        {/key}
      {/if}
      <div class="acciones">
        <Button disabled={modeloCambiado} onclick={() => datos && onPreparar?.(datos.id)}>{t("cmpr.preparar")}</Button>
      </div>
    {:else if elegirDestino}
      <div class="acciones">
        <Button variant="secondary" onclick={exportar}>{t("cmpr.vistas.exportar")}</Button>
        <p role="status">{exportado}</p>
      </div>
    {/if}
    {#if !guardada}
      <form class="acciones" onsubmit={(e) => { e.preventDefault(); if (nombre.trim()) void guardar(); }}>
        <label>{t("cmpr.guardada.nombre")} <Input value={nombre} maxlength={120} oninput={(e: Event) => (nombre = (e.currentTarget as HTMLInputElement).value)} /></label>
        <Button type="submit" variant="secondary" disabled={!nombre.trim()}>{t("cmpr.guardada.guardar")}</Button>
        <p role="status">{aviso}</p>
      </form>
    {/if}
  {/if}
  {#if error}<p role="alert">{error === "CMP-MODELO-CON-ERRORES" ? t("cmpr.error.modelo") : error === "CMP-SIN-IMPORTACION" ? t("cmpr.error.sinImportacion") : t("mig.error", { codigo: error })}</p>{/if}
</section>

<style>
  .comparador { display: grid; gap: var(--space-2); padding: var(--space-3); font-size: var(--text-body-size); }
  ul { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--space-1); }
  .lista { max-height: 30vh; overflow: auto; }
  li.elegida { outline: var(--focus-width) solid var(--focus); outline-offset: var(--focus-offset); }
  .lista button { font: inherit; text-align: left; background: none; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: var(--space-1) var(--space-2); color: inherit; cursor: pointer; width: 100%; }
  .lista button:focus-visible { outline: var(--focus-width) solid var(--focus); outline-offset: var(--focus-offset); }
  .simbolo { display: inline-block; min-width: 1.5ch; font-weight: 700; }
  .marca { border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: 0 var(--space-1); margin-left: var(--space-2); font-size: var(--text-body-sm-size); }
  .vincular { display: flex; gap: var(--space-2); align-items: end; flex-wrap: wrap; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); }
  .acciones, .filtro { display: flex; gap: var(--space-2); align-items: center; }
  @media (prefers-reduced-motion: reduce) { * { transition: none; animation: none; } }
</style>
