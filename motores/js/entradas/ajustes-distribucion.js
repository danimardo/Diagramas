// Ajustes del entorno para el paquete de distribución (005 T007). El contexto
// vm del anfitrión solo tiene los intrínsecos del lenguaje: dagre llama a
// structuredClone y el código GWT de elkjs busca `window` para obtener Map y
// Set. Se evalúa antes que ambas bibliotecas (es la primera importación).
if (typeof globalThis.window === "undefined") globalThis.window = globalThis;

if (typeof globalThis.structuredClone === "undefined") {
  const clonar = (v, vistos) => {
    if (v === null || typeof v !== "object") return v;
    if (vistos.has(v)) return vistos.get(v);
    let copia;
    if (Array.isArray(v)) {
      copia = [];
      vistos.set(v, copia);
      for (const x of v) copia.push(clonar(x, vistos));
    } else if (v instanceof Map) {
      copia = new Map();
      vistos.set(v, copia);
      for (const [k, x] of v) copia.set(clonar(k, vistos), clonar(x, vistos));
    } else if (v instanceof Set) {
      copia = new Set();
      vistos.set(v, copia);
      for (const x of v) copia.add(clonar(x, vistos));
    } else if (v instanceof Date) {
      copia = new Date(v.getTime());
    } else {
      copia = {};
      vistos.set(v, copia);
      for (const k of Object.keys(v)) copia[k] = clonar(v[k], vistos);
    }
    return copia;
  };
  globalThis.structuredClone = (v) => clonar(v, new Map());
}
