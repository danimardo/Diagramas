// 005 · Modelo de la vista estructurada (RF-105): elementos y, bajo cada uno,
// sus relaciones con destino y cardinalidad como texto legible por un lector
// de pantalla: «cliente_id → clientes.id, muchos a uno».
import type { EscenaDTO } from "../../shared/contratos-escena";

export type Cardinalidad = "N:1" | "1:1" | "N:M" | "1:N" | string;

export const CLAVE_CARDINALIDAD: Record<string, "estructura.card.muchosAUno" | "estructura.card.unoAUno" | "estructura.card.muchosAMuchos" | "estructura.card.unoAMuchos"> = {
  "N:1": "estructura.card.muchosAUno",
  "1:1": "estructura.card.unoAUno",
  "N:M": "estructura.card.muchosAMuchos",
  "1:N": "estructura.card.unoAMuchos",
};

export interface RelacionEstructura {
  id: string;
  origen: string;
  destino: string;
  cardinalidad: string | undefined;
  tipo: string;
}

export interface ElementoEstructura {
  id: string;
  etiqueta: string;
  tipo: string;
  relaciones: RelacionEstructura[];
}

/** Elementos de primer nivel (sin padre) con las relaciones cuyo origen está en ellos o en sus hijos. */
export function construirEstructura(escena: EscenaDTO): ElementoEstructura[] {
  const porId = new Map(escena.elementos.map((e) => [e.id, e]));
  const nombre = (id: string) => porId.get(id)?.etiqueta ?? id;
  const raiz = (id: string): string => {
    let e = porId.get(id);
    for (let i = 0; e?.padre && i < 16; i++) e = porId.get(e.padre) ?? e;
    return e?.id ?? id;
  };
  const rel = new Map<string, RelacionEstructura[]>();
  for (const r of escena.relaciones) {
    const k = raiz(r.origen);
    const l = rel.get(k) ?? [];
    l.push({ id: r.id, origen: nombre(r.origen), destino: nombre(r.destino), cardinalidad: r.cardinalidad, tipo: r.tipo });
    rel.set(k, l);
  }
  return escena.elementos
    .filter((e) => !e.padre || !porId.has(e.padre))
    .map((e) => ({ id: e.id, etiqueta: e.etiqueta ?? e.id, tipo: e.tipo, relaciones: rel.get(e.id) ?? [] }))
    .sort((a, b) => a.etiqueta.localeCompare(b.etiqueta, "es") || a.id.localeCompare(b.id));
}
