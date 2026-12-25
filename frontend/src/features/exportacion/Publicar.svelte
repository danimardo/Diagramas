<script lang="ts">
  // Publicación (UI-SCR-021, T2 y T3): selección de documentos con perfil,
  // plantilla, página y tema; plan con el número de páginas antes de generar
  // (RF-039), aviso de texto ilegible con alternativa (RF-040) y exclusiones
  // del perfil visibles y no seleccionables (RF-087). Los perfiles se guardan y
  // borran aquí (RF-034); qué eligen los filtros y las exclusiones lo decide Go.
  import { onMount, tick, untrack } from "svelte";
  import { Alert, Button, Checkbox, FormField, Input, Select } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import { razon } from "../exportacion/razon";
  import IdentidadPlantilla from "./IdentidadPlantilla.svelte";
  import { CAMPOS_IDENTIDAD, identidadDe, valoresDe } from "./identidad";
  import { TEMAS, temaEfectivo } from "./tema";
  import type { PerfilDTO, PlanExportacionDTO, PlantillaDTO, ProgresoExportacionDTO } from "../../shared/contratos-intercambio";
  import type { PuertosIntercambio } from "../../shared/puertos-intercambio";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";

  interface Props {
    /** La pestaña está a la vista. Sigue montada al cambiar de pestaña. */
    activa?: boolean;
    onCerrar: () => void;
    puertos: PuertosIntercambio;
    proyecto?: { id: string; nombre: string; documentos: { id: string; ruta: string; tipo: string; pendiente: boolean; etiquetas?: string[] | undefined }[] } | undefined;
  }

  let { activa = true, onCerrar, puertos, proyecto }: Props = $props();
  const i18n = usarTraductor();
  const t = i18n.t;
  const dialogos = usarPuertosEspacio().dialogos;

  let perfiles = $state<PerfilDTO[]>([]);
  let plantillas = $state<PlantillaDTO[]>([]);
  let perfil = $state("");
  // Filtros de la selección dinámica: listas separadas por comas.
  let carpetas = $state("");
  let nombres = $state("");
  let tipos = $state<string[]>([]);
  let etiquetas = $state<string[]>([]);
  let excluidos = $state<string[]>([]);
  // Formulario «Guardar perfil…» y confirmación del borrado.
  let guardando = $state(false);
  let confirmarBorrado = $state(false);
  let nombrePerfil = $state("");
  let excluirTexto = $state("");
  let excluirFuente = $state(true);
  let excluirSql = $state(false);
  let errorPerfil = $state<string | null>(null);
  let consulta = 0;
  const seleccion = $state<Record<string, boolean>>({});
  const formatos = $state<Record<string, boolean>>({ pdf: true, html: false, md: false, svg: false, png: false });
  let consolidado = $state(true);
  let incluirFuente = $state(false);
  let incluirDefiniciones = $state(false);
  let titulo = $state("");
  let plantilla = $state("");
  let identidad = $state(valoresDe());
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

  const proyectoId = $derived(proyecto?.id);
  $effect(() => {
    const id = proyectoId;
    if (id) void puertos.exportacion.perfiles(id).then((p) => (perfiles = p)).catch(() => (perfiles = []));
  });

  // El foco entra en la pestaña al abrirla desde el diálogo Exportar.
  let cabecera = $state<HTMLElement>();
  onMount(() => void tick().then(() => setTimeout(() => cabecera?.focus(), 0)));

  // Mientras la pestaña está oculta se puede editar: al volver, el plan y la
  // vista previa se calculan de nuevo.
  let oculta = false;
  $effect(() => {
    if (!activa) {
      oculta = true;
      return;
    }
    if (!oculta) return;
    oculta = false;
    untrack(() => {
      if (trabajando) return;
      plan = null;
      previa = null;
    });
  });

  const docs = $derived((proyecto?.documentos ?? []).filter((d) => !d.pendiente));
  const perfilActivo = $derived(perfiles.find((p) => p.nombre === perfil));

  const partir = (s: string) => s.split(",").map((x) => x.trim()).filter(Boolean);
  const dinamica = $derived.by(() => {
    const d = { carpetas: partir(carpetas), nombres: partir(nombres), tipos, etiquetas };
    return d.carpetas.length + d.nombres.length + d.tipos.length + d.etiquetas.length > 0 ? d : undefined;
  });
  const tiposDisponibles = $derived([...new Set([...docs.map((d) => d.tipo), ...tipos])].sort());
  const etiquetasDisponibles = $derived([...new Set([...docs.flatMap((d) => d.etiquetas ?? []), ...etiquetas])].sort());
  const excluido = (id: string) => excluidos.includes(id);

  // Elegir un perfil aplica sus ajustes y sus filtros.
  $effect(() => {
    const p = perfilActivo;
    untrack(() => {
      confirmarBorrado = false;
      carpetas = p?.dinamica?.carpetas.join(", ") ?? "";
      nombres = p?.dinamica?.nombres.join(", ") ?? "";
      tipos = [...(p?.dinamica?.tipos ?? [])];
      etiquetas = [...(p?.dinamica?.etiquetas ?? [])];
      identidad = valoresDe(p?.identidad);
      titulo = p?.identidad?.titulo ?? "";
      if (!p) return;
      if (p.formatos.length) for (const f of Object.keys(formatos)) formatos[f] = p.formatos.includes(f);
      if (p.plantilla) plantilla = p.plantilla;
      if (p.tema) tema = p.tema;
      if (p.pagina) tamano = p.pagina;
      if (p.fuente !== false) incluirFuente = false;
    });
  });

  // Con perfil o filtros, los documentos elegidos y excluidos vienen de Go.
  $effect(() => {
    const p = perfilActivo;
    const d = dinamica;
    const todos = docs.map((x) => x.id);
    const id = proyecto?.id;
    untrack(() => {
      const n = ++consulta;
      errorPerfil = null;
      if (!id || (!p && !d)) {
        excluidos = [];
        return;
      }
      void puertos.exportacion
        .seleccion(id, { nombre: "", manual: p?.manual ?? [], excluidos: p?.excluidos ?? [], formatos: [], ...(d ? { dinamica: d } : {}) })
        .then((r) => {
          if (n !== consulta) return;
          excluidos = r.excluidos;
          for (const x of todos) seleccion[x] = r.documentos.includes(x);
        })
        .catch((e) => {
          if (n !== consulta) return;
          for (const x of todos) seleccion[x] = false;
          errorPerfil = texto(e);
        });
    });
  });

  function abrirGuardar() {
    const p = perfilActivo;
    nombrePerfil = perfil;
    excluirTexto = (p?.excluidos ?? []).join("\n");
    excluirFuente = p ? p.fuente !== false : !incluirFuente;
    excluirSql = p?.sql ?? false;
    errorPerfil = null;
    guardando = true;
  }

  // La selección manual conserva lo que el perfil ya listaba y aquí no se puede
  // marcar (documentos ausentes o excluidos).
  function manual(): string[] {
    const marcables = docs.filter((d) => !excluido(d.id));
    const conservadas = (perfilActivo?.manual ?? []).filter((r) => !marcables.some((d) => d.ruta === r));
    return [...marcables.filter((d) => seleccion[d.id]).map((d) => d.ruta), ...conservadas];
  }

  async function guardarPerfil() {
    if (!proyecto || !nombrePerfil.trim()) return;
    const nombre = nombrePerfil.trim();
    errorPerfil = null;
    try {
      await puertos.exportacion.guardarPerfil(proyecto.id, {
        nombre,
        manual: dinamica ? [] : manual(),
        ...(dinamica ? { dinamica } : {}),
        excluidos: excluirTexto.split("\n").map((x) => x.trim()).filter(Boolean),
        fuente: excluirFuente,
        sql: excluirSql,
        formatos: formatosElegidos,
        ...(plantilla ? { plantilla } : {}),
        ...(escrita ? { identidad: escrita } : {}),
        tema: temaEfectivo(tema),
        pagina: tamano,
        ...(perfilActivo?.escala !== undefined ? { escala: perfilActivo.escala } : {}),
        ...(perfilActivo?.umbralTexto !== undefined ? { umbralTexto: perfilActivo.umbralTexto } : {}),
      });
      perfiles = await puertos.exportacion.perfiles(proyecto.id);
      perfil = nombre;
      guardando = false;
    } catch (e) {
      errorPerfil = texto(e);
    }
  }

  async function borrarPerfil() {
    if (!proyecto || !perfil) return;
    errorPerfil = null;
    try {
      await puertos.exportacion.borrarPerfil(proyecto.id, perfil);
      perfil = "";
      perfiles = await puertos.exportacion.perfiles(proyecto.id);
    } catch (e) {
      errorPerfil = texto(e);
    }
    confirmarBorrado = false;
  }

  const elegidos = $derived(docs.filter((d) => seleccion[d.id] && !excluido(d.id)).map((d) => d.id));
  const formatosElegidos = $derived(Object.keys(formatos).filter((f) => formatos[f]));
  const fuenteExcluida = $derived(Boolean(perfilActivo && perfilActivo.fuente !== false));
  const sinSeleccion = $derived(elegidos.length === 0 || formatosElegidos.length === 0);
  const escrita = $derived(identidadDe(identidad, titulo));

  $effect(() => {
    void [perfilActivo, elegidos.join(), formatosElegidos.join(), consolidado, incluirFuente, incluirDefiniciones, titulo, plantilla, tamano, modo, tema, destino, ...CAMPOS_IDENTIDAD.map((c) => identidad[c])];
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
  // Con un perfil elegido viaja también la identidad vacía: borrar un campo no
  // debe recuperar el guardado.
  const opciones = () => ({
    tema: temaEfectivo(tema),
    ...(plantilla ? { plantilla } : {}),
    pagina: tamano,
    ...(modo ? { modo } : {}),
    ...(escrita || perfilActivo?.identidad ? { identidad: escrita ?? {} } : {}),
  });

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
        ...(incluirDefiniciones ? { incluirDefiniciones } : {}),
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
  const contraste = $derived(plan?.avisos.filter((a) => a.codigo === "EXP-CONTRASTE") ?? []);
  const totalPaginas = $derived(plan?.entradas.reduce((n, e) => n + e.paginas, 0) ?? 0);
  const hayExistentes = $derived(Boolean(plan?.entradas.some((e) => e.existe)));
  const incompleto = $derived((plan?.incompletos.length ?? 0) > 0);
  const puedeGenerar = $derived(
    Boolean(plan && !trabajando && (!incompleto || permitirIncompleto) && (!hayExistentes || sobrescribir) && !plan.entradas.some((e) => e.error && !incompleto)),
  );
</script>

<div class="publicacion">
  <h2 bind:this={cabecera} tabindex="-1">{t("ix.publicar.titulo")}</h2>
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
          <div class="ordenes">
            <Button variant="secondary" size="sm" onclick={abrirGuardar}>{t("ix.perfil.guardar")}</Button>
            {#if perfilActivo}
              <Button variant="ghost" size="sm" onclick={() => (confirmarBorrado = true)}>{t("ix.perfil.borrar")}</Button>
            {/if}
          </div>
          {#if confirmarBorrado}
            <Alert tone="warning">
              {t("ix.perfil.preguntaBorrar", { nombre: perfil })}
              <div class="ordenes">
                <Button variant="secondary" size="sm" onclick={() => (confirmarBorrado = false)}>{t("comun.cancelar")}</Button>
                <Button variant="primary" size="sm" onclick={() => void borrarPerfil()}>{t("ix.perfil.confirmarBorrar")}</Button>
              </div>
            </Alert>
          {/if}
          {#if guardando}
            <fieldset class="perfil">
              <legend>{t("ix.perfil.titulo")}</legend>
              <FormField label={t("ix.perfil.nombre")} description={t("ix.perfil.nombre.ayuda")}>
                {#snippet children(campo)}
                  <Input
                    id={campo.id}
                    bind:value={nombrePerfil}
                    autocomplete="off"
                    spellcheck={false}
                    onkeydown={(e: KeyboardEvent) => {
                      if (e.key !== "Enter") return;
                      e.preventDefault();
                      void guardarPerfil();
                    }}
                  />
                {/snippet}
              </FormField>
              <p class="tenue">{dinamica ? t("ix.perfil.dinamica") : t("ix.perfil.manual")}</p>
              <label class="exclusiones">
                <span>{t("ix.perfil.excluir")}</span>
                <textarea rows="3" spellcheck="false" bind:value={excluirTexto}></textarea>
              </label>
              <Checkbox label={t("ix.perfil.excluirFuente")} bind:checked={excluirFuente} />
              <Checkbox label={t("ix.perfil.excluirSql")} bind:checked={excluirSql} />
              {#if perfiles.some((p) => p.nombre === nombrePerfil.trim())}
                <p role="status">{t("ix.perfil.sustituye", { nombre: nombrePerfil.trim() })}</p>
              {/if}
              <div class="ordenes">
                <Button variant="secondary" size="sm" onclick={() => (guardando = false)}>{t("comun.cancelar")}</Button>
                <Button variant="primary" size="sm" disabled={!nombrePerfil.trim()} onclick={() => void guardarPerfil()}>{t("ix.perfil.confirmarGuardar")}</Button>
              </div>
            </fieldset>
          {/if}
          {#if errorPerfil}<p class="aviso" role="alert">{t("ix.perfil.fallo", { motivo: errorPerfil })}</p>{/if}
          <fieldset class="perfil">
            <legend>{t("ix.filtro.titulo")}</legend>
            <FormField label={t("ix.filtro.carpetas")}>
              {#snippet children(campo)}<Input id={campo.id} bind:value={carpetas} autocomplete="off" spellcheck={false} />{/snippet}
            </FormField>
            <FormField label={t("ix.filtro.nombres")}>
              {#snippet children(campo)}<Input id={campo.id} bind:value={nombres} autocomplete="off" spellcheck={false} />{/snippet}
            </FormField>
            <div class="formatos" role="group" aria-label={t("ix.filtro.tipos")}>
              {#each tiposDisponibles as tipo (tipo)}
                <Checkbox
                  label={tipo}
                  checked={tipos.includes(tipo)}
                  onchange={(e) => (tipos = e.currentTarget.checked ? [...tipos, tipo] : tipos.filter((x) => x !== tipo))}
                />
              {/each}
            </div>
            {#if etiquetasDisponibles.length > 0}
              <div class="formatos" role="group" aria-label={t("ix.filtro.etiquetas")}>
                {#each etiquetasDisponibles as etiqueta (etiqueta)}
                  <Checkbox
                    label={etiqueta}
                    checked={etiquetas.includes(etiqueta)}
                    onchange={(e) => (etiquetas = e.currentTarget.checked ? [...etiquetas, etiqueta] : etiquetas.filter((x) => x !== etiqueta))}
                  />
                {/each}
              </div>
            {/if}
            <p class="tenue">{t("ix.filtro.ayuda")}</p>
          </fieldset>
          <h3 class="seccion">{t("ix.publicar.documentos")}</h3>
          <ul class="docs">
            {#each docs as d (d.id)}
              <li>
                <Checkbox label={d.ruta} checked={Boolean(seleccion[d.id]) && !excluido(d.id)} disabled={excluido(d.id) || Boolean(dinamica)} onchange={(e) => (seleccion[d.id] = e.currentTarget.checked)} />
                {#if excluido(d.id)}<span class="excluido">{t("ix.publicar.excluido")}</span>{/if}
              </li>
            {/each}
          </ul>
          <Checkbox label={t("ix.publicar.fuente")} bind:checked={incluirFuente} disabled={fuenteExcluida} />
          {#if fuenteExcluida}<span class="excluido">{t("ix.publicar.fuenteExcluida")}</span>{/if}
          <Checkbox label={t("ix.definiciones")} bind:checked={incluirDefiniciones} />
        </section>

        <section class="centro" aria-label={t("ix.publicar.paginasPrevias")}>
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
            {#each contraste as a (a.parametros?.["campo"])}
              <Alert tone="warning">
                {t("ix.aviso.contraste", { campo: t(`ix.identidad.${a.parametros?.["campo"]}` as ClaveTexto), ratio: a.parametros?.["ratio"] ?? "?", minimo: a.parametros?.["minimo"] ?? "?" })}
              </Alert>
            {/each}
            {#if incompleto}
              <Alert tone="warning">
                {t("ix.publicar.incompleto", { n: plan.incompletos.length })}
                <Checkbox label={t("ix.publicar.permitirIncompleto")} bind:checked={permitirIncompleto} />
              </Alert>
            {/if}
            {#if hayExistentes}<Checkbox label={t("ix.exportar.sobrescribir")} bind:checked={sobrescribir} />{/if}
          </section>
        {/if}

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
        {#if sinSeleccion}<p class="tenue" role="status">{t("ix.publicar.sinSeleccion")}</p>{/if}
        {#if error}<p class="aviso" role="alert">{t("ix.exportar.fallo", { motivo: error })}</p>{/if}
        {#if progreso?.terminada}
          <ul class="resultados" aria-label={t("ix.exportar.titulo")}>
            {#each progreso.resultados as r (r.destino)}
              <li role="status">{r.destino}: {t(`ix.estado.${r.estado}` as ClaveTexto)}{#if r.motivo} — {razon(i18n, r.motivo)}{/if}{#if r.omisiones.length} ({r.omisiones.length}){/if}</li>
            {/each}
          </ul>
        {:else if trabajando && progreso}
          <p class="tenue" role="status">{t("ix.exportar.progreso", { hechas: progreso.hechas, total: progreso.total })}</p>
        {/if}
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
          <IdentidadPlantilla bind:valores={identidad} />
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

      <div class="acciones">
        <Button variant="secondary" onclick={onCerrar}>{t("comun.cancelar")}</Button>
        <Button variant="secondary" disabled={sinSeleccion || !destino.trim()} onclick={() => void previsualizar(0)}>{t("ix.publicar.previsualizar")}</Button>
        <Button type="submit" variant="secondary" disabled={sinSeleccion || !destino.trim()}>{t("ix.publicar.calcular")}</Button>
        <Button variant="primary" disabled={!puedeGenerar} onclick={() => void generar()}>{t("ix.publicar.generar")}</Button>
      </div>
    </form>
  {/if}
</div>

<style>
  .publicacion {
    height: 100%;
    box-sizing: border-box;
    overflow: auto;
    padding: var(--space-3) var(--space-4);
  }
  h2 {
    margin: 0 0 var(--space-3);
    font-size: var(--text-h5-size);
  }
  /* Tres columnas del esquema; se apilan cuando no caben. */
  .rejilla {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: var(--space-4);
  }
  .rejilla > section {
    flex: 1 1 var(--layout-lateral);
    min-width: 0;
  }
  .rejilla > .centro {
    flex-grow: 2;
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
  .ordenes {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    margin: var(--space-2) 0;
  }
  .perfil {
    display: grid;
    gap: var(--space-2);
    margin: var(--space-2) 0;
    padding: var(--space-2);
    border: 1px solid var(--border-subtle);
  }
  .exclusiones {
    display: grid;
    gap: var(--space-1);
  }
  .exclusiones textarea {
    font-family: var(--font-mono);
    color: var(--text-primary);
    background: transparent;
    border: 1px solid var(--border-subtle);
    padding: var(--space-2);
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
  .centro li {
    overflow-wrap: anywhere;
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
