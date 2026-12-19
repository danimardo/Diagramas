// Piloto HALL-003 · Referencia con Node.js: cada lenguaje en un contexto vm
// nuevo, sin DOM, sin red y sin módulos de Node.
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import vm from "node:vm";
import { casos, lenguajes, paquete, repeticiones } from "./casos.mjs";

const aqui = dirname(fileURLToPath(import.meta.url));
const mediana = (xs) => [...xs].sort((a, b) => a - b)[Math.floor(xs.length / 2)];
const resultados = [];
const [soloL, soloCaso] = process.argv.slice(2);

for (const l of lenguajes.filter((x) => !soloL || x === soloL)) {
  for (const c of casos(l).filter((x) => !soloCaso || x.nombre === soloCaso)) {
    globalThis.gc?.();
    const t0 = performance.now();
    const ctx = vm.createContext({ console, setTimeout, clearTimeout, queueMicrotask, TextEncoder, TextDecoder, URL });
    let salida = null;
    let error = null;
    let carga = 0;
    const tiempos = [];
    try {
      vm.runInContext(paquete(l), ctx, { filename: `${l}.js` });
      carga = performance.now() - t0;
      for (let i = 0; i < repeticiones; i++) {
        const t = performance.now();
        salida = await ctx.piloto(c.fuente);
        tiempos.push(performance.now() - t);
      }
    } catch (e) {
      error = String(e?.message ?? e).slice(0, 300);
    }
    const despues = process.memoryUsage();
    resultados.push({
      motor: "node", lenguaje: l, caso: c.nombre, error, salida,
      cargaMs: Math.round(carga), primeraMs: Math.round(tiempos[0] ?? 0), medianaMs: Math.round(mediana(tiempos.length ? tiempos : [0])),
      picoMB: Math.round(process.resourceUsage().maxRSS / 1024), rssMB: Math.round(despues.rss / 1048576),
    });
    if (soloL) console.log(JSON.stringify(resultados.at(-1)));
    else console.log(`node ${l} ${c.nombre}: ${error ?? "ok"}`);
  }
}
if (!soloL) mkdirSync(join(aqui, "resultados"), { recursive: true });
if (!soloL) writeFileSync(join(aqui, "resultados", "node.json"), JSON.stringify(resultados, null, 1));
