// Piloto HALL-003 · Empaqueta cada entrada en un IIFE autónomo con el rolldown
// de frontend/ (sin dependencias nuevas) y genera el corpus de escala.
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const aqui = dirname(fileURLToPath(import.meta.url));
const frontend = createRequire(join(aqui, "..", "..", "frontend", "package.json"));
const { build } = await import(pathToFileURL(frontend.resolve("rolldown")).href);

for (const l of ["dbml", "bpmn", "mermaid", "dagre", "elk"]) {
  await build({
    input: join(aqui, "entradas", `${l}.js`),
    platform: "browser",
    logLevel: "silent",
    transform: { define: { "process.env.NODE_ENV": "'production'" } },
    output: { file: join(aqui, "dist", `${l}.js`), format: "iife", codeSplitting: false, minify: true },
  });
  // qjs recibe el código como cadena C: un NUL literal (el minificador los deja
  // en plantillas) la corta. Se escribe como \\u0000, válido en literales.
  const ruta = join(aqui, "dist", `${l}.js`);
  writeFileSync(ruta, readFileSync(ruta, "utf8").replaceAll("\u0000", "\\u0000"));
}

// Escala de D-003-1: 1.000 tablas, 10.000 columnas y 3.000 relaciones; y
// diagramas Mermaid y BPMN de 1.000 nodos.
const escala = join(aqui, "dist", "escala");
mkdirSync(escala, { recursive: true });
let dbml = "";
for (let i = 0; i < 1000; i++) {
  dbml += `Table t${i} {\n  id integer [pk]\n`;
  for (let c = 1; c < 10; c++) dbml += `  c${c} varchar\n`;
  dbml += "}\n";
}
for (let r = 0; r < 3000; r++) dbml += `Ref: t${(r * 7) % 1000}.c${(r % 9) + 1} > t${(r * 13 + 1) % 1000}.id\n`;
writeFileSync(join(escala, "escala.dbml"), dbml);
let mmd = "flowchart LR\n";
for (let i = 0; i < 1000; i++) mmd += `  n${i}[Nodo ${i}] --> n${(i * 7 + 1) % 1000}\n`;
writeFileSync(join(escala, "escala.mmd"), mmd);
let bpmn = '<?xml version="1.0" encoding="UTF-8"?>\n<bpmn:definitions xmlns:bpmn="http://www.omg.org/spec/BPMN/20100524/MODEL" id="D" targetNamespace="http://diagramas.local/escala"><bpmn:process id="P">';
for (let i = 0; i < 1000; i++) bpmn += `<bpmn:task id="T${i}" name="Tarea ${i}"/>`;
for (let i = 0; i < 999; i++) bpmn += `<bpmn:sequenceFlow id="F${i}" sourceRef="T${i}" targetRef="T${i + 1}"/>`;
// T019: el grafo de la escala DBML para dagre y elkjs (cabecera más 10 filas).
const nodos = Array.from({ length: 1000 }, (_, i) => ({ id: `t${i}`, ancho: 180, alto: 28 + 10 * 20 }));
// 3.000 aristas distintas: la fórmula de la escala DBML repite cada par tres veces.
const aristas = Array.from({ length: 3000 }, (_, r) => ({ origen: `t${(r * 7) % 1000}`, destino: `t${(r * 13 + 1 + Math.floor(r / 1000) * 17) % 1000}` }));
const grafo = JSON.stringify({ nodos, aristas });
writeFileSync(join(escala, "escala.dagre.json"), grafo);
writeFileSync(join(escala, "escala.elk.json"), grafo);
writeFileSync(join(escala, "escala.bpmn"), bpmn + "</bpmn:process></bpmn:definitions>");
console.log("paquetes y corpus de escala listos");
