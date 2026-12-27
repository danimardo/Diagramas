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
  return {
    tipo: preparado.diagramType,
    svg: r.svg,
    avisos: avisos(fuente, r.warnings),
    error: null,
    escena: {
      ...escena(r.svg, rangosAst(preparado.parse && preparado.parse.ast), formasAst(preparado.parse && preparado.parse.ast)),
      estilos: estilosAst(preparado.parse && preparado.parse.ast, fuente),
    },
    simbolos: simbolos(preparado.parse && preparado.parse.symbols),
  };
};

// simbolos publica las definiciones y referencias del analizador de la
// familia (`ParseResult.symbols`) para la búsqueda estructural de 004.
function simbolos(lista) {
  const out = [];
  for (const x of Array.isArray(lista) ? lista : []) {
    if (out.length >= MAX_ELEMENTOS) break;
    const r = rango(x && x.range);
    if (!r || typeof x.name !== "string" || x.name === "") continue;
    out.push({ nombre: x.name.slice(0, 200), tipo: String(x.kind || "").slice(0, 64), rango: r, definicion: x.role === "def" });
  }
  return out;
}

// ---------------------------------------------------------------------------
// Escena (R-004, T009). mermaid devuelve SVG; la escena se reconstruye sin
// conocer cada familia: un elemento del SVG con `data-ast` es un elemento
// de la escena y su rango es el del nodo del AST con ese identificador
// (`AstNode.id`, `range`); la geometría sale de las formas del subárbol con
// las traslaciones acumuladas. Un `data-ast` de relación (`e:A>B`,
// `edge:a->b`, `link:…`) cuyos extremos son elementos es una relación. Las
// familias que no marcan elementos con `data-ast` quedan de solo
// visualización (research.md, R-004).

const MAX_ELEMENTOS = 25000;

// rangosAst recorre el AST y asocia cada id con el rango de su primera
// aparición.
function rangosAst(ast) {
  const out = new Map();
  const pila = ast ? [ast] : [];
  let n = 0;
  while (pila.length > 0 && n++ < 1000000) {
    const x = pila.pop();
    if (!x || typeof x !== "object") continue;
    if (typeof x.id === "string" && !out.has(x.id)) {
      const r = rango(x.range);
      if (r) out.set(x.id, r);
    }
    if (Array.isArray(x.children)) for (let i = x.children.length - 1; i >= 0; i--) pila.push(x.children[i]);
  }
  return out;
}

// recorrerAst visita cada nodo del AST en el orden de la fuente.
function recorrerAst(ast, f) {
  const pila = ast ? [ast] : [];
  let n = 0;
  while (pila.length > 0 && n++ < 1000000) {
    const x = pila.pop();
    if (!x || typeof x !== "object") continue;
    f(x);
    if (Array.isArray(x.children)) for (let i = x.children.length - 1; i >= 0; i--) pila.push(x.children[i]);
  }
}

// formasAst da la forma escrita de cada nodo (009 RF-115a): la de un nodo de
// flujo (`shape`) y la de un pseudoestado (`pseudo`).
function formasAst(ast) {
  const out = new Map();
  recorrerAst(ast, (x) => {
    const forma = typeof x.shape === "string" ? x.shape : typeof x.pseudo === "string" ? x.pseudo : "";
    if (!forma || typeof x.id !== "string") return;
    out.set(x.id.replace(/@\d+$/, ""), forma.slice(0, 64));
  });
  return out;
}

