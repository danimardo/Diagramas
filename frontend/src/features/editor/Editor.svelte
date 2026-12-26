<script lang="ts">
  // 004 T009 · Editor CodeMirror enlazado a la fuente de 002. El texto de la
  // vista es una copia de la fuente de Go: cada edición viaja por
  // AplicarCambios con la revisión base, una sola petición en vuelo y rebase
  // ante DOC-REVISION-OBSOLETA (sincronizacion.ts, T019). Deshacer y rehacer
  // son los de Go (Ctrl+Z, Ctrl+Y). Resaltado (T010), diagnósticos (T011),
  // correcciones (RF-051) y buscador de documento (Ctrl+F).
  import { autocompletion, completionKeymap } from "@codemirror/autocomplete";
  import { defaultKeymap } from "@codemirror/commands";
  import { bracketMatching, foldGutter, foldKeymap } from "@codemirror/language";
  import { Annotation, Compartment, EditorState, type ChangeSet } from "@codemirror/state";
  import { EditorView, drawSelection, highlightActiveLine, highlightActiveLineGutter, highlightSpecialChars, keymap, lineNumbers } from "@codemirror/view";
  import { onMount, untrack } from "svelte";
  import type { Correccion } from "../../shared/contratos-editor";
  import type { DiagnosticoDTO } from "../../shared/contratos-escena";
  import { componerDiagnostico } from "../../shared/diagnosticos/diagnosticos";
  import { FalloDominio } from "../../shared/puertos";
  import { usarPuertosEspacio } from "../../shared/puertos-espacio";
  import { usarPuertosEditor } from "../../shared/puertos-editor";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { aDiagnostico } from "../escena/diagnostico";
  import type { DocumentoAbierto, Espacio } from "../proyectos/espacio.svelte";
  import { extensionBuscador } from "./buscadorDocumento";
  import { extensionAutocompletadoDbml } from "./completado";
  import { campoDiagnosticos, diagnosticosEn, extensionDiagnosticos, fijarDiagnosticos, saltarDiagnostico, trasladarDiagnosticos, type DiagnosticoVista } from "./diagnosticos";
  import { lenguajeDeTipo } from "./lenguajes";
  import MenuCorrecciones, { type ItemMenu } from "./MenuCorrecciones.svelte";
  import { estiloResaltado } from "./resaltado/estilo";
  import { lineaDe } from "./resumenCorreccion";
  import { Sincronizador } from "./sincronizacion";
  import VistaCorrecciones from "./VistaCorrecciones.svelte";
  import { openSearchPanel } from "@codemirror/search";

  interface Props {
    espacio: Espacio;
    documento: DocumentoAbierto;
    /** Diagnósticos de la última escena del documento (003). */
    diagnosticos?: DiagnosticoDTO[];
    /** Revisión sobre la que se pidió esa escena; null si no se conoce. */
    revisionDiagnosticos?: number | null;
    /** Códigos de reglas desactivadas: sus diagnósticos no se muestran (RF-050). */
    inactivas?: ReadonlySet<string> | undefined;
  }

  let { espacio, documento, diagnosticos = [], revisionDiagnosticos = null, inactivas }: Props = $props();

  const i18n = usarTraductor();
  const t = i18n.t;
  const pe = usarPuertosEspacio();
  const ped = usarPuertosEditor();
  // La identidad del documento no cambia durante la vida del editor (la ventana lo recrea por id).
  const id = (() => documento.id)();
  const tipo = (() => documento.tipo)();

  const remoto = Annotation.define<boolean>();
  const lenguaje = new Compartment();
  const solo = new Compartment();
  const etiqueta = new Compartment();
  const frases = new Compartment();

  let host: HTMLDivElement | undefined = $state();
  let view: EditorView | undefined;
  let sync: Sincronizador | undefined;
  let anuncio = $state("");
  let alterna = false;
  let errorSync = $state<string | null>(null);
  let confirmacion = $state("");
  let temporizadorConfirmacion: ReturnType<typeof setTimeout> | undefined;
  let menu = $state<{ items: ItemMenu[]; x: number; y: number } | null>(null);
  let vistaPrevia = $state<{ correcciones: Correccion[]; lineas: Record<string, number> } | null>(null);
  let vistaPreviaAbierta = $state(false);
  let revisionPropuestas = 0;

  function anunciar(texto: string) {
    alterna = !alterna;
    anuncio = alterna ? texto : `${texto}\u00a0`;
  }

  function avisar(texto: string) {
    confirmacion = texto;
    clearTimeout(temporizadorConfirmacion);
    temporizadorConfirmacion = setTimeout(() => (confirmacion = ""), 5000);
  }

  // Todo carácter de control salvo tabulador, salto de línea y retorno de carro: un texto con
  // CRLF conserva su «\r» sin símbolo especial y las posiciones coinciden con las de Go.
  // eslint-disable-next-line no-control-regex -- se listan a propósito los caracteres de control
  const CONTROL = /[\u0000-\u0008\u000b\u000c\u000e-\u001f\u007f-\u009f\u00ad\u061c\u200b\u200e\u200f\u2028\u2029\u202d\u202e\u2066\u2067\u2069\ufeff\ufff9-\ufffc]/gu;

  const FRASES: Record<string, Record<string, string>> = {
    es: { "Fold line": "Plegar línea", "Unfold line": "Desplegar línea", "folded code": "código plegado", unfold: "desplegar", "Folded lines": "Líneas plegadas", "Unfolded lines": "Líneas desplegadas", to: "a" },
    en: {},
    pt: { "Fold line": "Dobrar linha", "Unfold line": "Desdobrar linha", "folded code": "código dobrado", unfold: "desdobrar", "Folded lines": "Linhas dobradas", "Unfolded lines": "Linhas desdobradas", to: "a" },
    fr: { "Fold line": "Replier la ligne", "Unfold line": "Déplier la ligne", "folded code": "code replié", unfold: "déplier", "Folded lines": "Lignes repliées", "Unfolded lines": "Lignes dépliées", to: "à" },
  };

  const tema = EditorView.theme({
    "&": { height: "100%", color: "var(--text-primary)", backgroundColor: "var(--surface)", fontSize: "var(--text-code-size)" },
    ".cm-scroller": { fontFamily: "var(--font-mono)", lineHeight: "var(--text-code-leading)", overflow: "auto" },
    ".cm-content": { caretColor: "var(--text-primary)", padding: "var(--space-2) 0" },
    ".cm-cursor, .cm-dropCursor": { borderLeftColor: "var(--text-primary)" },
    "&.cm-focused": { outline: "var(--focus-width) solid var(--focus)", outlineOffset: "calc(var(--focus-width) * -1)" },
    ".cm-gutters": { backgroundColor: "var(--surface-sunken)", color: "var(--text-secondary)", border: "none" },
    ".cm-activeLine": { backgroundColor: "color-mix(in srgb, var(--surface-accent-subtle) 60%, transparent)" },
    ".cm-activeLineGutter": { backgroundColor: "var(--surface-accent-subtle)", color: "var(--text-primary)" },
    ".cm-selectionBackground": { backgroundColor: "color-mix(in srgb, var(--interactive-primary) 28%, transparent)" },
    "&.cm-focused .cm-selectionBackground": { backgroundColor: "color-mix(in srgb, var(--interactive-primary) 38%, transparent)" },
    ".cm-foldPlaceholder": { backgroundColor: "var(--surface-sunken)", color: "var(--text-secondary)", border: "1px solid var(--border)" },
    ".cm-tooltip": { color: "var(--text-primary)" },
  });

  /** Solo lectura: ninguna edición del usuario ni programática; los cambios que llegan de Go sí pasan. */
  const soloLectura = (ro: boolean) => [EditorState.readOnly.of(ro), EditorState.changeFilter.of((tr) => !ro || tr.annotation(remoto) === true)];

  function vistaDeDiagnosticos(): DiagnosticoVista[] {
    return diagnosticos
      .filter((d) => d.rango && !inactivas?.has(d.codigo))
      .map((d) => {
        const c = componerDiagnostico(i18n, aDiagnostico(d));
        return { desde: d.rango!.desde, hasta: d.rango!.hasta, gravedad: d.gravedad, codigo: d.codigo, texto: c.texto, gravedadTexto: c.gravedad };
      });
  }

  /** Lleva los diagnósticos de la revisión que los produjo al texto que se ve ahora. */
  function trasladar(lista: DiagnosticoVista[], revision: number | null): DiagnosticoVista[] {
    if (!sync || revision === null) return [];
    const cambios = sync.cambiosDesde(revision);
    return cambios ? trasladarDiagnosticos(lista, cambios) : [];
  }

  $effect(() => {
    // Sustituye la lista completa con la última escena; una respuesta de una revisión
    // anterior se traslada y pierde lo que el texto actual ya cambió (UI-TEST-019).
    void diagnosticos;
    void inactivas;
    void i18n.idioma;
    const revision = untrack(() => revisionDiagnosticos);
    untrack(() => {
      if (!view) return;
      view.dispatch({ effects: fijarDiagnosticos.of(trasladar(vistaDeDiagnosticos(), revision)) });
    });
  });

  $effect(() => {
    // La fuente puede cambiar fuera de esta vista (deshacer, otra vista, recarga).
    void documento.revision;
    void documento.texto;
    untrack(() => void sync?.reconciliar());
  });

  $effect(() => {
    const ro = documento.soloLectura;
    untrack(() => view?.dispatch({ effects: solo.reconfigure(soloLectura(ro)) }));
  });

  $effect(() => {
    const nombre = documento.nombre;
    const texto = t("documento.texto", { nombre });
    const idioma = i18n.idioma;
    untrack(() =>
      view?.dispatch({ effects: [etiqueta.reconfigure(EditorView.contentAttributes.of({ "aria-label": texto })), frases.reconfigure(EditorState.phrases.of(FRASES[idioma] ?? {}))] }),
    );
  });

  async function deshacer(rehacer: boolean) {
    await sync?.vaciar();
    await espacio.deshacer(id, rehacer);
    await sync?.reconciliar();
  }

  /** Muestra la posición pedida (primer error, resultado de búsqueda). Con `revision`, la traslada al texto actual. */
  export function irA(rango: { desde: number; hasta: number }, revision?: number | null): void {
    if (!view) return;
    let { desde, hasta } = rango;
    if (revision !== undefined && revision !== null) {
      const c = sync?.cambiosDesde(revision);
      if (c) {
        desde = c.mapPos(desde, 1);
        hasta = c.mapPos(hasta, -1);
      }
    }
    const len = view.state.doc.length;
    desde = Math.max(0, Math.min(desde, len));
    hasta = Math.max(desde, Math.min(hasta, len));
    view.dispatch({ selection: { anchor: desde, head: hasta }, effects: EditorView.scrollIntoView(desde, { y: "center" }), userEvent: "select" });
    view.focus();
  }

  export function enfocar(): void {
    view?.focus();
  }

  export function abrirBuscador(): void {
    if (view) openSearchPanel(view);
  }

  // ---- Correcciones (RF-051, UI-DEC-008) ----

  async function proponer(): Promise<{ todas: Correccion[]; revision: number } | null> {
    if (!sync || !view) return null;
    await sync.vaciar();
    const revision = sync.revision;
    try {
      const todas = await ped.correcciones.proponer(id, revision);
      revisionPropuestas = revision;
      if (sync.pendiente || sync.revision !== revision) {
        avisar(t("correccion.caducada"));
        return null;
      }
      return { todas, revision };
    } catch (e) {
      avisar(e instanceof FalloDominio && e.codigo === "DOC-REVISION-OBSOLETA" ? t("correccion.caducada") : t("correccion.fallo", { codigo: e instanceof FalloDominio ? e.codigo : "APP-ERROR" }));
      return null;
    }
  }

  async function abrirMenuCorrecciones(pos?: number): Promise<boolean> {
    if (!view) return false;
    const posicion = pos ?? view.state.selection.main.head;
    const delPunto = diagnosticosEn(view.state, posicion);
    let base: { left: number; bottom: number } | DOMRect;
    try {
      base = view.coordsAtPos(posicion) ?? view.dom.getBoundingClientRect();
    } catch {
      // Sin diseño medible (entornos sin geometría): el menú se coloca en la esquina del editor.
      base = view.dom.getBoundingClientRect();
    }
    const x = "left" in base ? base.left : 0;
    const y = "bottom" in base ? base.bottom : 0;
    const p = await proponer();
    if (!p || !view) return true;
    const codigos = new Set(delPunto.map((d) => d.codigo));
    const doc = view.state.doc;
    const items = p.todas
      .filter((c) => codigos.has(c.diagnosticoCodigo))
      .map((c) => ({
        correccion: c,
        linea: lineaDe(doc, c.diferencias[0]?.desde ?? 0),
        delMismoTipo: p.todas.filter((o) => o.diagnosticoCodigo === c.diagnosticoCodigo).length,
      }));
    menu = { items, x, y };
    return true;
  }

  function cerrarMenu() {
    menu = null;
    view?.focus();
  }

  async function aplicar(ids: string[]) {
    menu = null;
    vistaPreviaAbierta = false;
    if (!sync) return;
    await sync.vaciar();
    try {
      await ped.correcciones.aplicar(id, revisionPropuestas || sync.revision, ids);
      await espacio.recargar(id);
      await sync.reconciliar();
      avisar(ids.length === 1 ? t("correccion.confirmacion.una") : t("correccion.confirmacion.varias", { n: ids.length }));
      anunciar(t("editor.anuncio.correccionAplicada"));
    } catch (e) {
      const codigo = e instanceof FalloDominio ? e.codigo : "APP-ERROR";
      avisar(codigo === "DOC-REVISION-OBSOLETA" || codigo === "COR-YA-NO-APLICABLE" ? t("correccion.caducada") : t("correccion.fallo", { codigo }));
    }
    view?.focus();
  }

  async function aplicarUna(c: Correccion) {
    await aplicar([c.id]);
  }

  async function aplicarTodos(codigo: string) {
    menu = null;
    const p = await proponer();
    if (!p || !view) return;
    const delTipo = p.todas.filter((c) => c.diagnosticoCodigo === codigo);
    const lineas = Object.fromEntries(delTipo.map((c) => [c.id, lineaDe(view!.state.doc, c.diferencias[0]?.desde ?? 0)]));
    vistaPrevia = { correcciones: delTipo, lineas };
    vistaPreviaAbierta = true;
  }

  onMount(() => {
    if (!host) return;
    const s = new Sincronizador({
      texto: documento.texto,
      revision: documento.revision,
      puerto: {
        aplicar: (x) => pe.documentos.aplicarCambios({ documentoId: id, revisionBase: x.revisionBase, cambios: x.cambios, grupo: `${id}:${x.grupo}`, origen: "codigo" }),
        leer: async () => {
          const d = await pe.documentos.abrir({ documentoId: id });
          return { texto: d.texto, revision: d.revision };
        },
      },
      alRemoto: (c: ChangeSet) => view?.dispatch({ changes: c, annotations: remoto.of(true) }),
      alConfirmar: (texto, revision, propio) => espacio.adoptar(id, texto, revision, propio),
      alError: (c) => (errorSync = c),
      externo: () => {
        const d = espacio.documento(id);
        return d ? { texto: d.texto, revision: d.revision } : null;
      },
    });
    sync = s;
    const soltarVaciado = espacio.registrarVaciado(id, () => s.vaciar());

    const sel = espacio.seleccion(id);
    const max = documento.texto.length;
    const v = new EditorView({
      parent: host,
      state: EditorState.create({
        doc: documento.texto,
        ...(sel ? { selection: { anchor: Math.min(sel.desde, max), head: Math.min(sel.hasta, max) } } : {}),
        extensions: [
          EditorState.lineSeparator.of("\n"),
          highlightSpecialChars({ specialChars: CONTROL }),
          lineNumbers(),
          highlightActiveLine(),
          highlightActiveLineGutter(),
          drawSelection(),
          bracketMatching(),
          foldGutter(),
          keymap.of([
            { key: "F8", run: (x) => saltarDiagnostico(x, 1) },
            { key: "Shift-F8", run: (x) => saltarDiagnostico(x, -1) },
            { key: "Mod-.", run: () => (void abrirMenuCorrecciones(), true) },
            { key: "Mod-z", run: () => (void deshacer(false), true), preventDefault: true },
            { key: "Mod-y", run: () => (void deshacer(true), true), preventDefault: true },
            { key: "Mod-Shift-z", run: () => (void deshacer(true), true), preventDefault: true },
            ...completionKeymap,
            ...foldKeymap,
            ...defaultKeymap,
          ]),
          extensionBuscador((...a) => t(...a)),
          lenguaje.of([lenguajeDeTipo(tipo, documento.texto), tipo === "dbml" ? extensionAutocompletadoDbml() : autocompletion({ override: [], icons: false })]),
          estiloResaltado,
          extensionDiagnosticos({
            anunciar,
            codigoEtiqueta: (d) => d.codigo,
            alClicMargen: (pos) => void abrirMenuCorrecciones(pos),
          }),
          // Solo lectura sin quitar `editable`: el texto sigue enfocable, con cursor y selección por teclado (accesibilidad).
          solo.of(soloLectura(documento.soloLectura)),
          etiqueta.of(EditorView.contentAttributes.of({ "aria-label": t("documento.texto", { nombre: documento.nombre }) })),
          // El texto ya es el único elemento enfocable del editor (contenteditable). Declarar su tabindex=0 deja a la herramienta de
          // accesibilidad ver el contenido enfocable del área desplazable `.cm-scroller` (que CodeMirror deja en tabindex=-1),
          // sin añadir una parada de tabulación ni un segundo nombre.
          EditorView.contentAttributes.of({ tabindex: "0" }),
          frases.of(EditorState.phrases.of(FRASES[i18n.idioma] ?? {})),
          tema,
          EditorView.updateListener.of((u) => {
            for (const tr of u.transactions) if (tr.docChanged && !tr.annotation(remoto)) s.local(tr.changes);
            if (u.selectionSet) {
              const r = u.state.selection.main;
              espacio.recordarSeleccion(id, r.from, r.to);
            }
          }),
        ],
      }),
    });
    view = v;
    if (sel) v.dispatch({ effects: EditorView.scrollIntoView(Math.min(sel.hasta, max), { y: "center" }) });
    v.dispatch({ effects: fijarDiagnosticos.of(trasladar(vistaDeDiagnosticos(), untrack(() => revisionDiagnosticos))) });
    return () => {
      // Al cambiar de pestaña la vista se destruye: lo pendiente se envía antes de cerrar el sincronizador,
      // y guardar o cerrar el documento esperan a ese envío.
      soltarVaciado();
      const fin = s.vaciar().catch(() => {}).then(() => s.cerrar());
      const soltarFin = espacio.registrarVaciado(id, () => fin);
      void fin.then(soltarFin);
      clearTimeout(temporizadorConfirmacion);
      v.destroy();
      view = undefined;
      sync = undefined;
    };
  });

  // Los tipos de campo se importan para que el bundler los conserve; no se usan fuera de este módulo.
  void campoDiagnosticos;
