// Piloto HALL-003 · T019: distribución de elkjs (algoritmo layered) sobre el
// grafo de escala, sin web worker (paquete elk.bundled.js).
import "./global.js";
import ELK from "elkjs/lib/elk.bundled.js";
import { resumen } from "./resumen.js";

globalThis.piloto = async (fuente) => {
  const grafo = JSON.parse(fuente);
  const elk = new ELK();
  const g = await elk.layout({
    id: "raiz",
    layoutOptions: { "elk.algorithm": "layered", "elk.direction": "RIGHT" },
    children: grafo.nodos.map((n) => ({ id: n.id, width: n.ancho, height: n.alto })),
    edges: grafo.aristas.map((a, i) => ({ id: `e${i}`, sources: [a.origen], targets: [a.destino] })),
  });
  const nodos = g.children.map((n) => [n.id, n.x + n.width / 2, n.y + n.height / 2]);
  const puntos = g.edges.reduce((s, e) => s + (e.sections ?? []).reduce((t, x) => t + 2 + (x.bendPoints?.length ?? 0), 0), 0);
  return JSON.stringify({ ...resumen(nodos), puntos, ancho: Math.round(g.width), alto: Math.round(g.height) });
};
