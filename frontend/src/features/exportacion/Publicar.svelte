<script lang="ts">
  // Publicación (UI-SCR-021, T2 y T3): selección de documentos con perfil,
  // plantilla, página y tema; plan con el número de páginas antes de generar
  // (RF-039), aviso de texto ilegible con alternativa (RF-040) y exclusiones
  // del perfil visibles y no seleccionables (RF-087).
  import { onMount } from "svelte";
  import { Alert, Button, Checkbox, Dialog, FormField, Input, Select } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import { razon } from "../exportacion/razon";
  import { TEMAS, temaEfectivo } from "./tema";
  import type { PerfilDTO, PlanExportacionDTO, PlantillaDTO, ProgresoExportacionDTO } from "../../shared/contratos-intercambio";
  import type { PuertosIntercambio } from "../../shared/puertos-intercambio";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";

  interface Props {
    open: boolean;
    puertos: PuertosIntercambio;
    proyecto?: { id: string; nombre: string; documentos: { id: string; ruta: string; tipo: string; pendiente: boolean }[] } | undefined;
  }

  let { open = $bindable(), puertos, proyecto }: Props = $props();
  const i18n = usarTraductor();
  const t = i18n.t;
  const dialogos = usarPuertosEspacio().dialogos;

  let perfiles = $state<PerfilDTO[]>([]);
  let plantillas = $state<PlantillaDTO[]>([]);
  let perfil = $state("");
  const seleccion = $state<Record<string, boolean>>({});
  const formatos = $state<Record<string, boolean>>({ pdf: true, html: false, md: false, svg: false, png: false });
  let consolidado = $state(true);
  let incluirFuente = $state(false);
  let titulo = $state("");
  let plantilla = $state("");
  let tamano = $state("A4");
  let modo = $state("");
  let tema = $state("claro");
  let destino = $state("");
  let permitirIncompleto = $state(false);
  let sobrescribir = $state(false);
  let plan = $state<PlanExportacionDTO | null>(null);
  let progreso = $state<ProgresoExportacionDTO | null>(null);
  let trabajando = $state(false);
  let error = $state<string | null>(null);
  let previa = $state<{ png: string; paginas: number } | null>(null);
  let pagina = $state(0);
  let tarea: string | null = null;
  // Los avisos pueden llegar antes que la respuesta que dice el id de la tarea.
  let adelantados: ProgresoExportacionDTO[] = [];

  onMount(() => {
    void puertos.exportacion.plantillas().then((p) => (plantillas = p)).catch(() => {});
  });
  onMount(() =>
    puertos.exportacion.alProgreso((p) => {
    if (tarea === null) {
      if (trabajando) adelantados.push(p);
      return;
    }
    aplicar(p);
  }));

  function aplicar(p: ProgresoExportacionDTO) {
    if (p.tareaId !== tarea) return;
    progreso = p;
    if (p.terminada) {
      trabajando = false;
      tarea = null;
    }
  }

  $effect(() => {
    if (open && proyecto) void puertos.exportacion.perfiles(proyecto.id).then((p) => (perfiles = p)).catch(() => (perfiles = []));
  });

  const docs = $derived((proyecto?.documentos ?? []).filter((d) => !d.pendiente));
  const perfilActivo = $derived(perfiles.find((p) => p.nombre === perfil));

  // Exclusiones del perfil: la ruta, una carpeta o un patrón con «*» (RF-087).
  function excluido(ruta: string): boolean {
    for (const e of perfilActivo?.excluidos ?? []) {
      if (ruta === e || ruta.startsWith(`${e}/`)) return true;
      if (e.includes("*") && new RegExp(`^${e.replace(/[.+^${}()|[\]\\]/g, "\\$&").replace(/\*/g, "[^/]*")}$`).test(ruta)) return true;
    }
    return false;
  }

  // Elegir un perfil aplica sus ajustes; lo excluido deja de estar seleccionado.
  $effect(() => {
    const p = perfilActivo;
    if (!p) return;
    if (p.formatos.length) for (const f of Object.keys(formatos)) formatos[f] = p.formatos.includes(f);
    if (p.plantilla) plantilla = p.plantilla;
    if (p.tema) tema = p.tema;
    if (p.pagina) tamano = p.pagina;
    if (p.manual.length) for (const d of docs) seleccion[d.id] = p.manual.includes(d.ruta);
    if (p.fuente !== false) incluirFuente = false;
    for (const d of docs) if (excluido(d.ruta)) seleccion[d.id] = false;
  });

  const elegidos = $derived(docs.filter((d) => seleccion[d.id] && !excluido(d.ruta)).map((d) => d.id));
  const formatosElegidos = $derived(Object.keys(formatos).filter((f) => formatos[f]));
  const fuenteExcluida = $derived(Boolean(perfilActivo && perfilActivo.fuente !== false));
  const sinSeleccion = $derived(elegidos.length === 0 || formatosElegidos.length === 0);

  $effect(() => {
    void [perfil, elegidos.join(), formatosElegidos.join(), consolidado, incluirFuente, titulo, plantilla, tamano, modo, tema, destino];
    plan = null;
    progreso = null;
    previa = null;
    error = null;
    permitirIncompleto = false;
  });

  function texto(e: unknown): string {
    return razon(i18n, e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO");
  }
  // Función y no derivado: el tema «actual» se lee al pedir, no al elegirlo.
  const opciones = () => ({ tema: temaEfectivo(tema), ...(plantilla ? { plantilla } : {}), pagina: tamano, ...(modo ? { modo } : {}) });

  async function examinar() {
    const r = await dialogos.elegirCarpeta();
    if (r) destino = r;
  }

  async function calcular() {
    if (!proyecto || sinSeleccion || !destino.trim()) return;
    error = null;
    try {
      plan = await puertos.exportacion.planificar({
        proyectoId: proyecto.id,
        ...(perfil ? { perfil } : {}),
        documentos: elegidos,
        formatos: formatosElegidos,
        consolidado,
        ...(titulo.trim() ? { titulo: titulo.trim() } : {}),
        destino: destino.trim(),
        incluirFuente: incluirFuente && !fuenteExcluida,
        opciones: opciones(),
      });
    } catch (e) {
      error = texto(e);
    }
  }

  async function generar() {
    if (!plan) return;
    trabajando = true;
    try {
      const r = await puertos.exportacion.exportar(plan.planId, { permitirParcial: permitirIncompleto, sobrescribir });
      tarea = r.tareaId;
      for (const p of adelantados.splice(0)) aplicar(p);
    } catch (e) {
      error = texto(e);
      trabajando = false;
    }
  }

  async function previsualizar(p = 0) {
    if (!proyecto || elegidos.length === 0) return;
    error = null;
    try {
      previa = await puertos.exportacion.previsualizar(proyecto.id, elegidos[0]!, p, 480, opciones());
      pagina = p;
    } catch (e) {
      error = texto(e);
    }
  }

  const ilegible = $derived(plan?.avisos.find((a) => a.codigo === "EXP-TEXTO-ILEGIBLE"));
  const totalPaginas = $derived(plan?.entradas.reduce((n, e) => n + e.paginas, 0) ?? 0);
  const hayExistentes = $derived(Boolean(plan?.entradas.some((e) => e.existe)));
  const incompleto = $derived((plan?.incompletos.length ?? 0) > 0);
  const puedeGenerar = $derived(
    Boolean(plan && !trabajando && (!incompleto || permitirIncompleto) && (!hayExistentes || sobrescribir) && !plan.entradas.some((e) => e.error && !incompleto)),
  );
</script>

<Dialog bind:open title={t("ix.publicar.titulo")} closeLabel={t("acerca.cerrar")} size="lg">
  {#if !proyecto}
    <p class="tenue">{t("ix.publicar.sinProyecto")}</p>
  {:else}
    <form
      onsubmit={(e) => {
        e.preventDefault();
        void calcular();
      }}
    >
      <div class="rejilla">
        <section aria-label={t("ix.publicar.documentos")}>
          <FormField label={t("ix.publicar.perfil")}>
            {#snippet children(campo)}
              <Select id={campo.id} bind:value={perfil}>
                <option value="">{t("ix.publicar.manual")}</option>
                {#each perfiles as p (p.nombre)}<option value={p.nombre}>{p.nombre}</option>{/each}
              </Select>
            {/snippet}
          </FormField>
          <h3 class="seccion">{t("ix.publicar.documentos")}</h3>
          <ul class="docs">
            {#each docs as d (d.id)}
              <li>
                <Checkbox label={d.ruta} checked={Boolean(seleccion[d.id]) && !excluido(d.ruta)} disabled={excluido(d.ruta)} onchange={(e) => (seleccion[d.id] = e.currentTarget.checked)} />
                {#if excluido(d.ruta)}<span class="excluido">{t("ix.publicar.excluido")}</span>{/if}
              </li>
            {/each}
          </ul>
          <Checkbox label={t("ix.publicar.fuente")} bind:checked={incluirFuente} disabled={fuenteExcluida} />
          {#if fuenteExcluida}<span class="excluido">{t("ix.publicar.fuenteExcluida")}</span>{/if}
        </section>

        <section aria-label={t("ix.publicar.formatos")}>
          <fieldset class="formatos">
            <legend>{t("ix.publicar.formatos")}</legend>
            {#each Object.keys(formatos) as f (f)}
              <Checkbox label={f.toUpperCase()} bind:checked={formatos[f]!} disabled={consolidado && (f === "svg" || f === "png")} />
            {/each}
          </fieldset>
          <Checkbox label={t("ix.publicar.consolidado")} bind:checked={consolidado} />
          {#if consolidado}
            <FormField label={t("ix.publicar.titulo.etiqueta")}>
              {#snippet children(campo)}<Input id={campo.id} bind:value={titulo} autocomplete="off" />{/snippet}
            </FormField>
          {/if}
          <FormField label={t("ix.publicar.plantilla")}>
            {#snippet children(campo)}
              <Select id={campo.id} bind:value={plantilla}>
                <option value="">{t("ix.publicar.sinPlantilla")}</option>
                {#each plantillas as p (p.id)}<option value={p.id}>{p.nombre}</option>{/each}
              </Select>
            {/snippet}
          </FormField>
          <FormField label={t("ix.publicar.tamano")}>
            {#snippet children(campo)}
              <Select id={campo.id} bind:value={tamano}>
                {#each ["A4", "A3", "A2", "A1", "A0", "carta", "automatico"] as s (s)}<option value={s}>{s}</option>{/each}
              </Select>
            {/snippet}
          </FormField>
          <FormField label={t("ix.publicar.modo")}>
            {#snippet children(campo)}
              <Select id={campo.id} bind:value={modo}>
                <option value="">{t("ix.publicar.modo.automatico")}</option>
                <option value="ajuste">{t("ix.publicar.modo.ajuste")}</option>
                <option value="mosaico">{t("ix.publicar.modo.mosaico")}</option>
              </Select>
            {/snippet}
          </FormField>
          <FormField label={t("ix.exportar.tema")}>
            {#snippet children(campo)}
              <Select id={campo.id} bind:value={tema}>
                {#each TEMAS as m (m)}<option value={m}>{t(`ix.tema.${m}` as ClaveTexto)}</option>{/each}
              </Select>
            {/snippet}
          </FormField>
          <FormField label={t("ix.exportar.destino")}>
            {#snippet children(campo)}
              <div class="ruta">
                <Input id={campo.id} bind:value={destino} autocomplete="off" spellcheck={false} />
                <Button variant="secondary" onclick={examinar}>{t("ix.examinar")}</Button>
              </div>
            {/snippet}
          </FormField>
        </section>
      </div>

      {#if sinSeleccion}<p class="tenue" role="status">{t("ix.publicar.sinSeleccion")}</p>{/if}
      {#if error}<p class="aviso" role="alert">{t("ix.exportar.fallo", { motivo: error })}</p>{/if}

      {#if plan}
        <section class="plan" aria-label={t("ix.publicar.plan", { n: plan.entradas.length })}>
          <h3 class="seccion">{t("ix.publicar.plan", { n: plan.entradas.length })}</h3>
          <p role="status">{t("ix.publicar.paginas", { n: totalPaginas })}</p>
          <ul>
            {#each plan.entradas as e (e.destino)}
              <li>{e.destino}{#if e.paginas > 0} · {t("ix.publicar.paginas", { n: e.paginas })}{/if}{#if e.existe} · {t("ix.exportar.existe", { destino: e.destino })}{/if}{#if e.error} — {razon(i18n, e.error)}{/if}</li>
            {/each}
          </ul>
          {#if ilegible}
            <Alert tone="warning">
              {t("ix.aviso.ilegible", { pt: ilegible.parametros?.["pt"] ?? "?", umbral: ilegible.parametros?.["umbral"] ?? "?" })}
              {#if modo !== "mosaico"}
                <Button variant="secondary" size="sm" onclick={() => (modo = "mosaico")}>{t("ix.aviso.usarMosaico")}</Button>
              {/if}
            </Alert>
          {/if}
          {#if incompleto}
            <Alert tone="warning">
              {t("ix.publicar.incompleto", { n: plan.incompletos.length })}
              <Checkbox label={t("ix.publicar.permitirIncompleto")} bind:checked={permitirIncompleto} />
            </Alert>
          {/if}
          {#if hayExistentes}<Checkbox label={t("ix.exportar.sobrescribir")} bind:checked={sobrescribir} />{/if}
          {#if previa}
            <figure class="previa">
              <img alt={t("ix.publicar.previa", { pagina: pagina + 1 })} src={`data:image/png;base64,${previa.png}`} />
              <figcaption>
                <Button variant="ghost" size="sm" disabled={pagina === 0} onclick={() => void previsualizar(pagina - 1)}>{t("ix.publicar.paginaAnterior")}</Button>
                <span role="status">{pagina + 1} / {previa.paginas}</span>
                <Button variant="ghost" size="sm" disabled={pagina + 1 >= previa.paginas} onclick={() => void previsualizar(pagina + 1)}>{t("ix.publicar.paginaSiguiente")}</Button>
              </figcaption>
            </figure>
          {/if}
        </section>
      {/if}

      {#if progreso?.terminada}
        <ul class="resultados" aria-label={t("ix.exportar.titulo")}>
          {#each progreso.resultados as r (r.destino)}
            <li role="status">{r.destino}: {t(`ix.estado.${r.estado}` as ClaveTexto)}{#if r.motivo} — {razon(i18n, r.motivo)}{/if}{#if r.omisiones.length} ({r.omisiones.length}){/if}</li>
          {/each}
        </ul>
      {:else if trabajando && progreso}
        <p class="tenue" role="status">{t("ix.exportar.progreso", { hechas: progreso.hechas, total: progreso.total })}</p>
      {/if}

      <div class="acciones">
        <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
        <Button variant="secondary" disabled={sinSeleccion || !destino.trim()} onclick={() => void previsualizar(0)}>{t("ix.publicar.previsualizar")}</Button>
        <Button type="submit" variant="secondary" disabled={sinSeleccion || !destino.trim()}>{t("ix.publicar.calcular")}</Button>
        <Button variant="primary" disabled={!puedeGenerar} onclick={() => void generar()}>{t("ix.publicar.generar")}</Button>
      </div>
    </form>
  {/if}
</Dialog>

<style>
  .rejilla {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--space-4);
  }
  .seccion {
    margin: var(--space-3) 0 var(--space-1);
    font-size: var(--text-body-sm-size);
  }
  .docs {
    list-style: none;
    padding: 0;
    margin: 0 0 var(--space-3);
    max-height: 40vh;
    overflow: auto;
  }
  .excluido {
    margin-left: var(--space-2);
    color: var(--text-secondary);
    font-style: italic;
  }
  .formatos {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    border: 0;
    padding: 0;
    margin: 0 0 var(--space-3);
  }
  .ruta {
    display: flex;
    gap: var(--space-2);
  }
  .plan {
    margin-top: var(--space-3);
  }
  .previa img {
    max-width: 100%;
    border: 1px solid var(--border-subtle);
  }
  .acciones {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }
  .aviso {
    color: var(--text-danger);
  }
  .tenue {
    color: var(--text-secondary);
  }
</style>
