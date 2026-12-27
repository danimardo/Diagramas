// 005 · Puntos de extensión del lienzo para 006 a 010 y 017. Son pequeños y
// no implementan ninguna funcionalidad:
//
//  - Tipos de nodo por lenguaje (006 tablas, 007 participantes, 008 carriles
//    y tareas, 009 formas de Mermaid): cómo se describe y se dimensiona un
//    elemento de la escena.
//  - Niveles de detalle por zoom (RF-054 de 006, RNF-072 de 017).
//  - Selección: ver `seleccion.svelte.ts` (`Seleccion.suscribir`), que 009 y
//    010 usan para convertir la selección en operaciones de edición.
import type { FamiliaCampo } from "../../shared/contratos-escena";
import type { NombreIcono } from "../../design-system/icons/catalog";
import type { ElementoEscena } from "./motor";

export type Lenguaje = "dbml" | "mermaid" | "secuencias" | "bpmn";

/** Lo que el motor de dibujo muestra de un nodo. */
export interface Descripcion {
  titulo: string;
  subtitulo?: string;
  /** Líneas de detalle (por ejemplo, los campos de una tabla). */
  lineas?: readonly string[];
  /** Elemento de cada línea, en el mismo orden, si la línea se puede seleccionar (006 RF-055h). */
  ids?: readonly string[];
  /** Se dibuja como tarjeta de tabla: cabecera de color y una fila por campo (006 RF-054b). */
  tarjeta?: boolean;
  /** Icono de la cabecera de una tarjeta (006 RF-054g). */
  icono?: NombreIcono;
  campos?: readonly CampoNodo[];
}

/** Fila de una tarjeta. Sin `tipo` no se habla de nulos. */
export interface CampoNodo {
  id: string;
  nombre: string;
  familia: FamiliaCampo;
  /** La fila no lleva icono de familia (un valor de enumeración: lo lleva la cabecera). */
  sinIcono?: boolean;
  /** `false`: la fila no se puede seleccionar. */
  elegible?: boolean;
  tipo?: string;
  nulable?: boolean;
  pk?: boolean;
  fk?: boolean;
  unico?: boolean;
  indice?: boolean;
  /** Valor predeterminado, autoincremento y comentario (nivel detallado). */
  extra?: string;
  /** 009 RF-115b · Visibilidad UML y modificadores de un miembro. */
  visibilidad?: string;
  estatico?: boolean;
  abstracto?: boolean;
  /** El lenguaje no habla de nulos (Mermaid). */
  sinNulos?: boolean;
}

export type FormaNodo =
  | "rectangulo" | "redondeada" | "circulo" | "rombo"
  // 009 RF-115a a c · Las que Go pone en el elemento.
  | "estadio" | "cilindro" | "doble-circulo" | "hexagono" | "paralelogramo" | "paralelogramo-inv" | "trapecio" | "trapecio-inv" | "bandera" | "subrutina"
  | "zona" | "region" | "tarjeta" | "fila" | "inicio" | "fin" | "barra" | "nota";

export interface TipoNodo {
  /** Valor de `Elemento.tipo` de la escena. */
  tipo: string;
  /** Un contenedor se dibuja detrás de sus hijos (carriles de 008). */
  contenedor?: boolean;
  /** Contorno del nodo (008): el tipo se distingue por la forma y no solo por el color. */
  forma?: FormaNodo;
  /** Tamaño si la escena no lo trae. */
  ancho?: number;
  alto?: number;
  /**
   * `hijos`: elementos de la escena cuyo padre es este y que se dibujan dentro (por ejemplo, las columnas de una tabla).
   * `contexto.nivel` es el nivel de detalle efectivo del nodo y `contexto.extra` lo que el lenguaje adjunte (006: el detalle de la tabla).
   */
  describir?(el: ElementoEscena, hijos: readonly ElementoEscena[], contexto?: ContextoDescripcion): Descripcion;
}

/** Lo que el motor sabe del nodo al describirlo. */
export interface ContextoDescripcion {
  nivel: string;
  extra?: unknown;
}

const GENERICO: TipoNodo = { tipo: "*", ancho: 160, alto: 72 };

const tipos = new Map<string, TipoNodo>();
const clave = (l: Lenguaje | "*", tipo: string) => `${l}/${tipo}`;

/** Registra (o sustituye) el tipo de nodo de un lenguaje. Devuelve cómo retirarlo. */
export function registrarTipoNodo(lenguaje: Lenguaje | "*", def: TipoNodo): () => void {
  const k = clave(lenguaje, def.tipo);
  tipos.set(k, def);
  return () => {
    if (tipos.get(k) === def) tipos.delete(k);
  };
}

export function tipoNodo(lenguaje: Lenguaje | undefined, tipo: string): TipoNodo {
  return (lenguaje && tipos.get(clave(lenguaje, tipo))) || tipos.get(clave("*", tipo)) || GENERICO;
}

