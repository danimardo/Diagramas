// 017 · Perfilador de CPU (herramienta de diagnóstico, no mide aceptación).
// Reutiliza el arranque de medir.mjs. Orig: Arnés de medida de RNF-071 sobre el ejecutable de escritorio
// compilado con la etiqueta `medida`. Cada ejecución arranca un proceso nuevo con
// datos propios y mide los siete indicadores sobre el mismo escenario.
//
//   node medir.mjs [--escenario=dbml,secuencias] [--ejecuciones=20] [--salida=carpeta]
//
// Lee README.md antes de usar sus resultados como evidencia.
import { execFileSync, spawn } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { randomUUID } from "node:crypto";
import { createRequire } from "node:module";
import { cpus, release, tmpdir, totalmem } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { EJECUCIONES, OBJETIVOS, serie } from "./serie.mjs";

const aqui = dirname(fileURLToPath(import.meta.url));
const raiz = resolve(aqui, "../..");
const { chromium } = createRequire(join(raiz, "frontend/package.json"))("@playwright/test");
const arg = (n, d) => process.argv.find((a) => a.startsWith(`--${n}=`))?.slice(n.length + 3) ?? d;

const EXTENSION = { dbml: "dbml", "dbml-estres": "dbml", secuencias: "mmd", bpmn: "bpmn", mermaid: "mmd" };
const BUSCADO = { dbml: "Table", "dbml-estres": "Table", secuencias: "participant", bpmn: "sequenceFlow", mermaid: "-->" };
const ESCENARIOS = arg("escenario", "dbml,secuencias,bpmn,mermaid").split(",");
const N = Number(arg("ejecuciones", EJECUCIONES));
const SALIDA = resolve(arg("salida", join(aqui, "resultados")));
const PUERTO = Number(arg("puerto", process.env.DIAGRAMAS_PUERTO_MEDIDA ?? 34191));
const EXE = resolve(raiz, arg("exe", ".task/diagramas-medida.exe"));
const MARCA = "ʘ"; // no aparece en ningún escenario: identifica la llamada de la pulsación

const pausa = (ms) => new Promise((r) => setTimeout(r, ms));
async function hasta(f, que, ms) {
  const t = Date.now();
  for (;;) {
    const r = await Promise.resolve().then(f).catch(() => null);
    if (r) return r;
    if (Date.now() - t > ms) throw new Error(`plazo agotado: ${que}`);
    await pausa(50);
  }
}
const ps = (orden) => execFileSync("pwsh", ["-NoProfile", "-NonInteractive", "-Command", orden], { encoding: "utf8" }).trim();

function equipo() {
  const so = JSON.parse(ps("Get-CimInstance Win32_OperatingSystem | Select-Object Caption,BuildNumber | ConvertTo-Json -Compress"));
  const disco = ps("(Get-PhysicalDisk | Select-Object -First 1).MediaType");
  return { cpu: cpus()[0].model.trim(), nucleos: Number(ps("(Get-CimInstance Win32_Processor | Measure-Object NumberOfCores -Sum).Sum")), memoria: totalmem(), disco, sistema: so.Caption, versionWindows: `${release()} (${so.BuildNumber})`, webview2: null };
}

/** Memoria privada del proceso y de todos sus descendientes (WebView2 y Node). */
function memoria(pid) {
  const ps1 = "Get-CimInstance Win32_Process | Select-Object ProcessId,ParentProcessId,PrivatePageCount | ConvertTo-Json -Compress";
  const todos = JSON.parse(ps(ps1));
  const arbol = new Set([pid]);
  for (let antes = 0; antes !== arbol.size; ) {
    antes = arbol.size;
    for (const p of todos) if (arbol.has(p.ParentProcessId)) arbol.add(p.ProcessId);
  }
  return todos.filter((p) => arbol.has(p.ProcessId)).reduce((s, p) => s + Number(p.PrivatePageCount), 0);
}

function msDeArranque(local) {
  for (const f of readdirSync(local, { recursive: true, encoding: "utf8" })) {
    if (!f.endsWith(".log")) continue;
    for (const l of readFileSync(join(local, f), "utf8").split("\n")) if (l.includes('"ARR-VENTANA-UTIL"')) return Number(/"desdeProcesoMs":(\d+)/.exec(l)?.[1]);
  }
  return null;
}


