// Paquete de producción de Mermaid (009 T001, T007 y T009). Se ejecuta en el
// contexto vm del anfitrión de 003 (internal/engines/js): sin require,
// process, red, DOM ni archivos.
//
// Solo se importa lo que se usa (lección de 003 T015): la base sin cargadores
// (`@mermaid-js/mermaid-base/internal`) y los cargadores de las familias
// admitidas. Quedan fuera del paquete el renderizador de texto (ASCII), el
// paquete de zenuml (excluida, D-009-1) y los complementos de interacciones y
// de etiquetas HTML (RF-115), que mermaid no instala por sí mismo.
//
// Cada operación crea su propia instancia con la configuración segura de
// data-model.md (ConfiguracionSegura), fijada aquí por el integrador; el
// texto del diagrama no puede cambiarla (CONFIG_SECURE_KEY). No se compone
// texto para la persona: los avisos llevan el código de mermaid, una variante
// estable y su rango en unidades UTF-16 (RF-101).
import { createInstance, DETECTORS } from "@mermaid-js/mermaid-base/internal";
import inter from "../../../internal/languages/mermaid/fuentes/inter.json";
import jetbrains from "../../../internal/languages/mermaid/fuentes/jetbrains-mono.json";

const VERSION = "13.0.0";

// Cargadores de las familias admitidas, por identificador de complemento.
const CARGADORES = {
  flowchart: () => import("@mermaid-js/diagram-flowchart").then((m) => m.default),
  mindmap: () => import("@mermaid-js/diagram-mindmap").then((m) => m.default),
  architecture: () => import("@mermaid-js/diagram-architecture").then((m) => m.default),
  agentflow: () => import("@mermaid-js/diagram-agentflow").then((m) => m.default),
  c4: () => import("@mermaid-js/diagram-c4").then((m) => m.default),
  kanban: () => import("@mermaid-js/diagram-kanban").then((m) => m.default),
  class: () => import("@mermaid-js/diagram-class").then((m) => m.default),
  er: () => import("@mermaid-js/diagram-er").then((m) => m.default),
  gantt: () => import("@mermaid-js/diagram-gantt").then((m) => m.default),
  info: () => import("@mermaid-js/diagram-info").then((m) => m.default),
  pie: () => import("@mermaid-js/diagram-pie").then((m) => m.default),
  requirement: () => import("@mermaid-js/diagram-requirement").then((m) => m.default),
  sequence: () => import("@mermaid-js/diagram-sequence").then((m) => m.default),
  timeline: () => import("@mermaid-js/diagram-timeline").then((m) => m.default),
  gitGraph: () => import("@mermaid-js/diagram-gitgraph").then((m) => m.default),
  state: () => import("@mermaid-js/diagram-state").then((m) => m.default),
  journey: () => import("@mermaid-js/diagram-journey").then((m) => m.default),
  quadrantChart: () => import("@mermaid-js/diagram-quadrant").then((m) => m.default),
  sankey: () => import("@mermaid-js/diagram-sankey").then((m) => m.default),
  packet: () => import("@mermaid-js/diagram-packet").then((m) => m.default),
  xychart: () => import("@mermaid-js/diagram-xychart").then((m) => m.default),
  block: () => import("@mermaid-js/diagram-block").then((m) => m.default),
  eventmodeling: () => import("@mermaid-js/diagram-eventmodeling").then((m) => m.default),
  treeView: () => import("@mermaid-js/diagram-treeview").then((m) => m.default),
  radar: () => import("@mermaid-js/diagram-radar").then((m) => m.default),
  ishikawa: () => import("@mermaid-js/diagram-ishikawa").then((m) => m.default),
  treemap: () => import("@mermaid-js/diagram-treemap").then((m) => m.default),
  railroad: () => import("@mermaid-js/diagram-railroad").then((m) => m.default),
  venn: () => import("@mermaid-js/diagram-venn").then((m) => m.default),
  wardley: () => import("@mermaid-js/diagram-wardley").then((m) => m.default),
  cynefin: () => import("@mermaid-js/diagram-cynefin").then((m) => m.default),
  usecase: () => import("@mermaid-js/diagram-usecase").then((m) => m.default),
  json: () => import("@mermaid-js/diagram-json").then((m) => m.default),
};

const FILAS = DETECTORS.map((d) => {
  const id = d.id ?? d.type;
  const load = CARGADORES[id];
  return load ? { ...d, id, formats: ["svg"], load } : d;
});

// familiasMermaid publica el orden de detección del paquete para la prueba
// de coherencia con la detección de Go (internal/languages/mermaid).
globalThis.familiasMermaid = () =>
  FILAS.map((d) => ({ tipo: d.type, familia: d.id ?? d.type, cargador: typeof d.load === "function" }));

