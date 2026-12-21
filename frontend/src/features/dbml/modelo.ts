// 006 · Escena de la vista ER: filtra la escena completa del modelo por las
// tablas de la vista de trabajo, añade las candidatas de una previsualización
// y dibuja las relaciones lógicas y sugeridas. Funciones puras: nunca tocan
// la fuente ni el complemento.
import type { EscenaDTO } from "../../shared/contratos-escena";

export type ElementoEscena = EscenaDTO["elementos"][number];

/** Relación que no está en la fuente: lógica (aceptada) o sugerida. */
export interface RelacionExtra {
  id: string;
  tipo: "logica" | "sugerida";
  origen: string;
  destino: string;
}

export interface OpcionesEscena {
  /** Tablas de la vista de trabajo; null es el modelo completo. */
  tablas: readonly string[] | null;
  previsualizadas: ReadonlySet<string>;
  extras: readonly RelacionExtra[];
  /** Posiciones guardadas en la vista, por tabla. */
  distribucion?: Readonly<Record<string, { x: number; y: number }>>;
  ocultarSugeridas?: boolean;
}

export const esTabla = (e: ElementoEscena) => e.tipo === "tabla";

export function idsTablas(escena: EscenaDTO): string[] {
  return escena.elementos.filter(esTabla).map((e) => e.id);
}

/** La tabla a la que pertenece un elemento (la propia tabla o la de su columna). */
function tablaDe(porId: ReadonlyMap<string, ElementoEscena>, id: string): string | undefined {
  const e = porId.get(id);
  if (!e) return undefined;
  if (esTabla(e)) return e.id;
  return e.padre && porId.get(e.padre) && esTabla(porId.get(e.padre)!) ? e.padre : undefined;
}

export function construirEscena(completa: EscenaDTO, o: OpcionesEscena): EscenaDTO {
   
  const porId = new Map(completa.elementos.map((e) => [e.id, e]));
  const todas = idsTablas(completa);
  const visibles = new Set(o.tablas === null ? todas : o.tablas.filter((t) => porId.has(t)));
  for (const p of o.previsualizadas) if (porId.has(p) && esTabla(porId.get(p)!)) visibles.add(p);
  const completo = o.tablas === null;

  const incluidos = new Set<string>();
  for (const e of completa.elementos) {
    if (esTabla(e)) {
      if (visibles.has(e.id)) incluidos.add(e.id);
    } else if (e.padre && incluidos.has(e.padre)) incluidos.add(e.id);
  }
  // Las columnas pueden aparecer antes que su tabla: segunda pasada.
  for (const e of completa.elementos) if (e.padre && visibles.has(e.padre) && esTabla(porId.get(e.padre) ?? e)) incluidos.add(e.id);

  const usadas = new Set<string>();
  for (const r of completa.relaciones) {
    if (r.tipo === "uso-enumeracion" && incluidos.has(r.origen)) usadas.add(r.destino);
  }
  for (const e of completa.elementos) {
    if (esTabla(e) || (e.padre && porId.get(e.padre) && esTabla(porId.get(e.padre)!))) continue;
    if (e.tipo === "grupo") {
      if (completo || completa.elementos.some((t) => t.padre === e.id && visibles.has(t.id))) incluidos.add(e.id);
    } else if (e.tipo === "enumeracion") {
      if (completo || usadas.has(e.id)) incluidos.add(e.id);
    } else if (!e.padre && completo) {
      incluidos.add(e.id);
    }
  }
  for (const e of completa.elementos) {
    const p = e.padre ? porId.get(e.padre) : undefined;
    if (p && p.tipo === "enumeracion" && incluidos.has(p.id)) incluidos.add(e.id);
  }

  const desplazos = new Map<string, { dx: number; dy: number }>();
  for (const [id, pos] of Object.entries(o.distribucion ?? {})) {
    const t = porId.get(id);
    if (t && visibles.has(id)) desplazos.set(id, { dx: pos.x - t.geometria.x, dy: pos.y - t.geometria.y });
  }
  const elementos = completa.elementos
    .filter((e) => incluidos.has(e.id))
    .map((e) => {
      const d = desplazos.get(e.id) ?? (e.padre ? desplazos.get(e.padre) : undefined);
      return d ? { ...e, geometria: { ...e.geometria, x: e.geometria.x + d.dx, y: e.geometria.y + d.dy } } : e;
    });

  const relaciones = completa.relaciones.filter((r) => incluidos.has(r.origen) && incluidos.has(r.destino));
  for (const x of o.extras) {
    if (x.tipo === "sugerida" && o.ocultarSugeridas) continue;
    if (!visibles.has(x.origen) || !visibles.has(x.destino)) continue;
    relaciones.push({ id: x.id, tipo: x.tipo, origen: x.origen, destino: x.destino, puntos: [] });
  }
   
  return { ...completa, elementos, relaciones };
}

/** Para cada tabla, las tablas con las que se relaciona (físicas, lógicas y sugeridas). */
export function relacionadasPorTabla(completa: EscenaDTO, extras: readonly RelacionExtra[]): Map<string, Set<string>> {
   
  const porId = new Map(completa.elementos.map((e) => [e.id, e]));
  const m = new Map<string, Set<string>>();
  const unir = (a: string | undefined, b: string | undefined) => {
    if (!a || !b || a === b) return;
    (m.get(a) ?? m.set(a, new Set()).get(a)!).add(b);
    (m.get(b) ?? m.set(b, new Set()).get(b)!).add(a);
  };
  for (const r of completa.relaciones) unir(tablaDe(porId, r.origen), tablaDe(porId, r.destino));
  for (const x of extras) unir(x.origen, x.destino);
   
  return m;
}

/** Las relacionadas con la tabla que no están en la vista, en orden. */
export function ausentes(tabla: string, visibles: ReadonlySet<string>, rel: ReadonlyMap<string, ReadonlySet<string>>): string[] {
  return [...(rel.get(tabla) ?? [])].filter((t) => !visibles.has(t)).sort();
}
