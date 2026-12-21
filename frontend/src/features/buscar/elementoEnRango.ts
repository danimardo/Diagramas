// 004 · Resaltado cruzado de Buscar con el lienzo (CA-048, puntos de extensión
// de 005): identifica el elemento de la escena que contiene una coincidencia.
import type { EscenaDTO } from "../../shared/contratos-escena";

/** Identificador del elemento o la relación más pequeños cuyo rango contiene la coincidencia; null si no hay. */
export function elementoEnRango(escena: EscenaDTO | null | undefined, rango: { desde: number; hasta: number }): string | null {
  if (!escena) return null;
  let mejor: { id: string; largo: number } | null = null;
  for (const e of [...escena.elementos, ...escena.relaciones]) {
    const r = e.rango;
    if (!r || r.desde > rango.desde || r.hasta < rango.hasta) continue;
    const largo = r.hasta - r.desde;
    if (!mejor || largo < mejor.largo) mejor = { id: e.id, largo };
  }
  return mejor?.id ?? null;
}
