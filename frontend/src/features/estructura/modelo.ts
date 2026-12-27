// 005 · Modelo de la vista estructurada (RF-105): elementos y, bajo cada uno,
// sus relaciones con destino y cardinalidad como texto legible por un lector
// de pantalla: «cliente_id → clientes.id, muchos a uno».
// 008 (UI-SPEC) · Para BPMN la vista es un árbol anidado por `padre`:
// procesos › carriles › elementos › flujos, en orden de recorrido.
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { CampoNodo } from "../lienzo/extensiones";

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
  clase: "elemento" | "relacion" | "seccion";
  /** Elemento que se selecciona con la fila, si no es su propio `id`. */
  ref?: string;
  /** 006 RF-105a · Fila de campo, color de tabla o encabezado, y lo que cuenta. */
  campo?: CampoNodo;
  color?: string | undefined;
  colorOscuro?: string | undefined;
  cuenta?: number;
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

// ---- DBML agrupado (005 RF-105a) ----

type Elemento = EscenaDTO["elementos"][number];

const porNombre = (a: NodoArbol, b: NodoArbol) => a.nombre.localeCompare(b.nombre, "es") || a.id.localeCompare(b.id);

/**
 * Tablas agrupadas por TableGroup o área, con sus campos y las relaciones que las
 * tocan; después, los demás elementos. Sin grupos ni áreas no hay encabezados.
 * El color y el área los decide Go: aquí solo se leen.
 */
export function construirDbml(escena: EscenaDTO): NodoArbol[] {
  const porId = new Map(escena.elementos.map((e) => [e.id, e]));
  const columnas = new Map<string, NodoArbol[]>();
  const columnasDe = (tabla: string) => columnas.get(tabla) ?? columnas.set(tabla, []).get(tabla)!;
  for (const e of escena.elementos) {
    if (e.tipo !== "columna" || !e.padre) continue;
    const nombre = e.etiqueta ?? e.id;
    const campo: CampoNodo = { id: e.id, nombre, familia: e.campo?.familia ?? "otro" };
    if (e.campo?.tipo) campo.tipo = e.campo.tipo;
    for (const m of ["nulable", "pk", "fk", "unico", "indice"] as const) if (e.campo?.[m]) campo[m] = true;
    columnasDe(e.padre).push({ id: e.id, clase: "elemento", tipo: e.tipo, nombre, campo, hijos: [], nElementos: 0 });
  }
  const tablaDe = (id: string) => {
    const e = porId.get(id);
    return e?.tipo === "columna" && e.padre ? porId.get(e.padre) : e;
  };
  const nombre = (id: string, propia: string) => {
    const e = porId.get(id);
    const t = tablaDe(id);
    if (!e || !t || e.id === t.id) return e?.etiqueta ?? id;
    return t.id === propia ? (e.etiqueta ?? id) : `${t.etiqueta ?? t.id}.${e.etiqueta ?? id}`;
  };
  const relaciones = new Map<string, NodoArbol[]>();
  const colgar = (tabla: string, r: EscenaDTO["relaciones"][number], id: string) => {
    const l = relaciones.get(tabla) ?? relaciones.set(tabla, []).get(tabla)!;
    // El destino se califica siempre; el origen, cuando es de otra tabla.
    l.push({ id, ref: r.id, clase: "relacion", tipo: r.tipo, nombre: "", origen: nombre(r.origen, tabla), destino: nombre(r.destino, ""), cardinalidad: r.cardinalidad, hijos: [], nElementos: 0 });
  };
  for (const r of escena.relaciones) {
    const [o, d] = [tablaDe(r.origen), tablaDe(r.destino)];
    if (o) colgar(o.id, r, r.id);
    if (d && d.id !== o?.id) colgar(d.id, r, `${r.id}@${d.id}`);
  }
  const nodo = (e: Elemento): NodoArbol => {
    const propias = relaciones.get(e.id) ?? [];
    return {
      id: e.id,
      clase: "elemento",
      tipo: e.tipo,
      nombre: e.etiqueta ?? e.id,
      color: e.color,
      colorOscuro: e.colorOscuro,
      cuenta: propias.length,
      nElementos: 0,
      hijos: [...(columnas.get(e.id) ?? []), ...propias],
    };
  };
  const seccion = (id: string, tipo: "grupo" | "area", titulo: string, color: string | undefined, oscuro: string | undefined, hijos: NodoArbol[]): NodoArbol => ({
    id,
    clase: "seccion",
    tipo,
    nombre: titulo,
    color,
    colorOscuro: oscuro,
    cuenta: hijos.length,
    nElementos: hijos.length,
    hijos,
  });

  const grupos = new Map<string, NodoArbol[]>();
  const areas = new Map<string, { color: string | undefined; oscuro: string | undefined; tablas: NodoArbol[] }>();
  const sueltas: NodoArbol[] = [];
  const otros: NodoArbol[] = [];
  for (const e of escena.elementos) {
    const padre = e.padre ? porId.get(e.padre) : undefined;
    if (e.tipo === "tabla") {
      if (padre?.tipo === "grupo") (grupos.get(padre.id) ?? grupos.set(padre.id, []).get(padre.id)!).push(nodo(e));
      else if (e.area) (areas.get(e.area) ?? areas.set(e.area, { color: e.areaColor, oscuro: e.areaColorOscuro, tablas: [] }).get(e.area)!).tablas.push(nodo(e));
      else sueltas.push(nodo(e));
    } else if (e.tipo !== "grupo" && !padre) {
      otros.push(nodo(e));
    }
  }
  const deGrupo = [...grupos].map(([id, tablas]) => {
    const g = porId.get(id)!;
    return seccion(id, "grupo", g.etiqueta ?? id, g.color, g.colorOscuro, tablas.sort(porNombre));
  });
  const deArea = [...areas].map(([a, x]) => seccion(`area:${a}`, "area", a, x.color, x.oscuro, x.tablas.sort(porNombre)));
  sueltas.sort(porNombre);
  const secciones = [...deGrupo.sort(porNombre), ...deArea.sort(porNombre)];
  // «Otras» cierra la lista; si no hay más secciones, sus tablas van sin encabezado.
  const tablas = secciones.length === 0 ? sueltas : [...secciones, ...(sueltas.length > 0 ? [seccion("area:", "area", "", "neutro", undefined, sueltas)] : [])];
  return [...tablas, ...otros.sort(porNombre)];
}

const normalizar = (s: string) => s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();

/**
 * Deja las tablas cuyo nombre o alguno de cuyos campos contiene el texto. Las que
 * coinciden solo por sus campos quedan marcadas para abrirse con ellos.
 */
export function filtrarDbml(raices: readonly NodoArbol[], texto: string): { nodos: NodoArbol[]; abrir: Set<string> } {
  const buscado = normalizar(texto.trim());
  const abrir = new Set<string>();
  const coincide = (n: NodoArbol) => normalizar(n.nombre).includes(buscado);
  const filtrar = (n: NodoArbol): NodoArbol | undefined => {
    if (n.clase === "seccion") {
      const hijos = n.hijos.map(filtrar).filter((x): x is NodoArbol => x !== undefined);
      if (hijos.length === 0) return undefined;
      abrir.add(n.id);
      return { ...n, hijos, cuenta: hijos.length };
    }
    if (coincide(n)) return n;
    const campos = n.hijos.filter((h) => h.campo && coincide(h));
    if (campos.length === 0) return undefined;
    abrir.add(n.id);
    return { ...n, hijos: campos };
  };
  return { nodos: raices.map(filtrar).filter((x): x is NodoArbol => x !== undefined), abrir };
}
