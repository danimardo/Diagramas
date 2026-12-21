// 005 · Interfaz del motor de dibujo (decisión provisional R-010 / D-005-2).
// El resto del lienzo solo conoce este contrato: cambiar @xyflow/svelte o konva
// por otra biblioteca consiste en escribir otro componente que cumpla
// `PropsMotor` y registrarlo en `motores.ts`; selección, inspector, estructura
// y barra del documento no cambian.
import type { Component } from "svelte";
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { Caja, Movimiento } from "./geometria";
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
}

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
  /** Sin animación de zoom, encuadre ni reorganización (PAR-018). */
  movimientoReducido: boolean;
  /** false con la escena obsoleta o sin permiso de escritura. */
  editable: boolean;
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
