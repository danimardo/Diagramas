// Paquete de producción de distribución (005 T007, D-005-1). Se ejecuta en el
// contexto vm del anfitrión de 003 (internal/engines/js): sin require,
// process, red ni archivos. Recibe nodos con su tamaño y aristas, calcula una
// disposición por capas con dagre (grafos pequeños) o elkjs y devuelve la
// esquina superior izquierda de cada nodo. Go (internal/layout) valida la
// entrada, elige el algoritmo, alinea con la disposición anterior, respeta los
// fijados y mide el resultado: aquí solo vive el cálculo geométrico.
//
// Las bibliotecas salen de frontend/node_modules, que ya fija las versiones
// aprobadas (dagre 3.1.1 y elkjs 0.12.2): no se añade ninguna dependencia a
// motores/js.
import "./ajustes-distribucion.js";
import dagre from "../../../frontend/node_modules/@dagrejs/dagre/dist/dagre.esm.js";
import ELK from "../../../frontend/node_modules/elkjs/lib/elk.bundled.js";

const MAX_ELEMENTOS = 25000;

function normalizar(e) {
  if (e === null || typeof e !== "object") throw new Error("entrada");
  const nodos = Array.isArray(e.nodos) ? e.nodos : [];
  const aristas = Array.isArray(e.aristas) ? e.aristas : [];
  if (nodos.length + aristas.length > MAX_ELEMENTOS) throw new Error("tope");
  const ids = new Set();
  const limpios = [];
  for (const n of nodos) {
    if (n === null || typeof n !== "object" || typeof n.id !== "string" || ids.has(n.id)) throw new Error("nodo");
    const ancho = Number(n.ancho);
    const alto = Number(n.alto);
    if (!Number.isFinite(ancho) || !Number.isFinite(alto) || ancho <= 0 || alto <= 0) throw new Error("tamano");
    ids.add(n.id);
    limpios.push({ id: n.id, ancho, alto });
  }
  const unidas = [];
  for (const a of aristas) {
    if (a === null || typeof a !== "object") throw new Error("arista");
    // Las relaciones con un extremo ausente o a sí mismas no influyen en la disposición.
    if (ids.has(a.origen) && ids.has(a.destino) && a.origen !== a.destino) unidas.push({ origen: a.origen, destino: a.destino });
  }
  return {
    nodos: limpios,
    aristas: unidas,
    derecha: e.direccion === "derecha",
    sepNodos: Number.isFinite(e.separacionNodos) ? Number(e.separacionNodos) : 40,
    sepCapas: Number.isFinite(e.separacionCapas) ? Number(e.separacionCapas) : 80,
  };
}

function conDagre(g) {
  const grafo = new dagre.graphlib.Graph({ multigraph: true });
  grafo.setGraph({ rankdir: g.derecha ? "LR" : "TB", nodesep: g.sepNodos, ranksep: g.sepCapas, marginx: 0, marginy: 0 });
  grafo.setDefaultEdgeLabel(() => ({}));
  for (const n of g.nodos) grafo.setNode(n.id, { width: n.ancho, height: n.alto });
  g.aristas.forEach((a, i) => grafo.setEdge(a.origen, a.destino, {}, String(i)));
  dagre.layout(grafo);
  const posiciones = {};
  for (const n of g.nodos) {
    const p = grafo.node(n.id);
    posiciones[n.id] = { x: p.x - n.ancho / 2, y: p.y - n.alto / 2 };
  }
  return { posiciones };
}

async function conElk(g) {
  const elk = new ELK();
  const grafo = {
    id: "raiz",
    layoutOptions: {
      "elk.algorithm": "layered",
      "elk.direction": g.derecha ? "RIGHT" : "DOWN",
      "elk.spacing.nodeNode": String(g.sepNodos),
      "elk.layered.spacing.nodeNodeBetweenLayers": String(g.sepCapas),
    },
    children: g.nodos.map((n) => ({ id: n.id, width: n.ancho, height: n.alto })),
    edges: g.aristas.map((a, i) => ({ id: "a" + i, sources: [a.origen], targets: [a.destino] })),
  };
  const r = await elk.layout(grafo);
  const posiciones = {};
  for (const c of r.children) posiciones[c.id] = { x: c.x, y: c.y };
  return { posiciones };
}

globalThis.distribuir = function distribuir(entrada) {
  const g = normalizar(entrada);
  if (g.nodos.length === 0) return { posiciones: {} };
  return entrada.algoritmo === "elk" ? conElk(g) : conDagre(g);
};
