#!/usr/bin/env node
// Arranque acompañado de Diagramas (001 T026, ARCHITECTURE «Desarrollo y
// distribución», R-012). Uso: `wails3 task arrancar` o `node scripts/arrancar.mjs`.
//
// - Resuelve las rutas desde la ubicación del script, no desde el directorio actual.
// - Serializa por copia: un cerrojo en .local/arrancar.lock impide dos arranques
//   en la misma copia; otra copia (worktree) usa su propio cerrojo y su puerto.
// - Comparte la URL de Vite en el bucle local con strictPort: si el puerto está
//   ocupado, prueba el siguiente (reintento acotado) y lo pasa a todos los
//   consumidores (WAILS_VITE_PORT, -port de wails3 dev).
// - Lanza un único `wails3 dev` en primer plano y mide escucha y primera petición.
// - Al cerrar, solo detiene el árbol de procesos que lanzó (por PID propio).
import { spawn, spawnSync } from "node:child_process";
import { appendFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { createServer } from "node:net";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const RAIZ = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const LOCAL = join(RAIZ, ".local");
const CERROJO = join(LOCAL, "arrancar.lock");
const MEDICIONES = join(LOCAL, "mediciones", "arranque.jsonl");
const PUERTO_BASE = Number(process.env.WAILS_VITE_PORT) || 9245;
const REINTENTOS_PUERTO = 10;
const ESPERA_ESCUCHA_MS = 120_000;

function vivo(pid) {
  try {
    process.kill(pid, 0);
    return true;
  } catch {
    return false;
  }
}

function tomarCerrojo() {
  mkdirSync(LOCAL, { recursive: true });
  try {
    writeFileSync(CERROJO, JSON.stringify({ pid: process.pid, inicio: new Date().toISOString() }), { flag: "wx" });
    return;
  } catch (e) {
    if (e.code !== "EEXIST") throw e;
  }
  let previo;
  try {
    previo = JSON.parse(readFileSync(CERROJO, "utf8"));
  } catch {
    throw new Error(`No se puede leer ${CERROJO}. Si no hay otro arranque en esta copia, bórralo y reintenta.`);
  }
  if (previo?.pid && vivo(previo.pid)) {
    throw new Error(`Ya hay un arranque en esta copia (PID ${previo.pid}). Ciérralo antes de reintentar.`);
  }
  // Cerrojo huérfano de un arranque que terminó sin limpiar.
  rmSync(CERROJO, { force: true });
  writeFileSync(CERROJO, JSON.stringify({ pid: process.pid, inicio: new Date().toISOString() }), { flag: "wx" });
}

function soltarCerrojo() {
  try {
    const actual = JSON.parse(readFileSync(CERROJO, "utf8"));
    if (actual.pid === process.pid) rmSync(CERROJO, { force: true });
  } catch {
    // Sin cerrojo propio que soltar.
  }
}

function puertoLibre(puerto) {
  return new Promise((ok) => {
    const s = createServer();
    s.once("error", () => ok(false));
    s.once("listening", () => s.close(() => ok(true)));
    s.listen(puerto, "127.0.0.1");
  });
}

async function elegirPuerto() {
  for (let i = 0; i < REINTENTOS_PUERTO; i++) {
    if (await puertoLibre(PUERTO_BASE + i)) return PUERTO_BASE + i;
  }
  throw new Error(`No hay puerto libre entre ${PUERTO_BASE} y ${PUERTO_BASE + REINTENTOS_PUERTO - 1}.`);
}

async function esperarEscucha(url, inicio, hijo) {
  while (Date.now() - inicio < ESPERA_ESCUCHA_MS && hijo.exitCode === null) {
    try {
      const r = await fetch(url);
      if (r.ok) return Date.now() - inicio;
    } catch {
      // Aún no escucha.
    }
    await new Promise((r) => setTimeout(r, 250));
  }
  return null;
}

function detenerArbol(hijo) {
  if (!hijo.pid || hijo.exitCode !== null) return;
  if (process.platform === "win32") {
    // Solo el árbol del PID que lanzó este script (/T), nunca por nombre de imagen.
    spawnSync("taskkill", ["/PID", String(hijo.pid), "/T", "/F"], { stdio: "ignore" });
  } else {
    try {
      process.kill(-hijo.pid, "SIGTERM");
    } catch {
      hijo.kill("SIGTERM");
    }
  }
}

function registrar(medicion) {
  mkdirSync(dirname(MEDICIONES), { recursive: true });
  appendFileSync(MEDICIONES, JSON.stringify(medicion) + "\n");
}

async function principal() {
  tomarCerrojo();
  process.on("exit", soltarCerrojo);

  const puerto = await elegirPuerto();
  const url = `http://127.0.0.1:${puerto}/`;
  const gotmp = join(LOCAL, "gotmp");
  mkdirSync(gotmp, { recursive: true });

  console.log(`Arrancando Diagramas en ${RAIZ}`);
  console.log(`Vite: ${url} (strictPort)`);
  const inicio = Date.now();
  const hijo = spawn("wails3", ["dev", "-config", "./build/config.yml", "-port", String(puerto)], {
    cwd: RAIZ,
    stdio: "inherit",
    shell: process.platform === "win32",
    detached: process.platform !== "win32",
    env: { ...process.env, WAILS_VITE_PORT: String(puerto), GOTMPDIR: gotmp, GOTOOLCHAIN: "local" },
  });

  // Escuchar la salida desde el principio: wails3 dev puede terminar antes de que Vite escuche.
  const salida = new Promise((ok) => hijo.on("exit", (c) => ok(c ?? 0)));
  hijo.on("error", (e) => console.error(`No se pudo lanzar wails3: ${e.message}`));

  let cerrando = false;
  const cerrar = () => {
    if (cerrando) return;
    cerrando = true;
    detenerArbol(hijo);
  };
  process.on("SIGINT", cerrar);
  process.on("SIGTERM", cerrar);

  const escuchaMs = await esperarEscucha(url, inicio, hijo);
  let primeraPeticionMs = null;
  if (escuchaMs !== null) {
    const t = Date.now();
    try {
      await fetch(url + "src/main.ts");
      primeraPeticionMs = Date.now() - t;
    } catch {
      // Se registra como nula.
    }
  }
  const medicion = {
    fecha: new Date().toISOString(),
    puerto,
    escuchaMs,
    primeraPeticionMs,
    nota: "La compilación y la ventana útil (ARR-VENTANA-UTIL) constan en el registro de la aplicación.",
  };
  registrar(medicion);
  if (escuchaMs === null) console.warn("Vite no respondió a tiempo; revisa la salida de wails3 dev.");
  // wails3 dev compila (bindings, frontend y Go) antes de lanzar Vite: la cifra incluye esa compilación.
  else if (escuchaMs > 10_000) console.warn(`La escucha llegó a los ${escuchaMs} ms, compilación previa incluida (> 10 s): ver docs/mediciones/arranque.md.`);
  else console.log(`Escucha en ${escuchaMs} ms; primera petición en ${primeraPeticionMs ?? "?"} ms.`);

  return await salida;
}

principal().then(
  (c) => process.exit(c),
  (e) => {
    console.error(e.message);
    process.exit(1);
  },
);
