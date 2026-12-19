// Banco HALL-005 · Mide FPS de navegación (desplazamiento) y zoom con
// @xyflow/svelte y konva sobre 1.000 tablas y 3.000 relaciones, en Microsoft
// Edge (el motor de WebView2) con Playwright y requestAnimationFrame.
//
// Uso: node medir.mjs [--headless] [--segundos=5]
// Escribe resultados/fps.json. Sin red: sirve dist/ en 127.0.0.1:34137.
import { createServer } from "node:http";
import { createRequire } from "node:module";
import { mkdirSync, readFileSync, writeFileSync, existsSync } from "node:fs";
import { dirname, extname, join, normalize } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import os from "node:os";

const aqui = dirname(fileURLToPath(import.meta.url));
const dist = join(aqui, "dist");
const PUERTO = 34137;
const headless = process.argv.includes("--headless");
const segundos = Number((process.argv.find((a) => a.startsWith("--segundos=")) ?? "--segundos=5").split("=")[1]);
const VIEWPORT = { width: 1280, height: 800 };
const OBJETIVO = 45;

const req = createRequire(join(aqui, "..", "..", "frontend", "package.json"));
const pw = await import(pathToFileURL(req.resolve("playwright-core")).href);
const chromium = pw.chromium ?? pw.default.chromium;

