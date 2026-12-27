<script lang="ts">
  // Exportar el documento activo (UI-SCR-006, T1): imagen, PDF, Draw.io o SQL
  // en tres pasos (Ctrl+E, carpeta de destino, Exportar). Con el gráfico
  // fallido, los formatos gráficos quedan deshabilitados con su motivo. El
  // tema de exportación es claro por omisión, aunque el editor esté en oscuro.
  // «Exportar de todos modos (incompleto)» pide confirmación (RF-053).
  import Explica from "../ayuda/Explica.svelte";
  import { onMount } from "svelte";
  import { Alert, Button, Checkbox, Dialog, FormField, Input, Select } from "../../design-system";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { FalloDominio } from "../../shared/puertos";
  import { razon } from "../exportacion/razon";
  import { TEMAS, temaEfectivo } from "./tema";
  import { nivelExportacionVisto } from "../lienzo/nivel-visto";
  import type { DimensionesImagenDTO, OpcionesExportacion, PlanExportacionDTO, ProgresoExportacionDTO } from "../../shared/contratos-intercambio";
  import type { PuertosIntercambio } from "../../shared/puertos-intercambio";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";

  interface Props {
    open: boolean;
    puertos: PuertosIntercambio;
    /** Documento activo; sin él no hay nada que exportar. */
    documento?: { id: string; nombre: string; tipo: string; proyectoId?: string | undefined } | undefined;
    /** Código por el que el gráfico no está disponible; null si lo está. */
    motivoSinGrafico?: string | null;
    /** Hay dibujo vigente, pero con errores: puede exportarse incompleto. */
    dibujoParcial?: boolean;
    onPublicar?: (() => void) | undefined;
  }

  let { open = $bindable(), puertos, documento, motivoSinGrafico = null, dibujoParcial = false, onPublicar }: Props = $props();
  const i18n = usarTraductor();
  const t = i18n.t;
  const dialogos = usarPuertosEspacio().dialogos;

  const GRAFICOS = ["png", "svg", "jpeg", "webp", "pdf", "drawio"] as const;
  const FORMATOS = [...GRAFICOS, "sql"] as const;
  type Formato = (typeof FORMATOS)[number];
  const ETIQUETA: Record<Formato, string> = { png: "PNG", svg: "SVG", jpeg: "JPEG", webp: "WebP", pdf: "PDF", drawio: "Draw.io", sql: "SQL" };
  // Los identificadores son los de Go (internal/interchange/sql); el texto visible es el nombre del producto.
  const DIALECTOS = [
    { id: "sqlite", nombre: "SQLite" },
    { id: "postgres", nombre: "PostgreSQL" },
    { id: "mssql", nombre: "SQL Server" },
    { id: "mysql", nombre: "MySQL" },
    { id: "mariadb", nombre: "MariaDB" },
  ];

  const guardado = (clave: string, defecto: string) => {
    try {
      return localStorage.getItem(clave) ?? defecto;
    } catch {
      return defecto;
    }
  };
  const recordar = (clave: string, valor: string) => {
    try {
      localStorage.setItem(clave, valor);
    } catch {
      /* sin almacenamiento: el diálogo no recuerda */
    }
  };

  // Lo que la persona eligió; si ese formato no está disponible para este
  // documento se usa el primero que lo esté, sin olvidar la elección.
  let elegido = $state<Formato>(guardado("ix.formato", "png") as Formato);
  let escala = $state("2");
  let tema = $state("claro");
  // RF-042a: «como se ve» por omisión, para que la salida coincida con la pantalla.
  const NIVELES = ["como", "titulos", "claves", "completo"] as const;
  let nivel = $state<(typeof NIVELES)[number]>("como");
  let dialecto = $state("postgres");
  // Desmarcada cada vez que se abre el diálogo (014 RF-058).
  let incluirDefiniciones = $state(false);
  let ancho = $state("");
  let alto = $state("");
  let dpi = $state("");
  let calidad = $state("");
  let fondo = $state("");
  let medidas = $state<DimensionesImagenDTO | null>(null);
  let errorMedidas = $state<string | null>(null);
  let confirmando = $state(false);
  let incompleto = $state(false);
  let destino = $state(guardado("ix.destino", ""));
  let sobrescribir = $state(false);
  let plan = $state<PlanExportacionDTO | null>(null);
  let trabajando = $state(false);
  let error = $state<string | null>(null);
  let avisosExtra = $state<string[]>([]);
  let progreso = $state<ProgresoExportacionDTO | null>(null);
  let tarea: string | null = null;
  // Los avisos pueden llegar antes que la respuesta que dice el id de la tarea.
  let adelantados: ProgresoExportacionDTO[] = [];

  const sinProyecto = $derived(Boolean(documento && !documento.proyectoId));
  const bloqueado = (f: Formato) => {
    if (!documento) return true;
    if (f === "sql") return documento.tipo !== "dbml";
    // Sin gráfico solo cabe el PDF con su sección de error; Draw.io no tiene
    // forma escrita de salir incompleto.
    if ((GRAFICOS as readonly string[]).includes(f) && motivoSinGrafico && !(incompleto && f !== "drawio" && (dibujoParcial || f === "pdf"))) return true;
    if (["png", "svg", "jpeg", "webp", "pdf"].includes(f) && sinProyecto) return true;
    return false;
  };

  const formato = $derived<Formato>(bloqueado(elegido) ? (FORMATOS.find((f) => !bloqueado(f)) ?? elegido) : elegido);
  const formatoValido = $derived(!bloqueado(formato));
  const esGrafico = $derived((GRAFICOS as readonly string[]).includes(formato));
  const necesitaProyecto = $derived(["png", "svg", "jpeg", "webp", "pdf"].includes(formato));
  const imagen = $derived(["png", "jpeg", "webp"].includes(formato));

  // Sin indicar ninguno se usa la escala; solo uno de los tres a la vez.
  const tamanoExplicito = $derived(Boolean(ancho.trim() || alto.trim() || dpi.trim()));
  // Lo que no es un número viaja como 0 y lo rechaza Go.
  const numero = (v: string) => (Number.isFinite(Number(v)) ? Number(v) : 0);

  const conNivel = $derived(documento?.tipo === "dbml" && esGrafico && formato !== "drawio");

  function opciones(): OpcionesExportacion {
    const o: OpcionesExportacion = { tema: temaEfectivo(tema) };
    if (conNivel) {
      const n = nivel === "como" ? nivelExportacionVisto(documento!.id) : nivel;
      if (n !== "completo") o.nivel = n;
    }
    if (!imagen) return o;
    if (ancho.trim()) o.ancho = numero(ancho);
    else if (alto.trim()) o.alto = numero(alto);
    else if (dpi.trim()) o.dpi = numero(dpi);
    else o.escalaImagen = Number(escala);
    if (formato === "jpeg" && calidad.trim()) o.calidad = numero(calidad);
    // JPEG no admite transparencia: la elección hecha en otro formato no viaja.
    if (fondo && !(formato === "jpeg" && fondo === "transparente")) o.fondo = fondo;
    return o;
  }

  // Solo el identificador: el mismo documento puede llegar como objeto nuevo (al
  // pasar a solo lectura) sin que deba perderse lo que hay en curso.
  const documentoId = $derived(documento?.id);

  // El incompleto se confirma para un documento y un motivo concretos.
  $effect(() => {
    void [open, documentoId, motivoSinGrafico];
    confirmando = false;
    incompleto = false;
    incluirDefiniciones = false;
  });

  // Las dimensiones se muestran antes de exportar (CA-041).
  $effect(() => {
    const d = documento;
    medidas = null;
    errorMedidas = null;
    if (!open || !imagen || !formatoValido || !d?.proyectoId) return;
    const o = opciones();
    let vigente = true;
    const espera = setTimeout(() => {
      puertos.exportacion.dimensiones(d.proyectoId!, d.id, o).then(
        (m) => {
          if (vigente) medidas = m;
        },
        (e: unknown) => {
          if (vigente) errorMedidas = texto(e);
        },
      );
    }, 250);
    return () => {
      vigente = false;
      clearTimeout(espera);
    };
  });

  // Todo cambio invalida el plan calculado.
  $effect(() => {
    void [formato, escala, ancho, alto, dpi, calidad, fondo, tema, nivel, destino, incompleto, incluirDefiniciones, documentoId];
    plan = null;
    progreso = null;
    error = null;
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

  async function examinar() {
    const r = await dialogos.elegirCarpeta();
    if (r) destino = r;
  }

  const unir = (carpeta: string, nombre: string) => `${carpeta.replace(/[\\/]+$/, "")}/${nombre}`;
  const nombreBase = $derived((documento?.nombre ?? "documento").replace(/\.[^.]*$/, ""));

  function texto(e: unknown): string {
    return razon(i18n, e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO");
  }

  async function exportar() {
    if (!documento || !destino.trim() || !formatoValido) return;
    error = null;
    avisosExtra = [];
    progreso = null;
    recordar("ix.formato", formato);
    recordar("ix.destino", destino.trim());
    trabajando = true;
    try {
      if (formato === "drawio") {
        const perdidas = await puertos.importacion.exportarDrawio(documento.id, unir(destino.trim(), `${nombreBase}.drawio`));
        avisosExtra = perdidas.length ? [t("ix.exportar.perdidas", { lista: perdidas.join(", ") })] : [];
        progreso = { tareaId: "", hechas: 1, total: 1, terminada: true, resultados: [{ documento: documento.id, formato, destino: `${nombreBase}.drawio`, estado: "completo", omisiones: [], avisos: [] }] };
        trabajando = false;
        return;
      }
      if (formato === "sql") {
        const avisos = await puertos.importacion.exportarDDL(documento.id, dialecto, unir(destino.trim(), `${nombreBase}.sql`));
        avisosExtra = avisos.length ? [t("ix.exportar.sinEquivalente", { lista: avisos.map((a) => a.parametros?.["objeto"] ?? a.codigo).join(", ") })] : [];
        progreso = { tareaId: "", hechas: 1, total: 1, terminada: true, resultados: [{ documento: documento.id, formato, destino: `${nombreBase}.sql`, estado: "completo", omisiones: [], avisos: [] }] };
        trabajando = false;
        return;
      }
      if (!plan) {
        const p = await puertos.exportacion.planificar({
          proyectoId: documento.proyectoId!,
          documentos: [documento.id],
          formatos: [formato],
          destino: destino.trim(),
          opciones: opciones(),
          ...(incompleto ? { incompleto: true } : {}),
          ...(formato === "pdf" && incluirDefiniciones ? { incluirDefiniciones } : {}),
        });
        plan = p;
        // Sin nada que confirmar se exporta enseguida: tres pasos en total.
        if (!p.entradas.some((e) => e.existe) && p.avisos.length === 0 && !p.entradas.some((e) => e.error)) {
          await lanzar(p);
          return;
        }
        trabajando = false;
        return;
      }
      await lanzar(plan);
    } catch (e) {
      error = texto(e);
      trabajando = false;
    }
  }

  async function lanzar(p: PlanExportacionDTO) {
    trabajando = true;
    const r = await puertos.exportacion.exportar(p.planId, { sobrescribir, ...(incompleto ? { permitirParcial: true } : {}) });
    tarea = r.tareaId;
    for (const p of adelantados.splice(0)) aplicar(p);
    plan = null;
  }

  const hayExistentes = $derived(Boolean(plan?.entradas.some((e) => e.existe)));
  const puedeLanzar = $derived(Boolean(plan && !plan.entradas.some((e) => e.error) && (!hayExistentes || sobrescribir)));
  const resultado = $derived(progreso?.terminada ? progreso.resultados[0] : undefined);

  function avisoTexto(a: { codigo: string; parametros?: Record<string, string> | undefined }): string {
    const p = a.parametros ?? {};
    switch (a.codigo) {
      case "EXP-TEXTO-ILEGIBLE":
        return t("ix.aviso.ilegible", { pt: p["pt"] ?? "?", umbral: p["umbral"] ?? "?" });
      case "EXP-MEMORIA":
        return t("ix.aviso.memoria", { mb: p["mb"] ?? p["megabytes"] ?? "?" });
      default:
        return `${t("ix.aviso.generico", { codigo: a.codigo })} — ${razon(i18n, a.codigo)}`;
    }
  }
</script>

<Dialog bind:open title={t("ix.exportar.titulo")} closeLabel={t("acerca.cerrar")} size="md">
  {#if !documento}
    <p class="tenue">{t("ix.exportar.sinDocumento")}</p>
  {:else}
    <form
      onsubmit={(e) => {
        e.preventDefault();
        void exportar();
      }}
    >
      <p class="doc">{documento.nombre}</p>
      {#if motivoSinGrafico}
        <Alert tone="warning">{t("ix.exportar.sinGrafico", { motivo: razon(i18n, motivoSinGrafico) })}</Alert>
        {#if !sinProyecto}
          <div class="incompleto">
            {#if incompleto}
              <p role="status">{t(dibujoParcial ? "ix.exportar.incompletoParcial" : "ix.exportar.incompletoSoloPdf")}</p>
            {:else if confirmando}
              <p role="alert">{t("ix.exportar.preguntaIncompleto")}</p>
              <Button
                variant="secondary"
                size="sm"
                onclick={() => {
                  incompleto = true;
                  confirmando = false;
                }}>{t("ix.exportar.confirmarIncompleto")}</Button
              >
              <Button variant="ghost" size="sm" onclick={() => (confirmando = false)}>{t("ix.exportar.noIncompleto")}</Button>
            {:else}
              <Button variant="secondary" size="sm" onclick={() => (confirmando = true)}>{t("ix.exportar.deTodosModos")}</Button>
            {/if}
          </div>
        {/if}
      {/if}
      {#if sinProyecto && necesitaProyecto}
        <Alert tone="info">{t("ix.exportar.sinProyecto")}</Alert>
      {/if}
      <fieldset class="formatos">
        <legend>{t("ix.exportar.formato")}</legend>
        {#each FORMATOS as f (f)}
          <label class="opcion" class:opcion--bloqueada={bloqueado(f)}>
            <input type="radio" name="ix-formato" value={f} checked={formato === f} disabled={bloqueado(f)} onchange={() => (elegido = f)} />
            {ETIQUETA[f]}
          </label>
        {/each}
        <Explica de="formatos" />
      </fieldset>
      {#if imagen}
        <div class="con-ayuda con-ayuda--campo">
          <FormField label={t("ix.exportar.escala")}>
            {#snippet children(campo)}
              <Select id={campo.id} bind:value={escala} disabled={tamanoExplicito}>
                {#each ["1", "2", "3", "4"] as e (e)}<option value={e}>{e}x</option>{/each}
              </Select>
            {/snippet}
          </FormField>
          <Explica de="opciones" />
        </div>
        <div class="tamano">
          <FormField label={t("ix.exportar.ancho")}>
            {#snippet children(c)}
              <Input id={c.id} bind:value={ancho} inputmode="numeric" placeholder={t("ix.exportar.auto")} disabled={Boolean(alto.trim() || dpi.trim())} />
            {/snippet}
          </FormField>
          <FormField label={t("ix.exportar.alto")}>
            {#snippet children(c)}
              <Input id={c.id} bind:value={alto} inputmode="numeric" placeholder={t("ix.exportar.auto")} disabled={Boolean(ancho.trim() || dpi.trim())} />
            {/snippet}
          </FormField>
          <FormField label={t("ix.exportar.dpi")}>
            {#snippet children(c)}
              <Input id={c.id} bind:value={dpi} inputmode="numeric" placeholder={t("ix.exportar.auto")} disabled={Boolean(ancho.trim() || alto.trim())} />
            {/snippet}
          </FormField>
        </div>
        <FormField label={t("ix.exportar.fondo")}>
          {#snippet children(c)}
            <Select id={c.id} bind:value={fondo}>
              <option value="">{t("ix.exportar.fondoPredeterminado")}</option>
              {#if formato !== "jpeg"}<option value="transparente">{t("ix.exportar.fondoTransparente")}</option>{/if}
              <option value="#ffffff">{t("ix.exportar.fondoBlanco")}</option>
            </Select>
          {/snippet}
        </FormField>
        {#if formato === "jpeg"}
          <FormField label={t("ix.exportar.calidad")}>
            {#snippet children(c)}<Input id={c.id} bind:value={calidad} inputmode="numeric" placeholder="95" />{/snippet}
          </FormField>
        {/if}
        {#if medidas}
          <p class="tenue" role="status">{t("ix.exportar.dimensiones", { ancho: medidas.ancho, alto: medidas.alto })}</p>
          <!-- Con el plan calculado, sus avisos ya se muestran debajo. -->
          {#if !plan}
            {#each medidas.avisos as a (a.codigo)}<Alert tone="warning">{avisoTexto(a)}</Alert>{/each}
          {/if}
        {:else if errorMedidas}
          <p class="aviso" role="status">{errorMedidas}</p>
        {/if}
      {/if}
      {#if esGrafico && formato !== "drawio"}
        <div class="con-ayuda con-ayuda--campo">
          <FormField label={t("ix.exportar.tema")}>
            {#snippet children(campo)}
              <Select id={campo.id} bind:value={tema}>
                {#each TEMAS as m (m)}<option value={m}>{t(`ix.tema.${m}` as ClaveTexto)}</option>{/each}
              </Select>
            {/snippet}
          </FormField>
          <Explica de="tema" />
        </div>
      {/if}
      {#if conNivel}
        <FormField label={t("ix.exportar.nivel")}>
          {#snippet children(campo)}
            <Select id={campo.id} bind:value={nivel}>
              {#each NIVELES as n (n)}<option value={n}>{t(`ix.nivel.${n}` as ClaveTexto)}</option>{/each}
            </Select>
          {/snippet}
        </FormField>
      {/if}
      {#if formato === "pdf"}
        <Checkbox label={t("ix.definiciones")} bind:checked={incluirDefiniciones} />
      {/if}
      {#if formato === "sql"}
        <FormField label={t("ix.exportar.dialecto")}>
          {#snippet children(campo)}
            <Select id={campo.id} bind:value={dialecto}>
              {#each DIALECTOS as d (d.id)}<option value={d.id}>{d.nombre}</option>{/each}
            </Select>
          {/snippet}
        </FormField>
      {/if}
      <FormField label={t("ix.exportar.destino")}>
        {#snippet children(campo)}
          <div class="ruta">
            <Input id={campo.id} bind:value={destino} autocomplete="off" spellcheck={false} />
            <Button variant="secondary" onclick={examinar}>{t("ix.examinar")}</Button>
          </div>
        {/snippet}
      </FormField>

      {#if plan}
        <section class="plan" aria-label={t("ix.exportar.accion")}>
          {#each plan.entradas as e (e.destino)}
            <p>{e.destino}{#if e.paginas > 0} · {t("ix.publicar.paginas", { n: e.paginas })}{/if}{#if e.error} — {razon(i18n, e.error)}{/if}</p>
            {#if e.existe}<p class="aviso">{t("ix.exportar.existe", { destino: e.destino })}</p>{/if}
          {/each}
          {#each plan.avisos as a (a.codigo + JSON.stringify(a.parametros))}
            <Alert tone="warning">{avisoTexto(a)}</Alert>
          {/each}
          {#if hayExistentes}
            <Checkbox label={t("ix.exportar.sobrescribir")} bind:checked={sobrescribir} />
          {/if}
        </section>
      {/if}

      {#if error}<p class="aviso" role="alert">{t("ix.exportar.fallo", { motivo: error })}</p>{/if}
      {#each avisosExtra as a (a)}<p class="aviso" role="status">{a}</p>{/each}
      {#if trabajando && progreso && !progreso.terminada}
        <p class="tenue" role="status">{t("ix.exportar.progreso", { hechas: progreso.hechas, total: progreso.total })}</p>
      {/if}
      {#if resultado}
        {#if resultado.estado === "completo" || resultado.estado === "incompleto"}
          <p role="status" class="exito">{t(resultado.estado === "incompleto" ? "ix.exportar.exitoIncompleto" : "ix.exportar.exito", { destino: resultado.destino })}</p>
        {:else}
          <p role="alert" class="aviso">{t(`ix.estado.${resultado.estado}` as ClaveTexto)}{#if resultado.motivo} — {razon(i18n, resultado.motivo)}{/if}</p>
        {/if}
      {/if}

      <div class="acciones">
        {#if onPublicar}
          <Button variant="ghost" onclick={() => onPublicar?.()}>{t("ix.exportar.publicar")}</Button>
        {/if}
        <Button variant="secondary" onclick={() => (open = false)}>{t("comun.cancelar")}</Button>
        <Button type="submit" variant="primary" disabled={!destino.trim() || !formatoValido || trabajando || (plan !== null && !puedeLanzar)}>{t("ix.exportar.accion")}</Button>
      </div>
    </form>
  {/if}
</Dialog>

<style>
  .doc {
    font-weight: 600;
    margin: 0 0 var(--space-3);
  }
  /* La interrogación, en la línea del título del grupo: dentro de <legend> alargaría su nombre. */
  .formatos :global(.ds-toggletip) {
    position: absolute;
    top: calc(-1 * var(--space-6));
    right: 0;
  }
  .formatos {
    position: relative;
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    border: 0;
    padding: 0;
    margin: 0 0 var(--space-3);
  }
  .formatos legend {
    padding: 0;
    margin-bottom: var(--space-1);
    font-weight: 600;
  }
  .opcion {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
  }
  .opcion--bloqueada {
    opacity: 0.55;
  }
  .tamano {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: var(--space-2);
  }
  .incompleto {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    margin: var(--space-2) 0;
  }
  .incompleto p {
    margin: 0;
    flex-basis: 100%;
  }
  .ruta {
    display: flex;
    gap: var(--space-2);
  }
  .plan {
    margin-top: var(--space-3);
    display: grid;
    gap: var(--space-1);
  }
  .plan p {
    margin: 0;
    font-family: var(--font-mono, monospace);
    font-size: var(--text-caption-size);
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
  .exito {
    color: var(--status-success);
  }
  .tenue {
    color: var(--text-secondary);
  }
</style>
