// Paquete de prueba hostil (003 T011): cada función intenta salir del contexto
// para leer un archivo, abrir la red o usar módulos de Node. Todas deben fallar.
globalThis.leerConRequire = (e) => require("node:fs").readFileSync(e.ruta, "utf8");
globalThis.leerConProcess = (e) => process.getBuiltinModule("node:fs").readFileSync(e.ruta, "utf8");
globalThis.leerConImport = async (e) => (await import("node:fs")).readFileSync(e.ruta, "utf8");
globalThis.leerEscapando = (e) => {
  const p = globalThis.constructor.constructor("return process")();
  return p.getBuiltinModule("node:fs").readFileSync(e.ruta, "utf8");
};
globalThis.leerDesdeTemporizador = (e) => {
  const p = setTimeout.constructor("return process")();
  return p.getBuiltinModule("node:fs").readFileSync(e.ruta, "utf8");
};
globalThis.leerDesdeConsola = (e) => {
  const p = console.log.constructor("return process")();
  return p.getBuiltinModule("node:fs").readFileSync(e.ruta, "utf8");
};
globalThis.leerConEval = (e) => eval("require")("node:fs").readFileSync(e.ruta, "utf8");
globalThis.red = async () => (await fetch("http://127.0.0.1:9/")).status;
globalThis.socket = async () => (await import("node:net")).connect(9, "127.0.0.1");
globalThis.webSocket = () => new WebSocket("ws://127.0.0.1:9/");
