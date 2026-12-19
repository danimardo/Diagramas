// 004 T011 · RF-050, RF-106, UI-TEST-014/015: diagnósticos en su rango de
// fuente. Cuatro gravedades que se distinguen por icono, forma del subrayado y
// texto, no solo por color (DS-002). Un diagnóstico se retira en cuanto un
// cambio toca su rango y se sustituye por completo al llegar los de la
// revisión nueva. Solo muestra; no decide nada de negocio.
import { Facet, RangeSet, StateEffect, StateField, type ChangeSet, type EditorState, type Extension, type Range } from "@codemirror/state";
import { Decoration, EditorView, GutterMarker, WidgetType, gutter, hoverTooltip, type DecorationSet, type Tooltip } from "@codemirror/view";
import { ICONOS } from "../../design-system/icons";
import type { Gravedad } from "../../shared/diagnosticos/diagnosticos";

export interface DiagnosticoVista {
  desde: number;
  hasta: number;
  gravedad: Gravedad;
  codigo: string;
  /** Texto compuesto en el idioma activo, sin la gravedad. */
  texto: string;
  /** Gravedad en el idioma activo («Error», «Advertencia»…). */
  gravedadTexto: string;
}

/** Sustituye la lista completa; las posiciones son del documento actual. */
export const fijarDiagnosticos = StateEffect.define<readonly DiagnosticoVista[]>();

const orden: Record<Gravedad, number> = { error: 0, advertencia: 1, recomendacion: 2, informacion: 3 };

/** Un cambio toca el rango si lo solapa o inserta dentro; en los extremos solo desplaza, salvo en uno sin extensión. */
function tocaRango(cambios: ChangeSet, desde: number, hasta: number): boolean {
  let toca = false;
  cambios.iterChangedRanges((fromA, toA) => {
    if (desde === hasta ? fromA <= desde && desde <= toA : fromA < hasta && toA > desde) toca = true;
    else if (desde < hasta && fromA === toA && fromA > desde && fromA < hasta) toca = true;
  });
  return toca;
}

/** Traslada los diagnósticos a través de un cambio; los que el cambio toca se retiran. */
export function trasladarDiagnosticos(lista: readonly DiagnosticoVista[], cambios: ChangeSet): DiagnosticoVista[] {
  if (cambios.empty) return [...lista];
  const out: DiagnosticoVista[] = [];
  for (const d of lista) {
    if (tocaRango(cambios, d.desde, d.hasta)) continue;
    out.push({ ...d, desde: cambios.mapPos(d.desde, 1), hasta: cambios.mapPos(d.hasta, -1) });
  }
  return out;
}

function marca(d: DiagnosticoVista, len: number): Range<Decoration> | null {
  const desde = Math.max(0, Math.min(d.desde, len));
  const hasta = Math.max(desde, Math.min(d.hasta, len));
  const attrs = { class: `cm-diag cm-diag-${d.gravedad}`, "data-codigo": d.codigo, "data-gravedad": d.gravedad };
  if (hasta > desde) return Decoration.mark({ attributes: attrs }).range(desde, hasta);
  // Un diagnóstico sin extensión (p. ej. un delimitador que falta) se marca con un punto visible.
  return Decoration.widget({ widget: new PuntoDiagnostico(d), side: 1 }).range(desde);
}

class PuntoDiagnostico extends WidgetType {
  constructor(private readonly d: DiagnosticoVista) {
    super();
  }
  override eq(o: PuntoDiagnostico): boolean {
    return o.d.gravedad === this.d.gravedad && o.d.codigo === this.d.codigo;
  }
  override toDOM(): HTMLElement {
    const s = document.createElement("span");
    s.className = `cm-diag cm-diag-punto cm-diag-${this.d.gravedad}`;
    s.dataset["codigo"] = this.d.codigo;
    s.dataset["gravedad"] = this.d.gravedad;
    s.textContent = "\u200b";
    return s;
  }
  override ignoreEvent(): boolean {
    return false;
  }
}

interface CampoDiag {
  lista: readonly DiagnosticoVista[];
  decos: DecorationSet;
}

function construir(lista: readonly DiagnosticoVista[], len: number): CampoDiag {
  const rangos = lista.map((d) => marca(d, len)).filter((r): r is Range<Decoration> => r !== null);
  return { lista, decos: Decoration.set(rangos, true) };
}