// estilosAst extrae los colores escritos en `style` y `classDef` (RF-044): solo
// fill, stroke y color, tal como están en la fuente.
function estilosAst(ast, fuente) {
  const out = [];
  recorrerAst(ast, (x) => {
    if (out.length >= 1000 || (x.type !== "Style" && x.type !== "ClassDef") || !Array.isArray(x.refs)) return;
    const r = rango(x.range);
    if (!r) return;
    const css = { relleno: "", borde: "", texto: "" };
    const clave = { fill: "relleno", stroke: "borde", color: "texto" };
    for (const m of fuente.slice(r[0], r[1]).matchAll(/(?:^|[\s,:;])(fill|stroke|color)\s*:\s*(#[0-9a-fA-F]+|rgba?\([^)]*\)|[a-zA-Z]+)/g)) {
      css[clave[m[1]]] = m[2].slice(0, 64);
    }
    out.push({ clase: x.type === "ClassDef", refs: x.refs.slice(0, 1000).map((v) => String(v).slice(0, 200)), ...css });
  });
  return out;
}

const ENTIDADES = { amp: "&", lt: "<", gt: ">", quot: '"', apos: "'" };
const desescapar = (v) =>
  v.replace(/&(#x[0-9a-fA-F]+|#[0-9]+|[a-z]+);/g, (m, e) => {
    if (e[0] === "#") {
      const n = e[1] === "x" ? parseInt(e.slice(2), 16) : parseInt(e.slice(1), 10);
      return Number.isFinite(n) && n <= 0x10ffff ? String.fromCodePoint(n) : m;
    }
    return ENTIDADES[e] ?? m;
  });

function atributos(texto) {
  const out = {};
  for (const m of texto.matchAll(/([^\s=]+)="([^"]*)"/g)) out[m[1]] = desescapar(m[2]);
  return out;
}

const numero = (v) => {
  const n = Number.parseFloat(v);
  return Number.isFinite(n) ? n : 0;
};

function traslacion(t) {
  let x = 0;
  let y = 0;
  if (!t) return [x, y];
  for (const m of t.matchAll(/translate\(\s*([-+0-9.eE]+)(?:[\s,]+([-+0-9.eE]+))?\s*\)/g)) {
    x += numero(m[1]);
    y += m[2] === undefined ? 0 : numero(m[2]);
  }
  return [x, y];
}

// puntosRuta devuelve los puntos absolutos de un atributo `d` (M, L, H, V,
// C, S, Q, T, A y Z, absolutos y relativos): los extremos de cada tramo y
// los puntos de control, que acotan la curva.
function puntosRuta(d) {
  const out = [];
  const tokens = d.match(/[MLHVCSQTAZmlhvcsqtaz]|[-+]?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?/g) || [];
  let i = 0;
  let cx = 0;
  let cy = 0;
  let sx = 0;
  let sy = 0;
  let cmd = "";
  const sig = () => numero(tokens[i++]);
  const aridad = { M: 2, L: 2, T: 2, H: 1, V: 1, C: 6, S: 4, Q: 4, A: 7, Z: 0 };
  while (i < tokens.length && out.length < 100000) {
    if (/[A-Za-z]/.test(tokens[i])) cmd = tokens[i++];
    const C = cmd.toUpperCase();
    const rel = cmd !== C;
    if (C === "Z") {
      cx = sx;
      cy = sy;
      out.push([cx, cy]);
      if (i < tokens.length && !/[A-Za-z]/.test(tokens[i])) i++;
      continue;
    }
    const k = aridad[C];
    if (!k || i + k > tokens.length) break;
    const v = [];
    for (let j = 0; j < k; j++) v.push(sig());
    const bx = rel ? cx : 0;
    const by = rel ? cy : 0;
    if (C === "H") cx = bx + v[0];
    else if (C === "V") cy = by + v[0];
    else if (C === "A") {
      cx = bx + v[5];
      cy = by + v[6];
    } else {
      for (let j = 0; j + 1 < k - 2; j += 2) out.push([bx + v[j], by + v[j + 1]]);
      cx = bx + v[k - 2];
      cy = by + v[k - 1];
    }
    out.push([cx, cy]);
    if (C === "M") {
      sx = cx;
      sy = cy;
      cmd = rel ? "l" : "L";
    }
  }
  return out;
}

// puntosForma devuelve los puntos locales que acotan una forma.
function puntosForma(etiqueta, a) {
  switch (etiqueta) {
    case "rect":
    case "image":
    case "use": {
      const x = numero(a.x);
      const y = numero(a.y);
      return [
        [x, y],
        [x + numero(a.width), y + numero(a.height)],
      ];
    }
    case "circle": {
      const r = numero(a.r);
      return [
        [numero(a.cx) - r, numero(a.cy) - r],
        [numero(a.cx) + r, numero(a.cy) + r],
      ];
    }
    case "ellipse":
      return [
        [numero(a.cx) - numero(a.rx), numero(a.cy) - numero(a.ry)],
        [numero(a.cx) + numero(a.rx), numero(a.cy) + numero(a.ry)],
      ];
    case "line":
      return [
        [numero(a.x1), numero(a.y1)],
        [numero(a.x2), numero(a.y2)],
      ];
    case "polygon":
    case "polyline": {
      const n = (a.points || "").match(/[-+]?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?/g) || [];
      const out = [];
      for (let i = 0; i + 1 < n.length; i += 2) out.push([numero(n[i]), numero(n[i + 1])]);
      return out;
    }
    case "path":
      return a.d ? puntosRuta(a.d) : [];
    case "text":
    case "tspan":
      return a.x !== undefined && a.y !== undefined ? [[numero(a.x), numero(a.y)]] : [];
  }
  return [];
}

const ampliar = (caja, x, y) => {
  if (caja.x0 === null) {
    caja.x0 = caja.x1 = x;
    caja.y0 = caja.y1 = y;
    return;
  }
  caja.x0 = Math.min(caja.x0, x);
  caja.y0 = Math.min(caja.y0, y);
  caja.x1 = Math.max(caja.x1, x);
  caja.y1 = Math.max(caja.y1, y);
};

const TIPOS_RELACION = new Set(["e", "edge", "rel", "relation", "link", "transition"]);

// extremos separa `A>B` o `a->b` en sus dos extremos.
function extremos(resto) {
  let i = resto.indexOf("->");
  if (i > 0) return [resto.slice(0, i), resto.slice(i + 2)];
  i = resto.indexOf(">");
  if (i > 0) return [resto.slice(0, i), resto.slice(i + 1)];
  return null;
}

// extremoDe dice si el punto está más cerca del principio o del final del trazo.
const extremoDe = (puntos, p) => {
  const d = (q) => (q[0] - p[0]) ** 2 + (q[1] - p[1]) ** 2;
  return puntos.length > 0 && d(puntos[0]) < d(puntos[puntos.length - 1]) ? 0 : 1;
};

const CLASES_PUNTA = { extension: "triangulo", composition: "rombo", aggregation: "rombo-hueco", dependency: "flecha", lollipop: "circulo" };
const CARDINALIDADES = { onlyOne: "1", zeroOrOne: "0..1", oneOrMore: "1..N", zeroOrMore: "0..N" };

// adornos resume las puntas, el trazo y la cardinalidad de una relación.
function adornos(it) {
  const out = { trazo: "", grueso: it.clases.includes("edge-thickness-thick"), puntaOrigen: "", puntaDestino: "", cardinalOrigen: "", cardinalDestino: "", color: it.color };
  if (it.clases.includes("edge-pattern-dotted")) out.trazo = "punteado";
  else if (it.clases.includes("edge-pattern-dashed")) out.trazo = "discontinuo";
  let n = 0;
  for (const m of it.marcas) {
    // Sin coordenadas (nunca en mermaid 13), el orden del SVG: origen y destino.
    const extremo = m.punto ? extremoDe(it.puntos, m.punto) : Math.min(n, 1);
    n++;
    const nombre = m.clases.find((c) => c !== "marker") || "";
    if (CARDINALIDADES[nombre]) {
      out[extremo === 0 ? "cardinalOrigen" : "cardinalDestino"] = CARDINALIDADES[nombre];
      continue;
    }
    const punta = CLASES_PUNTA[nombre] || (m.etiqueta === "circle" ? "circulo" : m.relleno ? "flecha" : "cruz");
    out[extremo === 0 ? "puntaOrigen" : "puntaDestino"] = punta;
  }
  return out;
}

function escena(svg, rangos, formas) {
  const vista = /viewBox="([-0-9.eE]+)[ ,]+([-0-9.eE]+)[ ,]+([-0-9.eE]+)[ ,]+([-0-9.eE]+)"/.exec(svg);
  const limites = vista ? [numero(vista[1]), numero(vista[2]), numero(vista[3]), numero(vista[4])] : [0, 0, 0, 0];
  const items = [];
  const porId = new Map();
  const pila = [{ tx: 0, ty: 0, item: null, etiqueta: "", clases: [], marca: null, rotulo: "" }];
  // Etiquetas y multiplicidades de las relaciones, por su data-id.
  const rotulos = new Map();
  const re = /<(\/?)([a-zA-Z][\w:-]*)([^>]*?)(\/?)>|([^<]+)/g;
  for (let m = re.exec(svg); m; m = re.exec(svg)) {
    if (m[5] !== undefined) {
      const tope = pila[pila.length - 1];
      if (tope.etiqueta === "text" || tope.etiqueta === "tspan" || tope.etiqueta === "title") {
        const texto = desescapar(m[5]).trim();
        if (tope.rotulo && texto) {
          const [tipo, id] = tope.rotulo.split("\u0001");
          const r = rotulos.get(id) || { etiqueta: "", terminales: [] };
          if (tipo === "edgeTerminals") r.terminales.push(texto.slice(0, 64));
          else r.etiqueta += (r.etiqueta ? " " : "") + texto.slice(0, 200);
          rotulos.set(id, r);
        }
        for (let k = pila.length - 1; k >= 0; k--) {
          const it = pila[k].item;
          if (it && tope.etiqueta !== "title") {
            if (it.etiqueta.length < 256) it.etiqueta += (it.etiqueta ? " " : "") + texto;
            if (it.partes.length < 64 && texto) it.partes.push({ clase: tope.clases[0] || "", texto: texto.slice(0, 256), subrayado: tope.subrayado, cursiva: tope.cursiva });
            break;
          }
        }
      }
      continue;
    }
    if (m[1] === "/") {
      if (pila.length > 1) pila.pop();
      continue;
    }
    const etiqueta = m[2];
    const a = atributos(m[3]);
    const padre = pila[pila.length - 1];
    const [dx, dy] = traslacion(a.transform);
    // Dos entidades pueden tener un atributo del mismo nombre: el segundo usa
    // la clave del AST (`PEDIDO.id`) para no perderse.
    if (a["data-ast"]?.startsWith("a:") && porId.has(a["data-id"])) a["data-id"] = a["data-ast"].slice(2);
    const clases = (a.class || "").trim().split(/\s+/).filter(Boolean).slice(0, 16);
    const enTexto = etiqueta === "tspan";
    const marco = {
      tx: padre.tx + dx, ty: padre.ty + dy, item: null, etiqueta, marca: padre.marca,
      // Un tspan hereda la clase y el adorno de su texto.
      clases: enTexto && clases.length === 0 ? padre.clases : clases,
      subrayado: a["text-decoration"] === "underline" || (enTexto && Boolean(padre.subrayado)),
      cursiva: a["font-style"] === "italic" || (enTexto && Boolean(padre.cursiva)),
      rotulo: (clases[0] === "edgeLabel" || clases[0] === "edgeTerminals") && a["data-id"] ? `${clases[0]}\u0001${a["data-id"].slice(0, 200)}` : padre.rotulo,
    };
    if (etiqueta !== "svg" && typeof a["data-ast"] === "string" && typeof a["data-id"] === "string" && !porId.has(a["data-id"]) && items.length < MAX_ELEMENTOS) {
      let contenedor = null;
      for (let k = pila.length - 1; k >= 0 && !contenedor; k--) contenedor = pila[k].item;
      const it = {
        id: a["data-id"].slice(0, 200),
        ast: a["data-ast"].slice(0, 200),
        clase: (clases[0] || "").slice(0, 64),
        clases: clases.map((c) => c.slice(0, 64)),
        forma: formas.get(a["data-ast"]) || "",
        partes: [],
        marcas: [],
        color: "",
        padre: contenedor ? contenedor.id : "",
        caja: { x0: null, y0: null, x1: null, y1: null },
        puntos: [],
        etiqueta: "",
      };
      items.push(it);
      porId.set(it.id, it);
      marco.item = it;
    }
    const pts = puntosForma(etiqueta, a);
    // Puntas de relación (`class="marker …"`) y color escrito del trazo.
    const duenio = marco.item || [...pila].reverse().find((p) => p.item)?.item;
    if (duenio && clases.includes("marker") && duenio.marcas.length < 4) {
      const marca = { clases, etiqueta, relleno: Boolean(a.fill) && a.fill !== "none", punto: null };
      duenio.marcas.push(marca);
      marco.marca = marca;
    }
    if (marco.marca && !marco.marca.punto && pts.length > 0) marco.marca.punto = [marco.tx + pts[0][0], marco.ty + pts[0][1]];
    if (duenio && etiqueta === "path" && !marco.marca && /^#|^rgb/.test(a.stroke || "") && a["data-ast"] === undefined) duenio.color = a.stroke.slice(0, 64);
    if (pts.length > 0) {
      for (let k = pila.length; k >= 0; k--) {
        const it = k === pila.length ? marco.item : pila[k].item;
        if (!it) continue;
        for (const [x, y] of pts) ampliar(it.caja, marco.tx + x, marco.ty + y);
        if ((etiqueta === "path" || etiqueta === "line" || etiqueta === "polyline") && it.puntos.length === 0) {
          it.puntos = pts.slice(0, 1000).map(([x, y]) => [marco.tx + x, marco.ty + y]);
        }
      }
    }
    if (m[4] !== "/") pila.push(marco);
  }
  // Los grupos (`class="cluster"`) se dibujan aparte de sus nodos: el padre
  // de un elemento sin contenedor en el SVG es el grupo más pequeño cuya
  // caja contiene la suya.
  const grupos = items.filter((it) => (it.clase === "cluster" || it.clases.includes("statediagram-cluster")) && it.caja.x0 !== null);
  if (grupos.length > 0) {
    const area = (c) => (c.x1 - c.x0) * (c.y1 - c.y0);
    const contiene = (g, c) => g.x0 <= c.x0 && g.y0 <= c.y0 && g.x1 >= c.x1 && g.y1 >= c.y1;
    for (const it of items) {
      if (it.padre !== "" || it.caja.x0 === null) continue;
      let mejor = null;
      for (const g of grupos) {
        if (g !== it && contiene(g.caja, it.caja) && area(g.caja) > area(it.caja) && (!mejor || area(g.caja) < area(mejor.caja))) mejor = g;
      }
      if (mejor) it.padre = mejor.id;
    }
  }
  // clave de AST sin el tipo (n:A → A), para resolver los extremos.
  const porClave = new Map();
  for (const it of items) {
    const i = it.ast.indexOf(":");
    const clave = i >= 0 ? it.ast.slice(i + 1) : it.ast;
    if (!porClave.has(clave)) porClave.set(clave, it);
  }
  const elementos = [];
  const relaciones = [];
  for (const it of items) {
    const i = it.ast.indexOf(":");
    const tipo = i > 0 ? it.ast.slice(0, i) : "";
    const ext = TIPOS_RELACION.has(tipo) ? extremos(it.ast.slice(i + 1)) : null;
    const o = ext && porClave.get(ext[0]);
    const d = ext && porClave.get(ext[1]);
    const r = rangos.get(it.ast) || null;
    if (o && d && o !== it && d !== it) {
      const rotulo = rotulos.get(it.id);
      relaciones.push({
        id: it.id, ast: it.ast, clase: it.clase, origen: o.id, destino: d.id, puntos: it.puntos, rango: r,
        etiqueta: rotulo ? rotulo.etiqueta : "", terminales: rotulo ? rotulo.terminales.slice(0, 2) : [], ...adornos(it),
      });
      continue;
    }
    const c = it.caja;
    elementos.push({
      id: it.id,
      ast: it.ast,
      clase: it.clase,
      padre: it.padre,
      etiqueta: it.etiqueta,
      clases: it.clases,
      forma: it.forma,
      partes: it.partes,
      caja: c.x0 === null ? [0, 0, 0, 0] : [c.x0, c.y0, c.x1 - c.x0, c.y1 - c.y0],
      rango: r,
    });
  }
  return { limites, elementos, relaciones };
}
