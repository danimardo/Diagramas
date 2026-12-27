// 005 · Reglas puras de la vista del lienzo (RF-135 y RF-137), comunes a los dos
// motores. La vista coloca un punto p de la escena en p × zoom + (x, y).
import type { Caja, Limites } from "./geometria";
import type { VistaLienzo } from "./vista";

export interface Tamano {
  ancho: number;
  alto: number;
}

/** Parte mínima de los elementos que una vista repuesta debe mostrar (RF-135). */
const PARTE_VISIBLE = 0.1;

/** La vista no se ha movido: difieren menos de lo que se puede ver. */
export function mismaVista(a: VistaLienzo, b: VistaLienzo): boolean {
  return Math.abs(a.x - b.x) < 0.5 && Math.abs(a.y - b.y) < 0.5 && Math.abs(a.zoom - b.zoom) <= b.zoom * 0.001;
}

/** Asoman al menos una décima parte de los elementos, y alguno. */
export function seVeBastante(cajas: readonly Caja[], v: VistaLienzo, tam: Tamano): boolean {
  let vistos = 0;
  for (const c of cajas) {
    const x = c.x * v.zoom + v.x;
    const y = c.y * v.zoom + v.y;
    if (x < tam.ancho && y < tam.alto && x + c.ancho * v.zoom > 0 && y + c.alto * v.zoom > 0) vistos++;
  }
  return vistos > 0 && vistos >= cajas.length * PARTE_VISIBLE;
}

/** Vista con todo el contenido centrado; reduce cuanto haga falta y no amplía por encima de `maximo`. */
export function vistaAjustada(l: Limites, tam: Tamano, margen = 20, maximo = 1): VistaLienzo {
  const cabe = Math.min((tam.ancho - 2 * margen) / Math.max(l.ancho, 1), (tam.alto - 2 * margen) / Math.max(l.alto, 1));
  const zoom = Math.min(maximo, cabe > 0 ? cabe : maximo);
  return { x: tam.ancho / 2 - (l.x + l.ancho / 2) * zoom, y: tam.alto / 2 - (l.y + l.alto / 2) * zoom, zoom };
}
