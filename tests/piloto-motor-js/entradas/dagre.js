// Piloto HALL-003 · T019: distribución de @dagrejs/dagre sobre el grafo de
// escala (1.000 tablas y 3.000 relaciones). La salida resume coordenadas
// redondeadas para comparar motores.
import dagre from "@dagrejs/dagre";
import { resumen } from "./resumen.js";

globalThis.piloto = async (fuente) => {
  const grafo = JSON.parse(fuente);
  const g = new dagre.graphlib.Graph({ multigraph: true });
  g.setGraph({ rankdir: "LR", nodesep: 40, ranksep: 80 });
  g.setDefaultEdgeLabel(() => ({}));
  for (const n of grafo.nodos) g.setNode(n.id, { width: n.ancho, height: n.alto });
  grafo.aristas.forEach((a, i) => g.setEdge(a.origen, a.destino, {}, `e${i}`));
  dagre.layout(g);
  const nodos = g.nodes().map((v) => [v, g.node(v).x, g.node(v).y]);
  const puntos = g.edges().reduce((s, e) => s + g.edge(e).points.length, 0);
  return JSON.stringify({ ...resumen(nodos), puntos, ancho: Math.round(g.graph().width), alto: Math.round(g.graph().height) });
};
