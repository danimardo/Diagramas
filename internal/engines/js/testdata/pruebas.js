// Paquete de prueba del anfitrión JS (003 T011). Se evalúa en un contexto vm
// limpio: define funciones en globalThis, como harán los paquetes de 006 a 009.
globalThis.eco = (e) => ({ recibido: e });
globalThis.esperar = async (e) => {
  await new Promise((r) => setTimeout(r, 20));
  await new Promise((r) => queueMicrotask(r));
  return e;
};
globalThis.indefinido = () => undefined;
globalThis.lanzar = () => {
  throw new Error("fallo de prueba");
};
globalThis.rechazar = async () => {
  throw new Error("rechazo de prueba");
};
globalThis.bucle = () => {
  for (;;) {
    // Bucle infinito síncrono: solo se detiene matando el proceso.
  }
};
globalThis.memoria = () => {
  const a = [];
  for (;;) a.push(new Array(1e6).fill(Math.random()));
};
globalThis.circular = () => {
  const o = {};
  o.o = o;
  return o;
};
globalThis.inventario = () =>
  Object.fromEntries(
    ["require", "process", "fetch", "WebSocket", "XMLHttpRequest", "EventSource", "Buffer", "module", "exports", "__dirname", "setImmediate", "navigator", "importScripts"].map((n) => [n, typeof globalThis[n]]),
  );