// Identificador fijo del dibujo: mermaid lo usa como prefijo de todos los
// id del SVG (idPrefix), de modo que la salida no depende de la operación.
const ID_DIBUJO = "mmd";

// Topes de mermaid (limits), fijados por el integrador dentro de D-003-1:
// el texto no puede cambiarlos. Go aplica antes el tope de la fuente.
const LIMITES = {
  maxSourceLength: 1 << 20,
  maxNodes: 10000,
  maxEdges: 25000,
  maxDepth: 100,
  maxOutputLength: 16 << 20,
};

// ConfiguracionSegura de data-model.md. Sin complementos de interacciones
// ni de etiquetas HTML; securityLevel 'stricter' solo admite enlaces
// relativos y rechaza imágenes externas (URL_REFUSED).
function instancia() {
  const m = createInstance(FILAS, undefined, {}, VERSION);
  m.initialize({
    startOnLoad: false,
    securityLevel: "stricter",
    deterministic: true,
    linkSchemes: [],
    limits: LIMITES,
    fontFamily: "Inter, sans-serif",
    fontTables: [inter, jetbrains],
  });
  return m;
}

const rango = (r) =>
  r && Number.isInteger(r.start) && Number.isInteger(r.end) && r.end >= r.start ? [r.start, r.end] : null;

// Localizadores de los avisos que mermaid da sin rango (configuración,
// enlaces e imágenes rechazados y HTML no dibujado): buscan en la fuente el
// fragmento afectado, en orden, para señalar su línea. Del mensaje solo se
// toma la URL citada, para buscarla; el mensaje no sale del paquete.
function localizador(fuente) {
  const usados = new Set();
  const buscar = (aguja) => {
    if (!aguja) return null;
    for (let i = fuente.indexOf(aguja); i >= 0; i = fuente.indexOf(aguja, i + 1)) {
      if (!usados.has(i)) {
        usados.add(i);
        return [i, i + aguja.length];
      }
    }
    return null;
  };
  const etiquetas = /<\/?[A-Za-z][^>\n]*>?/g;
  return (w) => {
    const r = rango(w.range);
    if (r) return r;
    if (w.code === "URL_REFUSED") {
      const m = /^The (?:link|image) ("(?:[^"\\]|\\.)*")/.exec(String(w.message));
      let url = null;
      try {
        url = m ? JSON.parse(m[1]) : null;
      } catch {
        url = null;
      }
      return buscar(url);
    }
    if (w.code === "HTML_NOT_RENDERED") {
      for (let x = etiquetas.exec(fuente); x; x = etiquetas.exec(fuente)) {
        const r = buscar(x[0]);
        if (r) return r;
      }
      return null;
    }
    if (typeof w.path === "string" && w.source !== "initialize") {
      const clave = w.path.split(".").pop();
      return buscar(clave);
    }
    return null;
  };
}

// variante distingue avisos con el mismo código: un URL_REFUSED de imagen
// es un recurso remoto; uno de enlace, un enlace rechazado.
const variante = (w) => (w.code === "URL_REFUSED" && /^The image /.test(String(w.message)) ? "imagen" : "");

function avisos(fuente, lista) {
  const localizar = localizador(fuente);
  const out = [];
  for (const w of lista || []) {
    // Los avisos de la configuración del integrador no son del documento.
    if (w.source === "initialize") continue;
    out.push({
      codigo: String(w.code || ""),
      variante: variante(w),
      clave: typeof w.path === "string" ? w.path.slice(0, 64) : "",
      rango: localizar(w),
    });
  }
  return out;
}

// renderizarMermaid recibe {fuente} y devuelve {tipo, svg, avisos, error}.
// Con una fuente que mermaid rechaza, svg es null y error lleva el código de
// MermaidError y los códigos y rangos de sus diagnósticos. Cualquier otra
// excepción es un fallo del motor.
globalThis.renderizarMermaid = async (entrada) => {
  const fuente = entrada && typeof entrada.fuente === "string" ? entrada.fuente : "";
  const m = instancia();
  let preparado;
  try {
    preparado = await m.prepare(fuente);
  } catch (e) {
    if (!e || typeof e.code !== "string") throw e;
    return {
      tipo: null,
      svg: null,
      avisos: [],
      error: {
        codigo: e.code,
        diagnosticos: (Array.isArray(e.diagnostics) ? e.diagnostics : []).map((x) => ({
          codigo: String(x.code || ""),
          rango: rango(x.range),
        })),
      },
    };
  }
  const r = m.renderSync(fuente, { id: ID_DIBUJO });
  return { tipo: preparado.diagramType, svg: r.svg, avisos: avisos(fuente, r.warnings), error: null };
};
