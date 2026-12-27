// 011 RF-042d · Genera recorridos.json con `getSmoothStepPath` de @xyflow, el
// que usa la pantalla: internal/export/rutas.go debe dar el mismo trazado.
// Uso, desde la raíz del repositorio:  node internal/export/testdata/recorridos.mjs
import { writeFileSync } from "node:fs";
import { fileURLToPath, pathToFileURL } from "node:url";

const sistema = new URL("../../../frontend/node_modules/@xyflow/system/dist/index.js", import.meta.url);
const { getSmoothStepPath, Position } = await import(pathToFileURL(fileURLToPath(sistema)).href);

const lados = { izquierda: Position.Left, derecha: Position.Right, arriba: Position.Top, abajo: Position.Bottom };
const casos = [];
const puntos = [
  [0, 0, 300, 0], [0, 0, 300, 200], [0, 200, 300, 0], [300, 0, 0, 200], [300, 200, 0, 0],
  [0, 0, 30, 100], [0, 0, 10, 3], [0, 0, 0, 0], [100, 100, 130, 100], [0, 0, 20, 400],
];
const pares = [["derecha", "izquierda"], ["izquierda", "derecha"], ["abajo", "arriba"], ["arriba", "abajo"]];
for (const [sx, sy, tx, ty] of puntos) {
  for (const [o, d] of pares) {
    const [ruta, x, y] = getSmoothStepPath({ sourceX: sx, sourceY: sy, sourcePosition: lados[o], targetX: tx, targetY: ty, targetPosition: lados[d] });
    casos.push({ origen: [sx, sy], destino: [tx, ty], ladoOrigen: o, ladoDestino: d, ruta, etiqueta: [x, y] });
  }
}
writeFileSync(new URL("recorridos.json", import.meta.url), JSON.stringify(casos, null, 1) + "\n");
