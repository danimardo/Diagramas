// RF-136 · Selección con recuadro en las secuencias (los grafos usan la de
// @xyflow): como allí, entra lo que queda entero dentro.
import type { Caja } from "./geometria";

export interface Punto {
  x: number;
  y: number;
}

export function enteros(cajas: readonly Caja[], a: Punto, b: Punto): string[] {
  const [x0, x1] = [Math.min(a.x, b.x), Math.max(a.x, b.x)];
  const [y0, y1] = [Math.min(a.y, b.y), Math.max(a.y, b.y)];
  return cajas.filter((c) => c.x >= x0 && c.x + c.ancho <= x1 && c.y >= y0 && c.y + c.alto <= y1).map((c) => c.id);
}
