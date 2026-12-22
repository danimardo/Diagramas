// 017 T011 · Arnés de medida de RNF-071 sobre el ejecutable de escritorio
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

async function ejecucion(modelo, extension, buscado, anotar) {
  const dir = mkdtempSync(join(tmpdir(), "diagramas-medida-"));
  const local = join(dir, "local");
  const carpeta = join(dir, "proyecto");
  const documento = join(carpeta, `modelo.${extension}`);
  const salida = join(dir, "salida");
  [local, join(dir, "roaming"), salida, carpeta].forEach((d) => mkdirSync(d));
  writeFileSync(documento, modelo);
  const tipo = extension === "mmd" ? "mermaid" : extension;
  const manifiesto = JSON.parse(readFileSync(join(raiz, "tests/fixtures/proyectos/ventas/manifest.json"), "utf8"));
  manifiesto.proyecto = { id: randomUUID(), nombre: "Medida" };
  manifiesto.documentos = [{ id: randomUUID(), ruta: `modelo.${extension}`, tipo, vinculado: false }];
  manifiesto.vistas = [];
  writeFileSync(join(carpeta, "manifest.json"), JSON.stringify(manifiesto));
  const env = { ...process.env, LOCALAPPDATA: local, APPDATA: join(dir, "roaming"), DIAGRAMAS_MEDIDA_PUERTO: String(PUERTO) };
  const proceso = spawn(EXE, [], { env, stdio: "ignore" });
  let terminado = false;
  proceso.on("exit", () => (terminado = true));
  const medir = async (indicador, f) => {
    try {
      const v = await f();
      if (!Number.isFinite(v)) throw new Error("sin medida");
      anotar(indicador, v);
    } catch (e) {
      anotar(indicador, null, String(e.message).split("\n")[0]);
      await pagina?.screenshot({ path: join(SALIDA, `fallo-${extension}-${indicador}.png`) }).catch(() => {});
    }
  };
  let navegador;
  let pagina;
  try {
    navegador = await hasta(() => chromium.connectOverCDP(`http://127.0.0.1:${PUERTO}`), "ventana", 30_000);
    pagina = await hasta(() => navegador.contexts()[0]?.pages()[0], "página", 10_000);
    await medir("arranque", () => hasta(() => msDeArranque(local), "ARR-VENTANA-UTIL", 15_000));
    await pagina.bringToFront();

    // Buscar en el proyecto y exportar imágenes exigen un proyecto abierto.
    await pagina.getByRole("button", { name: "Abrir carpeta de proyecto…" }).click();
    const abrir = pagina.getByRole("dialog", { name: "Abrir carpeta de proyecto" });
    await abrir.getByLabel("Ruta absoluta").fill(carpeta);
    await abrir.getByRole("button", { name: "Aceptar" }).click();
    await abrir.waitFor({ state: "hidden" });
    const revisar = pagina.getByRole("button", { name: "Revisar acceso…" });
    if (!(await revisar.isVisible())) await pagina.getByRole("button", { name: "Explorador" }).first().click();
    await revisar.click();
    const acceso = pagina.getByRole("dialog", { name: "Acceso de Medida" });
    const escritura = acceso.getByRole("checkbox", { name: "Escritura" });
    await hasta(() => acceso.getByRole("button", { name: "Aplicar" }).isEnabled(), "permisos", 10_000);
    if (!(await escritura.isChecked())) await acceso.locator("label").filter({ hasText: "Escritura" }).click();
    await acceso.getByRole("button", { name: "Aplicar" }).click();
    await acceso.waitFor({ state: "hidden" });

    // Apertura: desde que se lanza el archivo (doble clic) hasta el primer dibujo.
    await medir("apertura", async () => {
      const t = performance.now();
      spawn(EXE, [documento], { env, stdio: "ignore" });
      await pagina.waitForFunction(() => document.querySelector(".svelte-flow__node:not([data-id='zona:sin-cargar'])") || document.querySelector("[data-panoramica][data-listo='1']") || document.querySelector("[data-motor='konva'][data-listo='1']"), null, { polling: "raf", timeout: 90_000 });
      return performance.now() - t;
    });
    if (process.argv.includes("--capturas")) await pagina.screenshot({ path: join(SALIDA, `apertura-${extension}.png`) });
    const texto = pagina.getByRole("textbox", { name: /^Texto de / });
    await texto.waitFor({ timeout: 30_000 });
    await pagina.locator("[data-carga]").waitFor({ state: "detached", timeout: 60_000 }).catch(() => {});

    // Editor: de la pulsación a la respuesta de Go con la revisión aplicada.
    await medir("editor", async () => {
      await pagina.evaluate((marca) => {
        const m = (globalThis.__medida = { tecla: 0, fin: 0 });
        addEventListener("beforeinput", () => (m.tecla ||= performance.now()), { capture: true });
        const original = globalThis.fetch;
        globalThis.fetch = async (...a) => {
          const cuerpo = String(a[1]?.body ?? "");
          const r = await original(...a);
          if (!m.fin && cuerpo.includes(marca)) m.fin = performance.now();
          return r;
        };
      }, MARCA);
      await texto.click();
      await pagina.keyboard.press("Control+End");
      await pagina.keyboard.insertText(MARCA);
      const v = await (await pagina.waitForFunction(() => globalThis.__medida.fin && globalThis.__medida.fin - globalThis.__medida.tecla, null, { timeout: 15_000 })).jsonValue();
      await pagina.keyboard.press("Control+z");
      return v;
    });
    await pausa(3000); // la escena de la edición termina antes de navegar

    // Navegación: 3 s de zoom con rueda y 3 s de desplazamiento con el botón central.
    await medir("navegacion", async () => {
      const caja = await pagina.locator("[data-motor]").boundingBox();
      const [x, y] = [caja.x + caja.width / 2, caja.y + caja.height / 2];
      await pagina.mouse.move(x, y);
      await pagina.evaluate(() => {
        const m = (globalThis.__fps = { n: 0, inicio: performance.now(), sigue: true });
        const paso = () => {
          m.n++;
          if (m.sigue) requestAnimationFrame(paso);
        };
        requestAnimationFrame(paso);
      });
      for (let t = performance.now(), i = 0; performance.now() - t < 3000; i++) await pagina.mouse.wheel(0, Math.floor(i / 10) % 2 ? 60 : -60);
      await pagina.mouse.down({ button: "middle" });
      for (let t = performance.now(), i = 0; performance.now() - t < 3000; i++) await pagina.mouse.move(x + 150 * Math.sin(i / 15), y + 80 * Math.cos(i / 15));
      await pagina.mouse.up({ button: "middle" });
      return pagina.evaluate(() => {
        const m = globalThis.__fps;
        m.sigue = false;
        return (m.n * 1000) / (performance.now() - m.inicio);
      });
    });

    await medir("busqueda", async () => {
      await pagina.keyboard.press("Control+Shift+F");
      const campo = pagina.getByRole("searchbox", { name: "Texto a buscar" });
      await campo.fill(buscado);
      const t = performance.now();
      await campo.press("Enter");
      await pagina.getByText(/coincidencias? en \d+ documentos?/).waitFor({ timeout: 30_000 });
      return performance.now() - t;
    });
    await medir("memoria", async () => memoria(proceso.pid));
    await medir("exportacionSvg", async () => {
      await pagina.keyboard.press("Control+e");
      const d = pagina.getByRole("dialog", { name: "Exportar" });
      await d.getByRole("radio", { name: "SVG" }).check({ force: true });
      await d.getByLabel("Carpeta de destino").fill(salida);
      const t = performance.now();
      await d.getByRole("button", { name: "Exportar", exact: true }).click();
      await d.getByText(/^Exportado en /).waitFor({ timeout: 60_000 });
      return performance.now() - t;
    });
  } catch (e) {
    anotar(null, null, String(e.message).split("\n")[0]);
    await pagina?.screenshot({ path: join(SALIDA, `fallo-${extension}.png`) }).catch(() => {});
  } finally {
    const version = navegador?.version() ?? null;
    if (!terminado) execFileSync("taskkill", ["/PID", String(proceso.pid), "/T", "/F"], { stdio: "ignore" }); // el proceso lo creó este arnés
    await hasta(() => terminado, "fin del proceso", 10_000).catch(() => {});
    await pausa(500);
    try {
      rmSync(dir, { recursive: true, force: true, maxRetries: 10, retryDelay: 300 });
    } catch {
      console.warn(`No se pudo borrar ${dir}`);
    }
    return version;
  }
}