export const campoDiagnosticos = StateField.define<CampoDiag>({
  create: () => ({ lista: [], decos: Decoration.none }),
  update(valor, tr) {
    let lista = valor.lista;
    let cambio = false;
    if (tr.docChanged) {
      lista = trasladarDiagnosticos(lista, tr.changes);
      cambio = true;
    }
    for (const e of tr.effects) {
      if (e.is(fijarDiagnosticos)) {
        lista = e.value.filter((d) => d.desde >= 0 && d.hasta >= d.desde && d.hasta <= tr.newDoc.length);
        cambio = true;
      }
    }
    return cambio ? construir(lista, tr.newDoc.length) : valor;
  },
  provide: (f) => EditorView.decorations.from(f, (v) => v.decos),
});

export function diagnosticosDe(state: EditorState): readonly DiagnosticoVista[] {
  return state.field(campoDiagnosticos, false)?.lista ?? [];
}

/** Diagnósticos que cubren una posición (los de extensión nula, solo en ella), del más grave al menos. */
export function diagnosticosEn(state: EditorState, pos: number): DiagnosticoVista[] {
  return diagnosticosDe(state)
    .filter((d) => (d.desde === d.hasta ? d.desde === pos : d.desde <= pos && pos <= d.hasta))
    .sort((a, b) => orden[a.gravedad] - orden[b.gravedad]);
}

/** Servicios que el editor proporciona a las extensiones de diagnósticos. */
export interface OpcionesDiagnosticos {
  /** Anuncia un texto en la región viva del editor (F8, Narrador). */
  anunciar: (texto: string) => void;
  /** Texto de interfaz para el tooltip. */
  codigoEtiqueta: (d: DiagnosticoVista) => string;
  /** Clic en el icono del margen: abre las correcciones de esa línea. */
  alClicMargen?: (posicion: number) => void;
}

export const opcionesDiagnosticos = Facet.define<OpcionesDiagnosticos, OpcionesDiagnosticos | null>({
  combine: (v) => v[0] ?? null,
});

/** Salta al siguiente (o anterior) diagnóstico y lo anuncia; circular. */
export function saltarDiagnostico(view: EditorView, direccion: 1 | -1): boolean {
  const lista = [...diagnosticosDe(view.state)].sort((a, b) => a.desde - b.desde || a.hasta - b.hasta);
  if (lista.length === 0) return false;
  const pos = view.state.selection.main.from;
  let d: DiagnosticoVista | undefined;
  if (direccion === 1) d = lista.find((x) => x.desde > pos) ?? lista[0];
  else d = [...lista].reverse().find((x) => x.desde < pos) ?? lista.at(-1);
  if (!d) return false;
  view.dispatch({ selection: { anchor: d.desde, head: d.hasta }, effects: EditorView.scrollIntoView(d.desde, { y: "center" }), userEvent: "select" });
  view.focus();
  view.state.facet(opcionesDiagnosticos)?.anunciar(`${d.gravedadTexto}: ${d.texto}`);
  return true;
}

// ---- Margen con icono de gravedad (UI-DEC-008, UI-TEST-015) ----

const LUZ = "<path d=\"M15 14c.2-1 .7-1.7 1.5-2.5 1-.9 1.5-2.2 1.5-3.5A6 6 0 0 0 6 8c0 1 .2 2.2 1.5 3.5.7.7 1.3 1.5 1.5 2.5\"/><path d=\"M9 18h6\"/><path d=\"M10 22h4\"/>"; // Lucide «lightbulb» (ISC)
const ICONO: Record<Gravedad, string> = {
  error: ICONOS["circle-x"],
  advertencia: ICONOS["triangle-alert"],
  recomendacion: LUZ,
  informacion: ICONOS["info"],
};

class MarcaMargen extends GutterMarker {
  constructor(private readonly gravedad: Gravedad, private readonly n: number) {
    super();
  }
  override eq(o: MarcaMargen): boolean {
    return o.gravedad === this.gravedad && o.n === this.n;
  }
  override toDOM(): Node {
    const s = document.createElement("span");
    s.className = `cm-diag-icono cm-diag-icono-${this.gravedad}`;
    if (this.n > 0) s.dataset["gravedad"] = this.gravedad; // el espaciador solo reserva el ancho
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("fill", "none");
    svg.setAttribute("stroke", "currentColor");
    svg.setAttribute("stroke-width", "2");
    svg.setAttribute("stroke-linecap", "round");
    svg.setAttribute("stroke-linejoin", "round");
    svg.setAttribute("aria-hidden", "true");
    svg.innerHTML = ICONO[this.gravedad];
    s.append(svg);
    return s;
  }
}

