// Casos del piloto: el corpus compartido de tests/corpus más la escala.
import { readdirSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const aqui = dirname(fileURLToPath(import.meta.url));
const corpus = join(aqui, "..", "corpus");
const ext = { dbml: ".dbml", bpmn: ".bpmn", mermaid: ".mmd" };

export const lenguajes = Object.keys(ext);

export function casos(l) {
  const dir = join(corpus, l);
  const lista = readdirSync(dir).filter((f) => f.endsWith(ext[l])).map((f) => ({ nombre: f, fuente: readFileSync(join(dir, f), "utf8") }));
  lista.push({ nombre: `escala${ext[l]}`, fuente: readFileSync(join(aqui, "dist", "escala", `escala${ext[l]}`), "utf8") });
  return lista;
}

export const paquete = (l) => readFileSync(join(aqui, "dist", `${l}.js`), "utf8");
export const repeticiones = 5;
