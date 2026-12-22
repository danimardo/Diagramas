// 005 · Modelo de la vista estructurada (RF-105): elementos y, bajo cada uno,
// sus relaciones con destino y cardinalidad como texto legible por un lector
// de pantalla: «cliente_id → clientes.id, muchos a uno».
// 008 (UI-SPEC) · Para BPMN la vista es un árbol anidado por `padre`:
// procesos › carriles › elementos › flujos, en orden de recorrido.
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

/** Nodo del árbol que pinta la vista: un elemento o una relación (flujo). */
export interface NodoArbol {
  id: string;
  clase: "elemento" | "relacion";
  /** Tipo del elemento o de la relación, tal como lo da la escena. */
  tipo: string;
  nombre: string;
  /** Solo en relaciones. */
  origen?: string;
  destino?: string;
  cardinalidad?: string | undefined;
  /** Hijos en el orden en que se muestran: primero los elementos anidados y después los flujos. */
  hijos: NodoArbol[];
  /** Cuántos de los hijos son elementos (el resto son relaciones). */
  nElementos: number;
}

/** Modo del árbol: lista plana de elementos con sus relaciones, o jerarquía por `padre`. */
export type ModoEstructura = "lista" | "jerarquia";

/** Lenguajes cuya escena tiene una jerarquía que la vista muestra anidada. */
const LENGUAJES_CON_JERARQUIA: ReadonlySet<string> = new Set(["bpmn"]);

export function modoDe(lenguaje: string | undefined): ModoEstructura {
  return lenguaje !== undefined && LENGUAJES_CON_JERARQUIA.has(lenguaje) ? "jerarquia" : "lista";
}

/** Árbol de la vista según el modo: la lista de siempre, o la jerarquía de la escena. */
export function construirArbol(escena: EscenaDTO, modo: ModoEstructura): NodoArbol[] {
  return modo === "jerarquia" ? construirJerarquia(escena) : construirLista(escena);
}

/** En DBML cada tabla contiene sus relaciones y después sus columnas, en el orden de la fuente (006 RF-055h). */
function construirLista(escena: EscenaDTO): NodoArbol[] {
  const columnas = new Map<string, NodoArbol[]>();
  for (const e of escena.elementos) {
    if (e.tipo !== "columna" || !e.padre) continue;
    const l = columnas.get(e.padre) ?? [];
    l.push({ id: e.id, clase: "elemento", tipo: e.tipo, nombre: e.etiqueta ?? e.id, hijos: [], nElementos: 0 });
    columnas.set(e.padre, l);
  }
  return construirEstructura(escena).map((e) => ({
    id: e.id,
    clase: "elemento" as const,
    tipo: e.tipo,
    nombre: e.etiqueta,
    nElementos: 0,
    hijos: [
      ...e.relaciones.map((r) => ({ id: r.id, clase: "relacion" as const, tipo: r.tipo, nombre: "", origen: r.origen, destino: r.destino, cardinalidad: r.cardinalidad, hijos: [], nElementos: 0 })),
      ...(columnas.get(e.id) ?? []),
    ],
  }));
}

/** Orden de recorrido: cada elemento recibe el lugar en que lo alcanza un recorrido en anchura por los flujos de secuencia, empezando por los que no tienen entrada. */
function ordenDeRecorrido(escena: EscenaDTO): Map<string, number> {
  const salientes = new Map<string, string[]>();
  const conEntrada = new Set<string>();
  for (const r of escena.relaciones) {
    if (r.tipo !== "flujo-secuencia") continue;
    const l = salientes.get(r.origen) ?? [];
    l.push(r.destino);
    salientes.set(r.origen, l);
    conEntrada.add(r.destino);
  }
  const orden = new Map<string, number>();
  const visitar = (inicio: string) => {
    const cola = [inicio];
    for (let k = 0; k < cola.length; k++) {
      const id = cola[k] as string;
      if (orden.has(id)) continue;
      orden.set(id, orden.size);
      for (const d of salientes.get(id) ?? []) if (!orden.has(d)) cola.push(d);
    }
  };
  for (const e of escena.elementos) if (!conEntrada.has(e.id) && salientes.has(e.id)) visitar(e.id);
  // Lo que queda (ciclos sin entrada) se recorre en el orden de la escena.
  for (const e of escena.elementos) if (salientes.has(e.id)) visitar(e.id);
  return orden;
}

