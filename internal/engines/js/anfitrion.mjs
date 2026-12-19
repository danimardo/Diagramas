// Programa anfitrión del motor JS (003 T011). Go lo pasa con `-e` y
// `--input-type=module` a un Node lanzado con `--permission`, sin permisos de
// archivos, procesos, hilos, complementos ni WASI. Habla líneas JSON por
// stdin/stdout. Cada paquete se evalúa en su propio contexto vm, que solo
// tiene los intrínsecos del lenguaje y las ayudas definidas dentro de él:
// ningún objeto del anfitrión entra en el contexto, de modo que su código no
// alcanza `process`, `require`, `fetch`, `import()` ni el reino del anfitrión.
import vm from "node:vm";
import { createInterface } from "node:readline";

const entrada = process.stdin;
const salida = process.stdout;
const version = process.version;
const salir = process.exit.bind(process);

// Defensa en profundidad: Node 24 no limita la red con --permission, así que
// el anfitrión retira de su propio ámbito global lo que da acceso a red o a
// módulos antes de evaluar código ajeno.
for (const n of ["fetch", "WebSocket", "EventSource", "XMLHttpRequest", "Request", "Response", "Headers", "FormData", "navigator", "process", "require", "module", "Buffer"]) {
  try {
    delete globalThis[n];
  } catch {
    // Algunos globales no se pueden borrar; no aparecen en el contexto vm.
  }
}

// Ayudas que se definen dentro de cada contexto, con sus propios intrínsecos:
// temporizadores sobre una cola que el anfitrión avanza, consola muda y la
// API interna __diagramas (no enumerable ni modificable).
const ayudas = `(() => {
  "use strict";
  const g = globalThis;
  const cola = new Map();
  let siguiente = 1;
  let estado = "";
  const mensaje = (e) => { try { return String(e && e.message !== undefined ? e.message : e).slice(0, 500); } catch { return "error"; } };
  const fallar = (e) => { if (estado === "") estado = "e" + mensaje(e); };
  const terminar = (v) => {
    if (estado !== "") return;
    try {
      const s = JSON.stringify(v === undefined ? null : v);
      estado = typeof s === "string" ? "o" + s : "o" + "null";
    } catch (e) { fallar(e); }
  };
  g.setTimeout = (f, ms, ...a) => { const id = siguiente++; cola.set(id, { f, a, t: Date.now() + (Number(ms) || 0) }); return id; };
  g.clearTimeout = (id) => { cola.delete(id); };
  g.queueMicrotask = (f) => { Promise.resolve().then(f); };
  const mudo = () => {};
  g.console = { log: mudo, info: mudo, warn: mudo, error: mudo, debug: mudo, trace: mudo };
  const api = Object.freeze({
    iniciar(funcion, texto) {
      estado = "";
      cola.clear();
      const f = Object.prototype.hasOwnProperty.call(g, funcion) ? g[funcion] : undefined;
      if (typeof f !== "function") { estado = "f"; return; }
      let valor;
      try { valor = JSON.parse(texto); } catch (e) { fallar(e); return; }
      try { Promise.resolve(f(valor)).then(terminar, fallar); } catch (e) { fallar(e); }
    },
    estado() { return estado; },
    avanzar() {
      const ahora = Date.now();
      let n = 0;
      for (const [id, x] of cola) {
        if (x.t > ahora) continue;
        cola.delete(id);
        n++;
        try { x.f(...x.a); } catch (e) { fallar(e); }
      }
      return n;
    },
  });
  Object.defineProperty(g, "__diagramas", { value: api, enumerable: false, configurable: false, writable: false });
})();`;

const paquetes = new Map();

const escribir = (texto) =>
  new Promise((resolver) => {
    if (salida.write(texto + "\n")) resolver();
    else salida.once("drain", resolver);
  });

const responderError = (id, motivo) => escribir(JSON.stringify({ id, error: motivo }));

const esperar = (inmediato) => new Promise((r) => (inmediato ? setImmediate(r) : setTimeout(r, 1)));

async function ejecutar(m) {
  const api = paquetes.get(m.paquete);
  if (api === undefined) return responderError(m.id, "paquete-desconocido");
  api.iniciar(m.funcion, m.entrada);
  let estado;
  while ((estado = api.estado()) === "") {
    await esperar(api.avanzar() > 0);
  }
  if (typeof estado !== "string") return responderError(m.id, "salida-no-valida");
  if (estado === "f") return responderError(m.id, "funcion-desconocida");
  if (estado[0] === "e") return responderError(m.id, "excepcion");
  const json = estado.slice(1);
  if (/[\r\n]/.test(json)) return responderError(m.id, "salida-no-valida");
  return escribir(`{"id":${m.id},"ok":${json}}`);
}

function cargar(m) {
  const ctx = vm.createContext(vm.constants.DONT_CONTEXTIFY);
  try {
    vm.runInContext(ayudas, ctx, { filename: "diagramas-ayudas.js" });
    vm.runInContext(m.codigo, ctx, { filename: m.paquete + ".js" });
  } catch {
    paquetes.delete(m.paquete);
    return responderError(m.id, "carga");
  }
  paquetes.set(m.paquete, vm.runInContext("__diagramas", ctx));
  return escribir(JSON.stringify({ id: m.id, ok: true }));
}

await escribir(JSON.stringify({ id: 0, version }));
const lineas = createInterface({ input: entrada, crlfDelay: Infinity });
for await (const linea of lineas) {
  let m;
  try {
    m = JSON.parse(linea);
  } catch {
    await responderError(-1, "protocolo");
    continue;
  }
  if (m.op === "cargar") await cargar(m);
  else if (m.op === "ejecutar") await ejecutar(m);
  else await responderError(m.id, "protocolo");
}
salir(0);
