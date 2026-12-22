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

  interface Props {
    puertos: PuertosMigraciones;
    proyectoId: string;
    origen: OrigenRef;
    destino: OrigenRef;
    onPreparar?: (comparacionId: string) => void;
    onComparada?: (comparacionId: string) => void;
    /** Al volver a verse, recoge lo que se haya aplicado desde la biblioteca. */
    visible?: boolean;
  }
  let { puertos, proyectoId, origen, destino, onPreparar, onComparada, visible = true }: Props = $props();
  const t = usarTraductor().t;

  const SIMBOLO: Record<string, string> = { alta: "+", baja: "−", cambio: "~", renombrado: "↔" };
  let datos = $state<ComparacionCmp | null>(null);
  let elegida = $state<string | null>(null);
  let error = $state<string | null>(null);
  let vinculado = $state("");
  let propuestas = $state<Correspondencia[]>([]);
  let filtro = $state("");
  let manual = $state<Record<string, string>>({});
  const TIPOS = ["alta", "baja", "cambio", "renombrado"] as const;
  const visibles = $derived(datos?.diferencias.filter((d) => !filtro || d.tipo === filtro) ?? []);
  const rotulo = (d: DiferenciaCmp) => (d.elementoTipo === "tabla" || !d.tabla ? d.nombre : `${d.tabla.replace(/^tabla:/, "")}.${d.nombre}`);
  // Se vincula una baja con un alta del mismo tipo (tabla con tabla, columna con columna).
  const vinculables = (tipo: string) => datos?.diferencias.filter((d) => d.tipo === tipo && (d.elementoTipo === "tabla" || d.elementoTipo === "columna")) ?? [];
  let colOrigen = $state("");
  let colDestino = $state("");
  const bajas = $derived(vinculables("baja"));
  const altas = $derived(vinculables("alta").filter((d) => !colOrigen || d.elementoTipo === bajas.find((x) => x.objeto === colOrigen)?.elementoTipo));

  const fallo = (e: unknown) => (error = e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO");
  const pedir = (id: string, x: { accion: "listar" | "confirmar" | "pendiente" | "enlazar"; diferenciaId?: string; origen?: string; destino?: string }) =>
    puertos.comparacion.correspondencias({ proyectoId, comparacionId: id, ...x });
  $effect(() => {
    void puertos.comparacion
      .comparar(proyectoId, origen, destino)
      .then(async (c) => {
        datos = c;
        propuestas = (await pedir(c.id, { accion: "listar" })).propuestas;
        onComparada?.(c.id);
      })
      .catch(fallo);
  });
  async function refrescar() {
    if (!datos) return;
    const id = datos.id;
    datos = await puertos.comparacion.resolver(id, [], "pendiente");
    propuestas = (await pedir(id, { accion: "listar" })).propuestas;
  }
  $effect(() => {
    if (visible) untrack(() => void refrescar().catch(fallo));
  });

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
  async function resolver(id: string, resolucion: string, valor?: string) {
    if (!datos) return;
    try {
      datos = await puertos.comparacion.resolver(datos.id, [id], resolucion, valor);
    } catch (e) {
      fallo(e);
    }
  }
</script>

<section class="comparador" aria-label={t("cmpr.titulo")}>
  <h2>{t("cmpr.titulo")}</h2>
  {#if datos}
    <p role="note">{t("cmpr.alcance")}</p>
    {#if datos.sinDiferencias}<p role="status">{t("cmpr.sinDiferencias")}</p>{/if}
    <label class="filtro">{t("cmpr.filtro")}
      <Select bind:value={filtro}>
        <option value="">{t("cmpr.filtro.todos", { n: String(datos.diferencias.length) })}</option>
        {#each TIPOS as f (f)}<option value={f}>{t(`cmpr.tipo.${f}`)} ({datos.diferencias.filter((d) => d.tipo === f).length})</option>{/each}
      </Select>
    </label>
    <div class="paneles">
      <ul class="lista" aria-label={t("cmpr.lista")}>
        {#each visibles as d (d.id)}
          <li class:elegida={elegida === d.id}>
            <button type="button" aria-pressed={elegida === d.id} onclick={() => (elegida = d.id)}>
              <span aria-hidden="true" class="simbolo">{SIMBOLO[d.tipo] ?? "?"}</span>
              <strong>{t(`cmpr.tipo.${d.tipo}` as "cmpr.tipo.alta")}</strong>
              {rotulo(d)}{d.aspecto ? ` · ${d.aspecto}: ${d.valorAntes ?? ""} → ${d.valorDespues ?? ""}` : ""}
            </button>
          </li>
        {/each}
      </ul>
      <ul class="mapa" aria-label={t("cmpr.mapa")}>
        {#each visibles as d (d.id)}
          <li class:elegida={elegida === d.id} data-nodo={d.id}>
            <span aria-hidden="true" class="simbolo">{SIMBOLO[d.tipo] ?? "?"}</span>
            {d.objeto}
            {#if elegida === d.id}<span class="marca">{t("cmpr.resaltada")}</span>{/if}
          </li>
        {/each}
      </ul>
    </div>
    {#if datos.conflictos.length > 0}
      <h3>{t("cmpr.conflictos")}</h3>
      <ul class="conflictos">
        {#each datos.conflictos as c (c.id)}
          <li>
            {c.objeto} · {c.aspecto}: {t("cmpr.base")} {c.base} / {t("cmpr.local")} {c.local} / {t("cmpr.remoto")} {c.remoto}
            {#if c.resolucion && c.resolucion !== "pendiente"}<span class="marca">{c.resolucion}</span>{:else}
              <Button variant="secondary" onclick={() => resolver(c.id, "local")}>{t("cmpr.usarLocal")}</Button>
              <Button variant="secondary" onclick={() => resolver(c.id, "remoto")}>{t("cmpr.usarRemoto")}</Button>
              <Input aria-label={t("cmpr.valorManual", { objeto: c.objeto })} value={manual[c.id] ?? ""} oninput={(e: Event) => (manual[c.id] = (e.currentTarget as HTMLInputElement).value)} />
              <Button variant="secondary" disabled={!manual[c.id]} onclick={() => resolver(c.id, "manual", manual[c.id])}>{t("cmpr.usarManual")}</Button>
            {/if}
          </li>
        {/each}
      </ul>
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
  {/if}
  {#if error}<p role="alert">{error === "CMP-MODELO-CON-ERRORES" ? t("cmpr.error.modelo") : t("mig.error", { codigo: error })}</p>{/if}
</section>

<style>
  .comparador { display: grid; gap: var(--space-2); padding: var(--space-3); font-size: var(--text-body-size); }
  .paneles { display: grid; grid-template-columns: 1fr 1fr; gap: var(--space-3); }
  ul { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--space-1); }
  li.elegida { outline: var(--focus-width) solid var(--focus); outline-offset: var(--focus-offset); }
  .lista button { font: inherit; text-align: left; background: none; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: var(--space-1) var(--space-2); color: inherit; cursor: pointer; width: 100%; }
  .lista button:focus-visible { outline: var(--focus-width) solid var(--focus); outline-offset: var(--focus-offset); }
  .simbolo { display: inline-block; min-width: 1.5ch; font-weight: 700; }
  .marca { border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); padding: 0 var(--space-1); margin-left: var(--space-2); font-size: var(--text-body-sm-size); }
  .vincular { display: flex; gap: var(--space-2); align-items: end; flex-wrap: wrap; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); }
  .acciones, .filtro { display: flex; gap: var(--space-2); align-items: center; }
  @media (prefers-reduced-motion: reduce) { * { transition: none; animation: none; } }
</style>