const FASE = arg("fase", "navegacion");
const ESC = arg("escenario", "dbml");
if (!existsSync(EXE)) throw new Error(`Falta ${EXE}: usa «wails3 task rendimiento»`);
mkdirSync(SALIDA, { recursive: true });
const dir0 = mkdtempSync(join(tmpdir(), "diagramas-escenario-"));
execFileSync("go", ["run", "./tests/rendimiento/generador/generar", ESC, join(dir0, "modelo")], { cwd: raiz, stdio: "inherit" });
const modelo = readFileSync(join(dir0, "modelo"), "utf8");
rmSync(dir0, { recursive: true, force: true });
const extension = EXTENSION[ESC];

const dir = mkdtempSync(join(tmpdir(), "diagramas-perfil-"));
const local = join(dir, "local");
const carpeta = join(dir, "proyecto");
const documento = join(carpeta, `modelo.${extension}`);
[local, join(dir, "roaming"), carpeta].forEach((d) => mkdirSync(d));
writeFileSync(documento, modelo);
const tipo = extension === "mmd" ? "mermaid" : extension;
const manifiesto = JSON.parse(readFileSync(join(raiz, "tests/fixtures/proyectos/ventas/manifest.json"), "utf8"));
manifiesto.proyecto = { id: randomUUID(), nombre: "Medida" };
manifiesto.documentos = [{ id: randomUUID(), ruta: `modelo.${extension}`, tipo, vinculado: false }];
manifiesto.vistas = [];
writeFileSync(join(carpeta, "manifest.json"), JSON.stringify(manifiesto));
const env = { ...process.env, LOCALAPPDATA: local, APPDATA: join(dir, "roaming"), DIAGRAMAS_MEDIDA_PUERTO: String(PUERTO) };
const proceso = spawn(EXE, [], { env, stdio: "ignore" });
let navegador;
try {
  navegador = await hasta(() => chromium.connectOverCDP(`http://127.0.0.1:${PUERTO}`), "ventana", 30_000);
  const pagina = await hasta(() => navegador.contexts()[0]?.pages()[0], "página", 10_000);
  const cdp = await pagina.context().newCDPSession(pagina);
  await pagina.bringToFront();
  await pagina.getByRole("button", { name: "Abrir carpeta de proyecto…" }).click();
  const abrir = pagina.getByRole("dialog", { name: "Abrir carpeta de proyecto" });
  await abrir.getByLabel("Ruta absoluta").fill(carpeta);
  await abrir.getByRole("button", { name: "Aceptar" }).click();
  await abrir.waitFor({ state: "hidden" });
  await cdp.send("Profiler.enable");
  await cdp.send("Profiler.setSamplingInterval", { interval: 200 });
  const perfil = async (f) => {
    await cdp.send("Profiler.start");
    await f();
    return (await cdp.send("Profiler.stop")).profile;
  };
  let p;
  const t0 = performance.now();
  const abrirDoc = async () => {
    spawn(EXE, [documento], { env, stdio: "ignore" });
    await pagina.waitForFunction(() => document.querySelector(".svelte-flow__node:not([data-id='zona:sin-cargar'])") || document.querySelector("[data-panoramica][data-listo='1']"), null, { polling: "raf", timeout: 90_000 });
  };
  if (FASE === "apertura") p = await perfil(async () => { await abrirDoc(); await pausa(1500); });
  else {
    await abrirDoc();
    await pagina.getByRole("textbox", { name: /^Texto de / }).waitFor({ timeout: 30_000 });
    await pagina.locator("[data-carga]").waitFor({ state: "detached", timeout: 60_000 }).catch(() => {});
    await pausa(3000);
  }
  console.log("apertura ms", Math.round(performance.now() - t0));
  const caja = await pagina.locator("[data-motor]").boundingBox();
  const [x, y] = [caja.x + caja.width / 2, caja.y + caja.height / 2];
  await pagina.mouse.move(x, y);
  const info = await pagina.evaluate(() => ({ nodos: document.querySelectorAll(".svelte-flow__node").length, aristas: document.querySelectorAll(".svelte-flow__edge").length, dom: document.getElementsByTagName("*").length, heap: performance.memory?.usedJSHeapSize }));
  console.log("DOM", JSON.stringify(info));
  console.log("DOM desglose", JSON.stringify(await pagina.evaluate(() => {
    const cuenta = (sel) => { const m = {}; document.querySelectorAll(sel + " *").forEach((e) => { const k = e.tagName.toLowerCase() + (e.getAttribute("class") ? "." + e.getAttribute("class").split(" ")[0] : ""); m[k] = (m[k] ?? 0) + 1; }); return Object.entries(m).sort((a, b) => b[1] - a[1]).slice(0, 8); };
    return { nodos: cuenta(".svelte-flow__nodes"), aristas: cuenta(".svelte-flow__edges"), etiquetas: cuenta(".svelte-flow__edgelabel-renderer"), zoom: document.querySelector(".svelte-flow__viewport")?.style.transform, nivel: document.querySelector(".nodo")?.dataset.nivel };
  })));
  if (FASE === "experimentos") {
    // Alterna «sin cambios» y cada variante CSS en la misma instancia: la carga ajena afecta a ambas por igual.
    await cdp.send("Performance.enable");
    const metricas = async () => Object.fromEntries((await cdp.send("Performance.getMetrics")).metrics.map((m) => [m.name, m.value]));
    const caja = await pagina.locator("[data-motor]").boundingBox();
    const [x, y] = [caja.x + caja.width / 2, caja.y + caja.height / 2];
    await pagina.mouse.move(x, y);
    await pagina.evaluate(() => { const m = (globalThis.__fps = { n: 0, sigue: true }); const paso = () => { m.n++; if (m.sigue) requestAnimationFrame(paso); }; requestAnimationFrame(paso); });
    const ventana = async (ms) => {
      const m0 = await metricas();
      const n0 = await pagina.evaluate(() => globalThis.__fps.n);
      const t0 = performance.now();
      for (let t = performance.now(), i = 0; performance.now() - t < ms; i++) await pagina.mouse.wheel(0, Math.floor(i / 10) % 2 ? 60 : -60);
      const dt = performance.now() - t0;
      const n1 = await pagina.evaluate(() => globalThis.__fps.n);
      const m1 = await metricas();
      return { fps: ((n1 - n0) * 1000) / dt, script: (m1.ScriptDuration - m0.ScriptDuration) * 1000 / (n1 - n0), tarea: (m1.TaskDuration - m0.TaskDuration) * 1000 / (n1 - n0) };
    };
    for (let i = 0; i < 4; i++) console.log("calentamiento", JSON.stringify(await ventana(4000)));
    const variantes = JSON.parse(readFileSync(arg("variantes"), "utf8"));
    for (const [nombre, js] of Object.entries(variantes)) {
      const A = [], B = [];
      for (let r = 0; r < 3; r++) {
        await pagina.evaluate(() => document.getElementById("exp")?.remove());
        A.push(await ventana(2000));
        await pagina.evaluate(js);
        B.push(await ventana(2000));
      }
      await pagina.evaluate(() => document.getElementById("exp")?.remove());
      const med = (l, k) => (l.reduce((a, b) => a + b[k], 0) / l.length).toFixed(1);
      console.log(nombre.padEnd(22), "sin:", med(A, "fps"), "fps", med(A, "script"), "ms-js/cuadro", med(A, "tarea"), "ms-tarea/cuadro", "| con:", med(B, "fps"), "fps", med(B, "script"), "ms-js/cuadro", med(B, "tarea"), "ms-tarea/cuadro");
    }
  } else
  if (FASE === "navegacion") {
    const antes = arg("antes", "");
    if (antes) console.log("antes ->", await pagina.evaluate(antes));
    await pagina.evaluate(() => {
      const m = (globalThis.__fps = { n: 0, inicio: performance.now(), sigue: true });
      const paso = () => { m.n++; if (m.sigue) requestAnimationFrame(paso); };
      requestAnimationFrame(paso);
    });
    await cdp.send("Performance.enable");
    const metricas = async () => Object.fromEntries((await cdp.send("Performance.getMetrics")).metrics.map((m) => [m.name, m.value]));
    const m0 = await metricas();
    const traza = process.argv.includes("--traza");
    const eventos = [];
    if (traza) {
      cdp.on("Tracing.dataCollected", (d) => eventos.push(...d.value));
      await cdp.send("Tracing.start", { categories: "devtools.timeline,disabled-by-default-devtools.timeline,cc,gpu,viz,benchmark", transferMode: "ReportEvents" });
    }
    p = await perfil(async () => {
      for (let t = performance.now(), i = 0; performance.now() - t < 3000; i++) await pagina.mouse.wheel(0, Math.floor(i / 10) % 2 ? 60 : -60);
      await pagina.mouse.down({ button: "middle" });
      for (let t = performance.now(), i = 0; performance.now() - t < 3000; i++) await pagina.mouse.move(x + 150 * Math.sin(i / 15), y + 80 * Math.cos(i / 15));
      await pagina.mouse.up({ button: "middle" });
    });
    if (traza) {
      const fin = new Promise((r) => cdp.once("Tracing.tracingComplete", r));
      await cdp.send("Tracing.end");
      await fin;
      const suma = new Map();
      for (const e of eventos) if (e.ph === "X" && e.dur) { const k = `${e.name}`; suma.set(k, (suma.get(k) ?? 0) + e.dur); }
      console.log("TRAZA (suma de duraciones, incluye anidados)");
      [...suma.entries()].sort((a, b) => b[1] - a[1]).slice(0, 25).forEach(([k, v]) => console.log(String(Math.round(v / 1000)).padStart(6), "ms", k));
    }
    const m1 = await metricas();
    const d = (k) => Math.round((m1[k] - m0[k]) * 1000);
    console.log("CPU ms (hilo principal): tarea", d("TaskDuration"), "script", d("ScriptDuration"), "diseño", d("LayoutDuration"), "estilo", d("RecalcStyleDuration"));
    console.log("FPS", await pagina.evaluate(() => { const m = globalThis.__fps; m.sigue = false; return (m.n * 1000) / (performance.now() - m.inicio); }));
    console.log("DOM tras", JSON.stringify(await pagina.evaluate(() => ({ nodos: document.querySelectorAll(".svelte-flow__node").length, aristas: document.querySelectorAll(".svelte-flow__edge").length }))));
  }
  if (FASE === "editor") {
    const texto = pagina.getByRole("textbox", { name: /^Texto de / });
    await texto.click();
    await pagina.keyboard.press("Control+End");
    await pagina.evaluate(() => {
      const reg = (globalThis.__red = []);
      addEventListener("beforeinput", () => reg.push({ t: performance.now(), e: "tecla" }), { capture: true });
      const original = globalThis.fetch;
      globalThis.fetch = async (...a) => {
        const t = performance.now();
        const cuerpo = String(a[1]?.body ?? "");
        const r = await original(...a);
        reg.push({ t, ms: Math.round(performance.now() - t), url: String(a[0]).slice(-40), cuerpo: cuerpo.slice(0, 60), bytes: cuerpo.length });
        return r;
      };
    });
    const trazaEd = process.argv.includes("--traza");
    const evEd = [];
    if (trazaEd) {
      cdp.on("Tracing.dataCollected", (d) => evEd.push(...d.value));
      await cdp.send("Tracing.start", { categories: "devtools.timeline,disabled-by-default-devtools.timeline,blink,blink.user_timing", transferMode: "ReportEvents" });
    }
    p = await perfil(async () => {
      await pagina.keyboard.insertText(MARCA);
      await pausa(3000);
    });
    if (trazaEd) {
      const fin = new Promise((r) => cdp.once("Tracing.tracingComplete", r));
      await cdp.send("Tracing.end");
      await fin;
      const largos = evEd.filter((e) => e.ph === "X" && e.dur > 15000).sort((a, b) => a.ts - b.ts);
      const t0 = largos[0]?.ts ?? 0;
      for (const e of largos) console.log("EV", String(Math.round((e.ts - t0) / 1000)).padStart(6), "ms +", String(Math.round(e.dur / 1000)).padStart(4), e.name, JSON.stringify(e.args?.data ?? {}).slice(0, 120));
    }
    console.log("RED", JSON.stringify(await pagina.evaluate(() => globalThis.__red.map((r) => ({ ...r, t: Math.round(r.t) })))));
  }
  if (p) writeFileSync(join(SALIDA, `perfil-${ESC}-${FASE}.cpuprofile`), JSON.stringify(p));
  // Tiempo propio por función.
  const por = new Map();
  const nodos = new Map((p ?? { nodes: [] }).nodes.map((n) => [n.id, n]));
  const dt = p?.timeDeltas;
  (p?.samples ?? []).forEach((id, i) => {
    const n = nodos.get(id);
    const cf = n.callFrame;
    const k = `${cf.functionName || "(anónima)"} ${cf.url.split("/").pop()}:${cf.lineNumber}`;
    por.set(k, (por.get(k) ?? 0) + (dt[i] ?? 0));
  });
  const total = [...por.values()].reduce((a, b) => a + b, 0);
  console.log("total ms", Math.round(total / 1000));
  [...por.entries()].sort((a, b) => b[1] - a[1]).slice(0, 35).forEach(([k, v]) => console.log(String(Math.round(v / 1000)).padStart(6), "ms", k));
} finally {
  execFileSync("taskkill", ["/PID", String(proceso.pid), "/T", "/F"], { stdio: "ignore" });
  await pausa(1500);
  try { rmSync(dir, { recursive: true, force: true, maxRetries: 10, retryDelay: 300 }); } catch {}
}
