// Resumen comparable de una distribución: número de nodos, huella FNV-1a de
// las coordenadas redondeadas a 0,1 y una muestra.
export function resumen(nodos) {
  nodos.sort((a, b) => (a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0));
  let h = 0x811c9dc5;
  const texto = nodos.map(([id, x, y]) => `${id}:${x.toFixed(1)},${y.toFixed(1)}`).join(";");
  for (let i = 0; i < texto.length; i++) {
    h ^= texto.charCodeAt(i);
    h = Math.imul(h, 0x01000193) >>> 0;
  }
  return { nodos: nodos.length, huella: h.toString(16), muestra: texto.slice(0, 120), etiquetas: nodos.map((n) => n[0]) };
}