if (!existsSync(EXE)) throw new Error(`Falta ${EXE}: usa «wails3 task rendimiento»`);
mkdirSync(SALIDA, { recursive: true });
const datosEquipo = equipo();
const versionProducto = execFileSync("git", ["describe", "--always", "--dirty"], { cwd: raiz, encoding: "utf8" }).trim();
const fecha = new Date().toISOString();
const resumen = [];
for (const escenario of ESCENARIOS) {
  if (!EXTENSION[escenario]) throw new Error(`escenario desconocido: ${escenario}`);
  const dir = mkdtempSync(join(tmpdir(), "diagramas-escenario-"));
  const archivo = join(dir, "modelo");
  execFileSync("go", ["run", "./tests/rendimiento/generador/generar", escenario, archivo], { cwd: raiz, stdio: "inherit" });
  const modelo = readFileSync(archivo, "utf8");
  rmSync(dir, { recursive: true, force: true });
  const valores = Object.fromEntries(Object.keys(OBJETIVOS).map((k) => [k, []]));
  const fallos = Object.fromEntries(Object.keys(OBJETIVOS).map((k) => [k, []]));
  for (let i = 0; i < N; i++) {
    const vistos = new Set();
    datosEquipo.webview2 =
      (await ejecucion(modelo, EXTENSION[escenario], BUSCADO[escenario], (ind, v, error) => {
        if (ind === null) {
          for (const k of Object.keys(OBJETIVOS)) if (!vistos.has(k)) fallos[k].push(`ejecución ${i + 1}: ${error}`);
          return;
        }
        vistos.add(ind);
        if (v === null) fallos[ind].push(`ejecución ${i + 1}: ${error}`);
        else valores[ind].push(v);
      })) ?? datosEquipo.webview2;
    console.log(`${escenario} ${i + 1}/${N}`);
  }
  for (const indicador of Object.keys(OBJETIVOS)) {
    const s = { ...serie({ indicador, escenarioId: escenario, equipo: datosEquipo, versionProducto, valores: valores[indicador], fallos: fallos[indicador] }), fecha };
    writeFileSync(join(SALIDA, `${versionProducto}-${escenario}-${indicador}.json`), JSON.stringify(s, null, 2) + "\n");
    resumen.push({ escenario, indicador, valor: s.valor, objetivo: s.objetivo, unidad: s.unidad, cumple: s.cumple, fallos: s.fallos.length });
  }
}
console.table(resumen);
if (resumen.some((r) => r.cumple !== true)) process.exitCode = 1;
