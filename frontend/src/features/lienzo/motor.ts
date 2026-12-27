// 005 · Interfaz del motor de dibujo (decisión provisional R-010 / D-005-2).
// El resto del lienzo solo conoce este contrato: cambiar @xyflow/svelte o konva
// por otra biblioteca consiste en escribir otro componente que cumpla
// `PropsMotor` y registrarlo en `motores.ts`; selección, inspector, estructura
// y barra del documento no cambian.
import type { Component } from "svelte";
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { Caja, Movimiento, Redimension } from "./geometria";
import type { Lenguaje } from "./extensiones";
import type { Seleccion } from "./seleccion.svelte";

export type ElementoEscena = EscenaDTO["elementos"][number];
export type RelacionEscena = EscenaDTO["relaciones"][number];

/** Propiedades visuales ya resueltas de un elemento (valores CSS o tokens). */
export interface EstiloElemento {
  relleno?: string;
  borde?: string;
  texto?: string;
  grosor?: number;
  /** Color que un ajuste manual o una regla ponen a la tabla: manda sobre el automático (006 RF-054e). */
  acento?: string;
  /** Relleno puesto a mano o por una regla: también tiñe la cabecera. */
  rellenoPropio?: string;
  /** 005 RF-154a · Color que se lee sobre un fondo propio sin color de texto. */
  tinta?: string;
}

/** Adornos de un nodo que añade una funcionalidad (006: nivel de detalle, previsualización, indicador). */
export interface DecoracionNodo {
  /** Nivel de detalle fijo; sin él manda el zoom. */
  nivel?: string;
  /** Candado visible: el nivel no cambia con el zoom. */
  nivelFijado?: boolean;
  /** Candidato de una exploración: se dibuja atenuado, con borde discontinuo y la etiqueta «Previsualización». */
  previsualizacion?: boolean;
  /** Lo que el lenguaje quiera pasar a `describir`. */
  extra?: unknown;
  /** Contorno de la cadena de linaje (014 RF-057b). */
  resaltado?: boolean;
  /** Contador interactivo, por ejemplo «+2 relacionadas». */
  indicador?: { texto: string; nombre: string; alActivar: () => void };
}

export interface Decoraciones {
  nodos: ReadonlyMap<string, DecoracionNodo>;
}

/**
 * RF-136 · Qué hace arrastrar con el botón izquierdo: con la mano inteligente el
 * fondo desplaza y los elementos se mueven; con «recuadro» el fondo selecciona;
 * con la mano pura (Espacio) todo desplaza, sin mover ni seleccionar.
 */
export type Arrastre = "inteligente" | "recuadro" | "mano";

export interface PropsMotor {
  lenguaje: Lenguaje | undefined;
  escena: EscenaDTO;
  /** Posición y tamaño efectivos: la escena con el complemento encima. */
  cajas: ReadonlyMap<string, Caja>;
  fijados: ReadonlySet<string>;
  estilos: ReadonlyMap<string, EstiloElemento>;
  seleccion: Seleccion;
  /** Paso de la cuadrícula magnética, o null si está desactivada. */
  cuadricula: number | null;
  minimapa: boolean;
  arrastre: Arrastre;
  /** RF-137 · Cada valor nuevo pide mostrar todo el diagrama. */
  ajuste: number;
  /** Sin animación de zoom, encuadre ni reorganización (PAR-018). */
  movimientoReducido: boolean;
  /** false con la escena obsoleta o sin permiso de escritura. */
  editable: boolean;
  decoraciones?: Decoraciones | undefined;
  /** 010 RF-116 · La matriz del lenguaje admite redimensionar (con `editable`). */
  redimensionable: boolean;
  onRedimensionar: (cambios: Redimension[]) => void;
  /** El motor avisa al terminar de mover elementos (ya ajustados a la cuadrícula). */
  onMover: (movimientos: Movimiento[]) => void;
}

export interface MotorDibujo {
  id: string;
  /** Componente Svelte que dibuja la escena. */
  componente: Component<PropsMotor>;
  /** El motor admite mover elementos (las secuencias, no). */
  admiteMover: boolean;
}

/**
 * 017 · Nivel de detalle que el motor de grafos calcula una sola vez por cambio
 * de zoom y comparte con todos los nodos por contexto: si cada nodo leyera el
 * zoom, cada paso de rueda recorrería todos los nodos del modelo.
 */
export const CONTEXTO_NIVEL = Symbol("diagramas:nivel-por-zoom");
export interface NivelCompartido {
  readonly valor: string;
}