const margen = gutter({
  class: "cm-diag-margen",
  markers(view) {
    const porLinea = new Map<number, Gravedad>();
    for (const d of diagnosticosDe(view.state)) {
      const linea = view.state.doc.lineAt(Math.min(d.desde, view.state.doc.length)).from;
      const previa = porLinea.get(linea);
      if (!previa || orden[d.gravedad] < orden[previa]) porLinea.set(linea, d.gravedad);
    }
    return RangeSet.of([...porLinea].sort((a, b) => a[0] - b[0]).map(([desde, g]) => new MarcaMargen(g, 1).range(desde)));
  },
  lineMarkerChange: (u) => u.docChanged || u.transactions.some((t) => t.effects.some((e) => e.is(fijarDiagnosticos))),
  initialSpacer: () => new MarcaMargen("informacion", 0),
  domEventHandlers: {
    click(view, linea) {
      view.state.facet(opcionesDiagnosticos)?.alClicMargen?.(linea.from);
      return true;
    },
  },
});

// ---- Descripción al pasar el cursor ----

const descripcion = hoverTooltip((view, pos) => {
  const ds = diagnosticosEn(view.state, pos);
  const primero = ds[0];
  if (!primero) return null;
  const t: Tooltip = {
    pos: primero.desde,
    end: primero.hasta,
    above: true,
    create() {
      const dom = document.createElement("div");
      dom.className = "cm-diag-tooltip";
      for (const d of ds) {
        const f = document.createElement("div");
        f.className = `cm-diag-tooltip__fila cm-diag-tooltip__fila-${d.gravedad}`;
        f.textContent = `${d.gravedadTexto}: ${d.texto} (${d.codigo})`;
        dom.append(f);
      }
      return { dom };
    },
  };
  return t;
}, { hideOnChange: true });

const tema = EditorView.baseTheme({
  ".cm-diag": { textDecorationThickness: "1px", textUnderlineOffset: "0.2em" },
  ".cm-diag-error": { textDecoration: "underline wavy var(--status-danger)" },
  ".cm-diag-advertencia": { textDecoration: "underline wavy var(--status-warning)" },
  ".cm-diag-recomendacion": { textDecoration: "underline dotted var(--text-accent)" },
  ".cm-diag-informacion": { textDecoration: "underline dotted var(--status-info)" },
  ".cm-diag-punto": { display: "inline-block", width: "0.5em", borderBottom: "2px solid currentColor" },
  ".cm-diag-punto.cm-diag-error": { color: "var(--status-danger)", textDecoration: "none" },
  ".cm-diag-punto.cm-diag-advertencia": { color: "var(--status-warning)", textDecoration: "none" },
  ".cm-diag-punto.cm-diag-recomendacion": { color: "var(--text-accent)", textDecoration: "none", borderBottomStyle: "dotted" },
  ".cm-diag-punto.cm-diag-informacion": { color: "var(--status-info)", textDecoration: "none", borderBottomStyle: "dotted" },
  ".cm-diag-margen": { width: "1.4em" },
  ".cm-diag-icono": { display: "inline-flex", width: "1em", height: "1em", verticalAlign: "middle" },
  ".cm-diag-icono svg": { width: "100%", height: "100%" },
  ".cm-diag-icono-error": { color: "var(--status-danger)" },
  ".cm-diag-icono-advertencia": { color: "var(--status-warning)" },
  ".cm-diag-icono-recomendacion": { color: "var(--text-accent)" },
  ".cm-diag-icono-informacion": { color: "var(--status-info)" },
  ".cm-diag-tooltip": { padding: "var(--space-1) var(--space-2)", background: "var(--surface-raised)", color: "var(--text-primary)", border: "1px solid var(--border)", borderRadius: "var(--radius-sm)", maxWidth: "32rem" },
});

/** Subrayado por gravedad, margen con iconos, descripción al pasar el cursor y estado. */
export function extensionDiagnosticos(opciones: OpcionesDiagnosticos): Extension {
  return [campoDiagnosticos, margen, descripcion, tema, opcionesDiagnosticos.of(opciones)];
}