const tipos = { ".html": "text/html; charset=utf-8", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml" };
const servidor = createServer((q, r) => {
  const ruta = normalize(decodeURIComponent(new URL(q.url, "http://x").pathname)).replace(/^([/\\])+/, "");
  let f = join(dist, ruta);
  if (!f.startsWith(dist)) { r.writeHead(403).end(); return; }
  if (ruta === "" || ruta.endsWith("/") || !extname(ruta)) f = join(f, "index.html");
  if (!existsSync(f)) { r.writeHead(404).end(); return; }
  r.writeHead(200, { "content-type": tipos[extname(f)] ?? "application/octet-stream" }).end(readFileSync(f));
});
await new Promise((ok) => servidor.listen(PUERTO, "127.0.0.1", ok));

// Código que corre en la página: mueve el viewport una vez por fotograma.
const medirEnPagina = async ({ guion, segundos, vp }) => {
  const { zoom0, tipo } = guion;
  // Centro de la escena de 10140 x 4980 y viewport de la ventana.
  const cx = 5070, cy = 2490;
  const estado = (t) => {
    const fase = Math.sin((2 * Math.PI * t) / 2500); // periodo 2,5 s
    if (tipo === "pan") {
      const amplitud = guion.amplitud;
      return { x: vp.width / 2 - cx * zoom0 + amplitud * fase, y: vp.height / 2 - cy * zoom0 + (amplitud / 3) * Math.cos((2 * Math.PI * t) / 2500), zoom: zoom0 };
    }
    const z = zoom0 * Math.pow(guion.factor, (fase + 1) / 2); // zoom0 .. zoom0*factor
    return { x: vp.width / 2 - cx * z, y: vp.height / 2 - cy * z, zoom: z };
  };
  const dts = [];
  await new Promise((fin) => {
    let previo = null, inicio = null;
    const paso = (ts) => {
      if (inicio === null) inicio = ts;
      if (previo !== null) dts.push(ts - previo);
      previo = ts;
      const t = ts - inicio;
      window.banco.fijar(estado(t));
      if (t < segundos * 1000) requestAnimationFrame(paso); else fin();
    };
    requestAnimationFrame(paso);
  });
  return dts;
};

const ocioEnPagina = async (ms) => {
  const dts = [];
  await new Promise((fin) => {
    let previo = null, inicio = null;
    const paso = (ts) => {
      if (inicio === null) inicio = ts;
      if (previo !== null) dts.push(ts - previo);
      previo = ts;
      if (ts - inicio < ms) requestAnimationFrame(paso); else fin();
    };
    requestAnimationFrame(paso);
  });
  return dts;
};

function resumen(dts) {
  const total = dts.reduce((a, b) => a + b, 0);
  const ord = [...dts].sort((a, b) => a - b);
  const pct = (p) => ord[Math.min(ord.length - 1, Math.floor(p * ord.length))];
  // Peor ventana de 1 s.
  let peor = Infinity, acum = 0, ini = 0;
  for (let i = 0; i < dts.length; i++) {
    acum += dts[i];
    while (acum > 1000 && ini < i) acum -= dts[ini++];
    if (acum >= 900) peor = Math.min(peor, (i - ini + 1) / (acum / 1000));
  }
  return {
    fotogramas: dts.length,
    fps_medio: +(dts.length / (total / 1000)).toFixed(1),
    fps_peor_segundo: Number.isFinite(peor) ? +peor.toFixed(1) : null,
    ms_p50: +pct(0.5).toFixed(1),
    ms_p95: +pct(0.95).toFixed(1),
    ms_p99: +pct(0.99).toFixed(1),
    ms_max: +ord[ord.length - 1].toFixed(1),
  };
}

const variantes = [
  { id: "xyflow-todo", biblioteca: "@xyflow/svelte", url: "xyflow/index.html", descripcion: "todos los nodos y aristas en el DOM (valor por omisión)" },
  { id: "xyflow-visibles", biblioteca: "@xyflow/svelte", url: "xyflow/index.html?visibles=1", descripcion: "onlyRenderVisibleElements=true" },
  { id: "xyflow-recto", biblioteca: "@xyflow/svelte", url: "xyflow/index.html?relacion=straight", descripcion: "relaciones rectas (más baratas que la bezier por omisión)" },
  { id: "konva-eventos", biblioteca: "konva", url: "konva/index.html", descripcion: "capa de tablas con eventos (hit graph)" },
  { id: "konva-sin-eventos", biblioteca: "konva", url: "konva/index.html?escuchar=0", descripcion: "capa de tablas sin eventos (listening=false)" },
  { id: "konva-recorte", biblioteca: "konva", url: "konva/index.html?escuchar=0&recorte=1", descripcion: "sin eventos y con recorte a la ventana" },
];
const escenarios = [
  { id: "pan-escena-completa", titulo: "Desplazamiento con toda la escena visible (zoom 0,126)", guion: { tipo: "pan", zoom0: 0.126, amplitud: 300 } },
  { id: "zoom-escena-completa", titulo: "Zoom 0,126 a 0,5 (centro de la escena)", guion: { tipo: "zoom", zoom0: 0.126, factor: 4 } },
  { id: "pan-zoom-1", titulo: "Desplazamiento a zoom 1 (≈20 tablas visibles)", guion: { tipo: "pan", zoom0: 1, amplitud: 600 } },
  { id: "zoom-medio", titulo: "Zoom 0,3 a 1,5", guion: { tipo: "zoom", zoom0: 0.3, factor: 5 } },
];

const browser = await chromium.launch({ channel: "msedge", headless });
const version = browser.version();
const resultados = [];
try {
  for (const v of variantes) {
    const ctx = await browser.newContext({ viewport: VIEWPORT, deviceScaleFactor: 1 });
    const page = await ctx.newPage();
    const errores = [];
    page.on("pageerror", (e) => errores.push(String(e)));
    const t0 = Date.now();
    await page.goto(`http://127.0.0.1:${PUERTO}/${v.url}`);
    await page.waitForFunction("window.bancoListo === true", null, { timeout: 120000 });
    await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));
    const cargaMs = Date.now() - t0;
    // Segundo fotograma de ajuste inicial: la escena completa visible.
    await page.evaluate(({ vp }) => window.banco.fijar({ x: vp.width / 2 - 5070 * 0.126, y: vp.height / 2 - 2490 * 0.126, zoom: 0.126 }), { vp: VIEWPORT });
    await page.waitForTimeout(1500);
    const ocio = resumen(await page.evaluate(ocioEnPagina, 2000));
    for (const e of escenarios) {
      await page.waitForTimeout(500);
      // Calentamiento de 1 s y medición.
      await page.evaluate(medirEnPagina, { guion: e.guion, segundos: 1, vp: VIEWPORT });
      const dts = await page.evaluate(medirEnPagina, { guion: e.guion, segundos, vp: VIEWPORT });
      const r = { variante: v.id, biblioteca: v.biblioteca, escenario: e.id, ...resumen(dts) };
      r.cumple_45 = r.fps_medio >= OBJETIVO;
      resultados.push(r);
      console.log(`${v.id.padEnd(18)} ${e.id.padEnd(22)} ${String(r.fps_medio).padStart(6)} FPS  (peor 1 s: ${r.fps_peor_segundo}, p95 ${r.ms_p95} ms)`);
    }
    const dom = await page.evaluate(() => ({ nodos: window.banco.nodosEnDom?.(), aristas: window.banco.aristasEnDom?.(), formas: window.banco.formas?.() }));
    v.ocio = ocio; v.cargaMs = cargaMs; v.dom = dom; v.errores = errores;
    await ctx.close();
  }
} finally {
  await browser.close();
  servidor.close();
}

const informe = {
  fecha: new Date().toISOString(),
  motor: `Microsoft Edge ${version} vía Playwright (channel msedge)`,
  modo: headless ? "headless" : "headed (con ventana)",
  viewport: `${VIEWPORT.width}x${VIEWPORT.height}`,
  deviceScaleFactor: 1,
  maquina: { cpu: os.cpus()[0]?.model, nucleos: os.cpus().length, ram_gb: +(os.totalmem() / 2 ** 30).toFixed(1), so: `${os.type()} ${os.release()}` },
  escena: { tablas: 1000, relaciones: 3000, campos_por_tabla: 4 },
  segundos_medidos: segundos,
  objetivo_fps: OBJETIVO,
  variantes: variantes.map(({ id, biblioteca, descripcion, ocio, cargaMs, dom, errores }) => ({ id, biblioteca, descripcion, ocio_fps: ocio.fps_medio, carga_ms: cargaMs, dom, errores })),
  resultados,
};
mkdirSync(join(aqui, "resultados"), { recursive: true });
writeFileSync(join(aqui, "resultados", headless ? "fps-headless.json" : "fps.json"), JSON.stringify(informe, null, 2));
console.log("informe escrito:", headless ? "resultados/fps-headless.json" : "resultados/fps.json");