function construirJerarquia(escena: EscenaDTO): NodoArbol[] {
  const posicion = new Map(escena.elementos.map((e, i) => [e.id, i]));
  const recorrido = ordenDeRecorrido(escena);
  const padres = new Map<string, string>();
  for (const e of escena.elementos) if (e.padre !== undefined) padres.set(e.id, e.padre);
  const nodos = new Map<string, NodoArbol>();
  for (const e of escena.elementos) nodos.set(e.id, { id: e.id, clase: "elemento", tipo: e.tipo, nombre: e.etiqueta ?? "", hijos: [], nElementos: 0 });
  const nombre = (id: string) => nodos.get(id)?.nombre || id;
  const raices: NodoArbol[] = [];
  for (const e of escena.elementos) {
    const n = nodos.get(e.id) as NodoArbol;
    const padre = e.padre !== undefined ? nodos.get(e.padre) : undefined;
    // Un padre que apunta a un descendiente propio (ciclo) deja el elemento en la raíz.
    if (padre && !esDescendiente(padres, padre.id, e.id)) padre.hijos.push(n);
    else raices.push(n);
  }
  const clave = (n: NodoArbol) => [recorrido.get(n.id) ?? Number.POSITIVE_INFINITY, posicion.get(n.id) ?? 0] as const;
  const comparar = (a: NodoArbol, b: NodoArbol) => {
    const [ra, pa] = clave(a);
    const [rb, pb] = clave(b);
    return ra === rb ? pa - pb : ra < rb ? -1 : 1;
  };
  for (const n of nodos.values()) {
    n.hijos.sort(comparar);
    n.nElementos = n.hijos.length;
  }
  for (const r of escena.relaciones) {
    const origen = nodos.get(r.origen);
    const flujo: NodoArbol = { id: r.id, clase: "relacion", tipo: r.tipo, nombre: "", origen: nombre(r.origen), destino: nombre(r.destino), cardinalidad: r.cardinalidad, hijos: [], nElementos: 0 };
    if (origen) origen.hijos.push(flujo);
    else raices.push(flujo);
  }
  return raices;
}

/** ¿`id` cuelga de `ancestro` siguiendo `padre`? Acotado para tolerar escenas con ciclos. */
function esDescendiente(padres: ReadonlyMap<string, string>, id: string, ancestro: string): boolean {
  let actual: string | undefined = id;
  for (let i = 0; actual !== undefined && i < 256; i++) {
    if (actual === ancestro) return true;
    actual = padres.get(actual);
  }
  return false;
}

/** Fila visible del árbol aplanado: lo que el lector de pantalla anuncia (nivel, posición y tamaño del grupo). */
export interface FilaArbol {
  nodo: NodoArbol;
  /** Nivel desde 1. */
  nivel: number;
  /** Posición entre sus hermanos, desde 1. */
  posicion: number;
  /** Número de hermanos. */
  hermanos: number;
  /** Identificador del padre o null en el primer nivel. */
  padre: string | null;
}

/** Aplana los nodos visibles: los hijos de un nodo cerrado no aparecen. */
export function aplanar(raices: readonly NodoArbol[], abierto: (n: NodoArbol, nivel: number) => boolean): FilaArbol[] {
  const filas: FilaArbol[] = [];
  const pila: { lista: readonly NodoArbol[]; i: number; nivel: number; padre: string | null }[] = [{ lista: raices, i: 0, nivel: 1, padre: null }];
  while (pila.length > 0) {
    const tope = pila[pila.length - 1] as (typeof pila)[number];
    if (tope.i >= tope.lista.length) {
      pila.pop();
      continue;
    }
    const nodo = tope.lista[tope.i] as NodoArbol;
    filas.push({ nodo, nivel: tope.nivel, posicion: tope.i + 1, hermanos: tope.lista.length, padre: tope.padre });
    tope.i++;
    if (nodo.hijos.length > 0 && abierto(nodo, tope.nivel)) pila.push({ lista: nodo.hijos, i: 0, nivel: tope.nivel + 1, padre: nodo.id });
  }
  return filas;
}

/** Identificador del padre de cada nodo del árbol, para abrir los antecesores de uno seleccionado. */
export function mapaDePadres(raices: readonly NodoArbol[]): Map<string, string | null> {
  const m = new Map<string, string | null>();
  const pila: [NodoArbol, string | null][] = raices.map((n) => [n, null]);
  while (pila.length > 0) {
    const [n, p] = pila.pop() as [NodoArbol, string | null];
    m.set(n.id, p);
    for (const h of n.hijos) pila.push([h, n.id]);
  }
  return m;
}
