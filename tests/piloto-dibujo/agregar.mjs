// Agrega las ejecuciones fps-detalle-N.json: mediana y peor caso por variante y escenario.
import { readFileSync, readdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
const dir = join(dirname(fileURLToPath(import.meta.url)), "resultados");
const runs = readdirSync(dir).filter((f) => /^fps-detalle-\d+\.json$/.test(f)).sort().map((f) => JSON.parse(readFileSync(join(dir, f), "utf8")));
const med = (a) => [...a].sort((x, y) => x - y)[Math.floor(a.length / 2)];
const g = {};
for (const r of runs) for (const x of r.resultados) ((g[x.variante] ??= {})[x.escenario] ??= []).push(x);
const esc = ["pan-escena-completa", "zoom-escena-completa", "pan-zoom-1", "zoom-medio"];
console.log("| Variante | " + esc.join(" | ") + " |\n|---|---|---|---|---|");
for (const v of Object.keys(g)) console.log(`| ${v} | ` + esc.map((e) => { const l = g[v][e]; const f = l.map((x) => x.fps_medio); return `${med(f)} (peor ${Math.min(...f)}; ${f.join("/")})${med(f) >= 45 && Math.min(...f) >= 45 ? " ✔" : ""}`; }).join(" | ") + " |");
console.log("\nCPU sistema por ejecución (máx. de muestras de 1 s) y procesos:");
runs.forEach((r, i) => console.log(`ejecución ${i + 1}: CPU máx ${r.cpu_sistema_max_pct}% · inicio ${JSON.stringify(r.procesos_pesados_al_inicio)} · fin ${JSON.stringify(r.procesos_pesados_al_final)}`));
const cpus = runs.flatMap((r) => r.resultados.map((x) => x.cpu_sistema_pct));
console.log(`CPU media durante medidas: mediana ${med(cpus)}%, mín ${Math.min(...cpus)}%, máx ${Math.max(...cpus)}%`);
const porV = {}; for (const r of runs) for (const x of r.resultados) (porV[x.variante] ??= []).push(x.cpu_sistema_pct);
console.log(Object.entries(porV).map(([v, l]) => `${v}: mediana ${med(l)}%`).join("; "));
