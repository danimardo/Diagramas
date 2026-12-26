// 005 · Reglas puras de la vista del lienzo (RF-135 y RF-137), comunes a los dos
// motores. La vista coloca un punto p de la escena en p × zoom + (x, y).
import type { Caja, Limites } from "./geometria";
import type { VistaLienzo } from "./vista";

export interface Tamano {
  ancho: number;
  alto: number;
}

/** Algún elemento asoma en el lienzo con esa vista. */
export function algunoVisible(cajas: Iterable<Caja>, v: VistaLienzo, tam: Tamano): boolean {
  for (const c of cajas) {
    const x = c.x * v.zoom + v.x;
    const y = c.y * v.zoom + v.y;
    if (x < tam.ancho && y < tam.alto && x + c.ancho * v.zoom > 0 && y + c.alto * v.zoom > 0) return true;
  }
  return false;
}

/** Vista con todo el contenido centrado; reduce cuanto haga falta y no amplía por encima de `maximo`. */
export function vistaAjustada(l: Limites, tam: Tamano, margen = 20, maximo = 1): VistaLienzo {
  const cabe = Math.min((tam.ancho - 2 * margen) / Math.max(l.ancho, 1), (tam.alto - 2 * margen) / Math.max(l.alto, 1));
  const zoom = Math.min(maximo, cabe > 0 ? cabe : maximo);
  return { x: tam.ancho / 2 - (l.x + l.ancho / 2) * zoom, y: tam.alto / 2 - (l.y + l.alto / 2) * zoom, zoom };
}