export function describir(lenguaje: Lenguaje | undefined, el: ElementoEscena, hijos: readonly ElementoEscena[] = [], contexto?: ContextoDescripcion): Descripcion {
  const personalizada = tipoNodo(lenguaje, el.tipo).describir?.(el, hijos, contexto);
  if (personalizada) return personalizada;
  if (el.forma === "tarjeta") return describirTarjeta(el, hijos, contexto);
  // Sin descripción propia, las líneas solo se ven con el detalle completo o superior.
  const detallado = !contexto || contexto.nivel === "completo" || contexto.nivel === "detallado";
  const lineas = detallado ? hijos.map((h) => h.etiqueta ?? h.id) : [];
  return lineas.length > 0 ? { titulo: el.etiqueta ?? el.id, lineas } : { titulo: el.etiqueta ?? el.id };
}

/** 009 RF-115b · Clase o entidad: la tarjeta de las tablas con una fila por miembro. */
function describirTarjeta(el: ElementoEscena, hijos: readonly ElementoEscena[], contexto?: ContextoDescripcion): Descripcion {
  const campos = hijos.flatMap((h): CampoNodo[] => {
    if (!h.campo) return [];
    const c = h.campo;
    return [{
      id: h.id, nombre: h.etiqueta ?? h.id, familia: c.familia, sinNulos: true,
      ...(c.tipo ? { tipo: c.tipo } : {}),
      ...(c.pk ? { pk: true } : {}), ...(c.fk ? { fk: true } : {}), ...(c.unico ? { unico: true } : {}),
      ...(c.visibilidad ? { visibilidad: c.visibilidad } : {}),
      ...(c.estatico ? { estatico: true } : {}), ...(c.abstracto ? { abstracto: true } : {}),
      ...(c.extra ? { extra: c.extra } : {}),
    }];
  });
  return {
    titulo: el.etiqueta ?? el.id, tarjeta: true,
    ...(el.estereotipo ? { subtitulo: el.estereotipo } : {}),
    campos: contexto?.nivel === "esquematico" ? [] : campos,
  };
}

/** Las zonas (009 RF-115a y c) son contenedores, como los que registre cada lenguaje. */
export function esContenedor(lenguaje: Lenguaje | undefined, el: ElementoEscena): boolean {
  // 008 RF-113d · Un subproceso plegado es una actividad más.
  if (el.marcador === "plegado") return false;
  return el.forma === "zona" || el.forma === "region" || Boolean(tipoNodo(lenguaje, el.tipo).contenedor);
}

/** Un elemento con padre se dibuja dentro de este salvo que el padre sea un contenedor. */
export function seDibujaDentro(lenguaje: Lenguaje | undefined, padre: ElementoEscena | undefined): boolean {
  return Boolean(padre) && !esContenedor(lenguaje, padre!);
}

// ---- Niveles de detalle ----

/** De menos a más detalle. 006 puede ampliar la lista con los cinco de RF-054. */
export type NivelDetalle = string;

export interface Niveles {
  /** Del menos al más detallado; `desde` es el zoom mínimo en el que se aplica. */
  niveles: ReadonlyArray<{ nivel: NivelDetalle; desde: number }>;
}

export const NIVELES_POR_OMISION: Niveles = {
  niveles: [
    { nivel: "esquematico", desde: 0 },
    { nivel: "resumen", desde: 0.3 },
    { nivel: "completo", desde: 0.6 },
  ],
};

const nivelesDe = new Map<Lenguaje, Niveles>();

export function registrarNiveles(lenguaje: Lenguaje, n: Niveles): () => void {
  nivelesDe.set(lenguaje, n);
  return () => {
    if (nivelesDe.get(lenguaje) === n) nivelesDe.delete(lenguaje);
  };
}

/** El nivel de detalle que corresponde al zoom. */
export function nivelPorZoom(lenguaje: Lenguaje | undefined, zoom: number): NivelDetalle {
  const { niveles } = (lenguaje && nivelesDe.get(lenguaje)) || NIVELES_POR_OMISION;
  let elegido = niveles[0]?.nivel ?? "completo";
  for (const n of niveles) if (zoom >= n.desde) elegido = n.nivel;
  return elegido;
}

// ---- Trazo de las relaciones (RF-055 de 006) ----

/** Cómo se dibuja una relación sin depender del color. */
export type Trazo = "continuo" | "discontinuo" | "punteado" | "raya-punto";

const trazosDe = new Map<Lenguaje, Readonly<Record<string, Trazo>>>();

/** Asocia el `tipo` de las relaciones de la escena con un trazo. */
export function registrarTrazos(lenguaje: Lenguaje, trazos: Readonly<Record<string, Trazo>>): () => void {
  trazosDe.set(lenguaje, trazos);
  return () => {
    if (trazosDe.get(lenguaje) === trazos) trazosDe.delete(lenguaje);
  };
}

export function trazoDe(lenguaje: Lenguaje | undefined, tipo: string): Trazo {
  return (lenguaje && trazosDe.get(lenguaje)?.[tipo]) || "continuo";
}

/** Valor de `stroke-dasharray` de un trazo (cadena vacía: continuo). */
export function dasharray(t: Trazo): string {
  return t === "discontinuo" ? "10 6" : t === "punteado" ? "2 5" : t === "raya-punto" ? "12 4 2 4" : "";
}
