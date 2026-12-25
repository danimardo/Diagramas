<script lang="ts">
  // 010 · Sección «Edición» del inspector (UI-SCR-008, UI-DEC-013 T2 y T3):
  // renombrado en línea (F2), operaciones de la matriz de RF-116 con su estado
  // y, si no se admiten, deshabilitadas con su motivo. Con la escena obsoleta
  // los cambios gráficos se deshabilitan («La vista está obsoleta: corrige la
  // fuente») y la edición textual sigue disponible (RF-ACL-075).
  import { tick, untrack } from "svelte";
  import { Button } from "../../design-system";
  import type { CapacidadDTO } from "../../shared/contratos-edicion";
  import type { TablaDetalleDTO } from "../../shared/contratos-modelo";
  import type { EscenaDTO } from "../../shared/contratos-escena";
  import { usarTraductor, type ClaveTexto } from "../../shared/i18n/index.svelte";
  import { es as CATALOGO_ES } from "../../shared/i18n/locales/es";
  import type { EstadoLienzo } from "../lienzo/estado.svelte";
  import type { EstadoEdicion } from "./edicion.svelte";
  import { nombreOperacion, textoErrorEdicion, textoMotivo } from "./errores";

  interface Props {
    estado: EstadoEdicion;
    estadoLienzo: EstadoLienzo;
    escena: EscenaDTO;
    documentoId: string;
    revision: number;
    soloLectura?: boolean;
    nombreDe: (documentoId: string) => string;
    /** Detalle de las tablas DBML: tipo y nulabilidad de cada columna. */
    detalle?: ReadonlyMap<string, TablaDetalleDTO> | undefined;
  }
  let { estado, estadoLienzo, escena, documentoId, revision, soloLectura = false, nombreDe, detalle }: Props = $props();
  const t = usarTraductor().t;

  const obsoleta = $derived(escena.estado === "obsoleta");
  const ids = $derived(estadoLienzo.seleccion.ids);
  const elemento = $derived(ids.length === 1 ? escena.elementos.find((e) => e.id === ids[0]) : undefined);

  // Una columna se nombra con su tabla (006 RF-055h).
  const esColumna = $derived(elemento?.tipo === "columna");
  const nombreElemento = $derived.by(() => {
    if (!elemento) return "";
    const propio = elemento.etiqueta ?? elemento.id;
    const tabla = esColumna ? escena.elementos.find((e) => e.id === elemento.padre)?.etiqueta : undefined;
    return tabla ? `${tabla}.${propio}` : propio;
  });
  const columna = $derived(esColumna && elemento?.padre ? detalle?.get(elemento.padre)?.columnas.find((c) => c.id === elemento.id) : undefined);

  $effect(() => {
    const id = documentoId;
    void revision;
    untrack(() => void estado.cargarCapacidades(id));
  });

  type Clase = "renombrar" | "borrar" | "visual" | "otra";
  const clase = (op: string): Clase =>
    op.startsWith("renombrar") || op === "cambiar-etiqueta" ? "renombrar" : op.startsWith("borrar") ? "borrar" : op === "mover" || op.startsWith("mover-") || op === "redimensionar" ? "visual" : "otra";
  const etiquetaOp = (op: string) => nombreOperacion(t, op) ?? op;
  const PORQUE_NO: Record<string, ClaveTexto> = {
    ambigua: "edicion.noAdmitida.ambigua",
    "sin-editor": "edicion.noAdmitida.sinEditor",
    "contenido-ejecutable": "edicion.noAdmitida.ejecutable",
    "fuente-con-errores": "edicion.noAdmitida.fuenteConErrores",
  };
  const motivoMatriz = (c: CapacidadDTO) => {
    const m = c.motivo;
    if (!m) return t("edicion.noAdmitida.generico");
    if (PORQUE_NO[m]) return t(PORQUE_NO[m]!);
    // Los códigos de cada lenguaje tienen su texto en el catálogo de diagnósticos.
    const clave = `diag.${m}`;
    return clave in CATALOGO_ES ? t(clave as ClaveTexto) : t("edicion.noAdmitida.codigo", { codigo: m });
  };
  /** La operación solo se ofrece para el tipo de elemento al que se refiere su nombre. */
  const aplicaA = (op: string, tipo: string | undefined): boolean => {
    if (tipo === undefined) return true;
    if (op.endsWith("-tabla")) return tipo === "tabla";
    if (op.endsWith("-columna")) return tipo === "columna";
    if (op.endsWith("-relacion")) return tipo === "relacion";
    return true;
  };

  /** El atajo solo se anuncia donde el lienzo redimensiona (motor de grafos con DBML y BPMN). */
  const conAtajoTamano = (c: CapacidadDTO) => c.operacion === "redimensionar" && (c.lenguaje === "dbml" || c.lenguaje === "bpmn");

  /** 010 T022 · En secuencias, flechas separan participantes y Alt+flechas cambian su anchura. */
  const conAtajoSecuencia = (c: CapacidadDTO) => c.operacion === "mover-redimensionar" && elemento?.tipo.startsWith("participante-");

  interface Fila {
    cap: CapacidadDTO;
    clase: Clase;
    deshabilitada: boolean;
    motivo: string;
  }
  const filas = $derived.by<Fila[]>(() =>
    estado.capacidades.map((cap) => {
      const c = clase(cap.operacion);
      let motivo = "";
      if (cap.estado === "no-admitida") motivo = motivoMatriz(cap);
      else if (soloLectura) motivo = t("edicion.motivo.documentoSoloLectura");
      else if (obsoleta) motivo = t("edicion.motivo.obsoleta");
      else if ((c === "renombrar" || c === "borrar") && !elemento) motivo = t("edicion.motivo.sinElemento");
      return { cap, clase: c, deshabilitada: motivo !== "", motivo };
    }),
  );
  // Solo se dibujan como control las operaciones que esta interfaz sabe ejecutar
  // y las no admitidas, que deben explicar su motivo (RF-116, CA-116).
  const controles = $derived(filas.filter((f) => f.cap.estado === "no-admitida" || (f.clase !== "otra" && !(esColumna && f.clase === "visual") && aplicaA(f.cap.operacion, elemento?.tipo))));

  // — Tipo y nulabilidad de una columna —
  const filaTipo = $derived(columna ? filas.find((f) => f.cap.operacion === "cambiar-tipo") : undefined);
  const filaNulos = $derived(columna ? filas.find((f) => f.cap.operacion === "cambiar-nulabilidad") : undefined);
  const motivoNulos = $derived(filaNulos?.motivo || (columna?.pk ? t("edicion.columna.pk") : ""));
  let tipoDato = $state("");
  const tipoVigente = $derived(columna?.tipo ?? "");
  const columnaId = $derived(columna?.id);
  $effect(() => {
    void columnaId;
    tipoDato = tipoVigente;
  });
  async function cambiarColumna(operacion: string, parametros: Record<string, string>, titulo: string) {
    if (!elemento || ocupado) return;
    ocupado = true;
    await estado.proponer({ tipo: operacion, documentoId, revision, elementoId: elemento.id, parametros }, titulo);
    ocupado = false;
  }
  function cambiarTipo() {
    const nuevo = tipoDato.trim();
    if (!filaTipo || filaTipo.deshabilitada || nuevo === "" || nuevo === tipoVigente) return;
    void cambiarColumna("cambiar-tipo", { tipo: nuevo }, t("edicion.columna.tipo.titulo", { nombre: nombreElemento }));
  }
  function cambiarNulos() {
    if (!columna || motivoNulos) return;
    void cambiarColumna("cambiar-nulabilidad", { nulable: String(!columna.nulable) }, t("edicion.columna.nulos.titulo", { nombre: nombreElemento }));
  }

  // — Renombrado en línea —
  let renombrando = $state(false);
  let nombre = $state("");
  let error = $state<{ codigo: string; parametros?: Record<string, string> | undefined } | null>(null);
  let campo = $state<HTMLInputElement | undefined>();
  let ocupado = $state(false);
  const puedeRenombrar = $derived(filas.some((f) => f.clase === "renombrar" && !f.deshabilitada));

  async function abrirRenombrar() {
    if (!elemento || !puedeRenombrar) return;
    nombre = elemento.etiqueta ?? "";
    error = null;
    renombrando = true;
    await tick();
    campo?.focus();
    campo?.select();
  }
  let vistoF2 = 0;
  $effect(() => {
    const n = estado.renombrarSolicitado;
    if (n === vistoF2) return;
    vistoF2 = n;
    untrack(() => void abrirRenombrar());
  });
  // Cambiar de elemento o de documento cierra el campo. Un dibujo o una revisión
  // nuevos traen otros objetos con los mismos identificadores y no deben
  // cerrarlo: se comparan los valores, no los objetos.
  const elementoId = $derived(elemento?.id);
  const documentoAbierto = $derived(documentoId);
  $effect(() => {
    void elementoId;
    void documentoAbierto;
    untrack(() => {
      renombrando = false;
      error = null;
    });
  });

  function cerrarRenombrar() {
    renombrando = false;
    error = null;
  }
  async function confirmarRenombrar() {
    if (!elemento || ocupado) return;
    const nuevo = nombre.trim();
    if (nuevo === "" || nuevo === elemento.etiqueta) {
      cerrarRenombrar();
      return;
    }
    ocupado = true;
    const titulo = t("edicion.renombrar.titulo", { antes: nombreElemento, despues: nuevo });
    // Las tablas DBML se renombran con sus referencias en el proyecto (RF-049); el
    // resto cambia su etiqueta con la edición mínima del adaptador del lenguaje.
    const fila = filas.find((f) => f.clase === "renombrar" && !f.deshabilitada && aplicaA(f.cap.operacion, elemento.tipo));
    const r =
      elemento.tipo === "tabla" && fila?.cap.lenguaje === "dbml"
        ? await estado.renombrar(documentoId, elemento.id, nuevo, titulo)
        : fila
          ? await estado.proponer({ tipo: fila.cap.operacion, documentoId, revision, elementoId: elemento.id, parametros: { nombre: nuevo, etiqueta: nuevo } }, titulo)
          : ({ tipo: "fallo", fallo: { codigo: "EDI-NO-ADMITIDA" } } as const);
    ocupado = false;
    if (r.tipo === "fallo") {
      // Nombre duplicado o no válido: error junto al campo y se conserva el nombre anterior.
      error = r.fallo;
      campo?.focus();
      return;
    }
    cerrarRenombrar();
  }

  // — Borrar —
  async function borrar(f: Fila) {
    if (!elemento) return;
    await estado.proponer({ tipo: f.cap.operacion, documentoId, revision, elementoId: elemento.id }, t("edicion.borrar.titulo", { nombre: nombreElemento }));
  }
  function revelar() {
    if (elemento) estadoLienzo.seleccion.pedirRevelar(elemento.id);
  }
  function pulsar(f: Fila) {
    if (f.deshabilitada) return;
    if (f.clase === "renombrar") void abrirRenombrar();
    else if (f.clase === "borrar") void borrar(f);
    else revelar();
  }

  const informe = $derived(estado.informe);
  const aviso = $derived(estado.aviso);
  async function deshacer() {
    await estado.deshacer();
  }
