// Casos del piloto: el corpus compartido de tests/corpus más la escala.
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const aqui = dirname(fileURLToPath(import.meta.url));
const corpus = join(aqui, "..", "corpus");
const ext = { dbml: ".dbml", bpmn: ".bpmn", mermaid: ".mmd", dagre: ".dagre.json", elk: ".elk.json" };

export const lenguajes = Object.keys(ext);

export function casos(l) {
  const dir = join(corpus, l);
  const lista = !existsSync(dir) ? [] : readdirSync(dir).filter((f) => f.endsWith(ext[l])).map((f) => ({ nombre: f, fuente: readFileSync(join(dir, f), "utf8") }));
  lista.push({ nombre: `escala${ext[l]}`, fuente: readFileSync(join(aqui, "dist", "escala", `escala${ext[l]}`), "utf8") });
  return lista;
}

export const paquete = (l) => readFileSync(join(aqui, "dist", `${l}.js`), "utf8");
// Ejecuciones medidas, la primera incluida (mínimo 1).
export const repeticiones = Math.max(1, Number(process.env.PILOTO_REPETICIONES ?? 5));
