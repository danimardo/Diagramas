// Piloto HALL-003 · Ejecuta cada caso con Node (referencia) y con QuickJS,
// cada uno en su propio proceso, y compara las salidas (fidelidad).
import { spawnSync } from "node:child_process";
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { casos, lenguajes } from "./casos.mjs";

const aqui = dirname(fileURLToPath(import.meta.url));
const linea = (p) => {
  const ultima = p.stdout.trim().split("\n").at(-1) ?? "";
  try {
    return JSON.parse(ultima);
  } catch {
    return { error: `sin salida (código ${p.status}): ${p.stderr.slice(0, 200)}` };
  }
};
const filas = [];
for (const l of lenguajes) {
  for (const c of casos(l)) {
    const node = linea(spawnSync(process.execPath, ["--expose-gc", join(aqui, "referencia.mjs"), l, c.nombre], { encoding: "utf8", maxBuffer: 1 << 28 }));
    const qjs = linea(spawnSync(join(aqui, "dist", "qjs.exe"), [aqui, l, c.nombre], { encoding: "utf8", maxBuffer: 1 << 28, timeout: 600000 }));
    const sn = node.salida ? JSON.parse(node.salida) : null;
    const fiel = !!node.salida && node.salida === qjs.salida;
    filas.push({
      lenguaje: l, caso: c.nombre, fiel,
      node: { error: node.error, cargaMs: node.cargaMs, primeraMs: node.primeraMs, medianaMs: node.medianaMs, picoMB: node.picoMB },
      quickjs: { error: qjs.error, cargaMs: qjs.cargaMs, primeraMs: qjs.primeraMs, medianaMs: qjs.medianaMs, picoMB: qjs.picoMB },
      etiquetas: sn?.etiquetas?.length ?? 0, bytesSvg: sn?.bytesSvg, accesible: sn?.accesible,
    });
    console.log(`${l} ${c.nombre}: node ${node.error ? "fallo" : "ok"}, quickjs ${qjs.error ? "fallo" : "ok"}, fiel ${fiel}`);
  }
}
mkdirSync(join(aqui, "resultados"), { recursive: true });
writeFileSync(join(aqui, "resultados", "informe.json"), JSON.stringify(filas, null, 1));