</script>

<div class="editor" data-documento={id}>
  <div class="editor__host" bind:this={host}></div>
  {#if errorSync}
    <p class="editor__fallo" role="alert">{t("editor.fallo", { codigo: errorSync })}</p>
  {/if}
  {#if confirmacion}
    <p class="editor__confirmacion" role="status" data-confirmacion>{confirmacion}</p>
  {/if}
  <div class="editor__vivo" role="status" aria-live="polite" data-anuncio>{anuncio}</div>
  {#if menu}
    <MenuCorrecciones items={menu.items} x={menu.x} y={menu.y} onAplicar={aplicarUna} onTodos={aplicarTodos} onCerrar={cerrarMenu} />
  {/if}
  {#if vistaPrevia}
    <VistaCorrecciones
      bind:open={vistaPreviaAbierta}
      correcciones={vistaPrevia.correcciones}
      lineas={vistaPrevia.lineas}
      onAplicar={aplicar}
      onCerrar={() => {
        vistaPreviaAbierta = false;
        view?.focus();
      }}
    />
  {/if}
</div>

<style>
  .editor {
    position: relative;
    display: grid;
    grid-template-rows: minmax(0, 1fr) auto;
    height: 100%;
    min-height: 0;
  }
  .editor__host {
    min-height: 0;
    overflow: hidden;
  }
  .editor__fallo {
    margin: 0;
    padding: var(--space-1) var(--space-4);
    color: var(--text-danger);
    background: var(--surface-sunken);
    font-size: var(--text-caption-size);
  }
  .editor__confirmacion {
    position: absolute;
    right: var(--space-4);
    bottom: var(--space-4);
    margin: 0;
    padding: var(--space-2) var(--space-3);
    background: var(--surface-raised);
    color: var(--text-primary);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
    box-shadow: var(--shadow-floating);
  }
  /* Región viva para Narrador: oculta a la vista, presente para las tecnologías de apoyo. */
  .editor__vivo {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
</style>