</script>

<section class="edi" aria-label={t("edicion.seccion")} data-seccion="edicion">
  <h2 class="edi__titulo">{t("edicion.seccion")}</h2>
  {#if obsoleta}
    <p class="edi__obsoleta" data-testid="edicion-obsoleta">{t("edicion.motivo.obsoleta")}</p>
  {/if}
  {#if esColumna}
    <h3 class="edi__subtitulo">{t("edicion.columna.titulo", { nombre: nombreElemento })}</h3>
  {/if}
  {#if renombrando && elemento}
    <form
      class="edi__renombrar"
      onsubmit={(e) => {
        e.preventDefault();
        void confirmarRenombrar();
      }}
    >
      <label for="edicion-nombre">{t("edicion.renombrar.campo", { nombre: nombreElemento })}</label>
      <input
        id="edicion-nombre"
        bind:this={campo}
        type="text"
        maxlength="256"
        bind:value={nombre}
        aria-invalid={error ? "true" : undefined}
        aria-describedby={error ? "edicion-nombre-error" : undefined}
        onkeydown={(e) => {
          if (e.key === "Escape") {
            e.stopPropagation();
            cerrarRenombrar();
          }
        }}
      />
      <div class="edi__acciones">
        <Button variant="primary" size="sm" type="submit" disabled={ocupado}>{t("edicion.renombrar.aceptar")}</Button>
        <Button variant="secondary" size="sm" type="button" onclick={cerrarRenombrar}>{t("edicion.cancelar")}</Button>
      </div>
      <p id="edicion-nombre-error" class="edi__error" role="alert" data-codigo={error?.codigo}>
        {#if error}{t("edicion.renombrar.conservado", { motivo: textoErrorEdicion(t, error.codigo, error.parametros) })}{/if}
      </p>
    </form>
  {/if}
  <ul class="edi__lista" aria-label={t("edicion.operaciones")}>
    {#each controles as f (f.cap.operacion)}
      {@const motivoId = `edicion-motivo-${f.cap.operacion}`}
      <li class="edi__fila" data-operacion={f.cap.operacion} data-estado={f.cap.estado}>
        <Button
          variant="secondary"
          size="sm"
          disabled={f.deshabilitada}
          aria-describedby={f.deshabilitada ? motivoId : undefined}
          title={f.deshabilitada ? f.motivo : undefined}
          onclick={() => pulsar(f)}
        >
          {etiquetaOp(f.cap.operacion)}{f.clase === "renombrar" ? " (F2)" : ""}{conAtajoTamano(f.cap) ? ` (${t("edicion.atajo.redimensionar")})` : ""}{conAtajoSecuencia(f.cap) ? ` (${t("edicion.atajo.secuencia")})` : ""}
        </Button>
        {#if f.deshabilitada}
          <span class="edi__motivo" id={motivoId}>{f.motivo}</span>
        {:else if f.cap.estado === "admitida-con-diferencias" || f.cap.estado === "con-diferencias"}
          <span class="edi__motivo">{t("edicion.conDiferencias")}</span>
        {/if}
      </li>
    {/each}
  </ul>
  {#if columna && filaTipo}
    <form
      class="edi__renombrar"
      onsubmit={(e) => {
        e.preventDefault();
        cambiarTipo();
      }}
    >
      <label for="edicion-tipo">{t("edicion.columna.tipo")}</label>
      <input id="edicion-tipo" type="text" maxlength="256" bind:value={tipoDato} disabled={filaTipo.deshabilitada} />
      <div class="edi__fila">
        <Button variant="secondary" size="sm" type="submit" disabled={filaTipo.deshabilitada || ocupado} aria-describedby={filaTipo.deshabilitada ? "edicion-motivo-cambiar-tipo" : undefined}>{t("edicion.op.cambiarTipo")}</Button>
        {#if filaTipo.deshabilitada}<span class="edi__motivo" id="edicion-motivo-cambiar-tipo">{filaTipo.motivo}</span>{/if}
      </div>
    </form>
  {/if}
  {#if columna && filaNulos}
    <div class="edi__fila">
      <span>{t(columna.nulable ? "edicion.columna.nulos.si" : "edicion.columna.nulos.no")}</span>
      <Button variant="secondary" size="sm" disabled={motivoNulos !== "" || ocupado} aria-describedby={motivoNulos ? "edicion-motivo-cambiar-nulabilidad" : undefined} onclick={cambiarNulos}>
        {t(columna.nulable ? "edicion.columna.exigirValor" : "edicion.columna.permitirNulos")}
      </Button>
      {#if motivoNulos}<span class="edi__motivo" id="edicion-motivo-cambiar-nulabilidad">{motivoNulos}</span>{/if}
    </div>
  {/if}
  <div class="edi__informe" role="status" data-testid="edicion-informe">
    {#if informe}
      <span data-estado={informe.documentos.length > 0 ? "aplicado" : "ninguno"}>{informe.documentos.length > 0 ? t("edicion.informe.aplicado", { n: informe.documentos.length }) : t("edicion.informe.ninguno")}</span>
      {#each informe.omitidos as o (o.grupoId)}
        <span class="edi__omitido" data-estado="omitido">{t("edicion.informe.omitido", { grupo: o.documentos.length > 0 ? o.documentos.map(nombreDe).join(", ") : o.grupoId, motivo: textoMotivo(t, o.motivo) || (o.codigo ?? "") })}</span>
      {/each}
      {#if informe.operacionId}
        <Button variant="secondary" size="sm" onclick={() => void deshacer()}>{t("edicion.deshacer")}</Button>
      {/if}
    {:else if aviso?.tipo === "info"}
      <span>{t("edicion.deshecho")}</span>
    {/if}
  </div>
  {#if aviso?.tipo === "error" && aviso.fallo}
    <div role="alert" class="edi__error">
      <span data-codigo={aviso.fallo.codigo}>{textoErrorEdicion(t, aviso.fallo.codigo, aviso.fallo.parametros ? { ...aviso.fallo.parametros, documento: nombreDe(aviso.fallo.parametros["documentoId"] ?? "") } : undefined)}</span>
    </div>
  {/if}
</section>

<style>
  .edi {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-2);
  }
  .edi__titulo {
    margin: 0;
    font-size: var(--text-body-size);
  }
  .edi__subtitulo {
    margin: 0;
    font-size: var(--text-body-sm-size);
    color: var(--text-secondary);
  }
  .edi__lista {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    gap: var(--space-1);
  }
  .edi__fila {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
  .edi__motivo,
  .edi__obsoleta {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-body-sm-size);
  }
  .edi__renombrar {
    display: grid;
    gap: var(--space-1);
  }
  .edi__acciones {
    display: flex;
    gap: var(--space-2);
  }
  .edi__error {
    margin: 0;
    color: var(--text-danger);
    font-size: var(--text-body-sm-size);
  }
  .edi__informe {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    align-items: center;
    font-size: var(--text-body-sm-size);
  }
</style>
