// 010 · Contratos de la edición bidireccional y del historial compartido
// (specs/010-edicion-bidireccional/contracts/servicios.md). Zod valida lo que
// llega de Go; Go sigue siendo la autoridad.
import { z } from "zod";
import { capacidadDTO, capacidadesDTO } from "./contratos-mermaid";
import { puntoDTO, revisionDTO } from "./contratos-espacio";

export { capacidadDTO, capacidadesDTO, puntoDTO, revisionDTO };
export type { PuntoDTO, RevisionDTO } from "./contratos-espacio";

export const puntosDTO = puntoDTO.array().nullable().transform((v) => v ?? []);
export type { CapacidadDTO } from "./contratos-mermaid";

const id = z.string().max(256);

/** Paso del historial compartido (UI-SCR-020). */
export const entradaHistorialDTO = z.strictObject({
  puntoId: id.optional(),
  grupo: z.string().max(256),
  origen: z.string().max(32),
  ambito: z.string().max(32),
  descripcion: z.string().max(512).optional(),
  instante: z.string().max(64).optional(),
  actual: z.boolean(),
  deshecha: z.boolean(),
  disponible: z.boolean(),
});
export type EntradaHistorialDTO = z.infer<typeof entradaHistorialDTO>;
export const entradasHistorialDTO = z.array(entradaHistorialDTO).nullable().transform((v) => v ?? []);

/**
 * Texto de un punto o de un paso. En un paso, `clase` y `creado` llegan
 * vacíos, por eso este esquema no restringe la clase como el de 002.
 */
export const previsualizacionEntradaDTO = z.object({
  punto: z.object({ id, documentoId: id, clase: z.string(), creado: z.string(), etiqueta: z.string().optional(), tamano: z.number().int().nonnegative() }),
  texto: z.string(),
});
export type PrevisualizacionEntradaDTO = z.infer<typeof previsualizacionEntradaDTO>;

const rango = z.object({ desde: z.number().int(), hasta: z.number().int() });

export const ocurrenciaDTO = z.object({
  documentoId: id,
  rango,
  clase: z.enum(["inequivoca", "ambigua", "texto-libre"]),
  seleccionada: z.boolean(),
  motivo: z.string().optional(),
  contexto: z.string(),
});
export type OcurrenciaDTO = z.infer<typeof ocurrenciaDTO>;

export const cambiosPropuestosDTO = z.object({
  documentoId: id,
  revisionBase: z.number().int(),
  regeneracion: z.boolean(),
  diferencias: z.array(z.object({ desde: z.number().int(), hasta: z.number().int(), antes: z.string(), despues: z.string() })).nullable().transform((v) => v ?? []),
});
export type CambiosPropuestosDTO = z.infer<typeof cambiosPropuestosDTO>;

export const grupoCambiosDTO = z.object({
  id,
  documentos: z.array(id).nullable().transform((v) => v ?? []),
  estado: z.string(),
  motivo: z.string().optional(),
});
export type GrupoCambiosDTO = z.infer<typeof grupoCambiosDTO>;

export const propuestaEdicionDTO = z.object({
  id,
  operacion: z.string(),
  documentos: z.array(cambiosPropuestosDTO).nullable().transform((v) => v ?? []),
  ocurrencias: z.array(ocurrenciaDTO).nullable().transform((v) => v ?? []),
  grupos: z.array(grupoCambiosDTO).nullable().transform((v) => v ?? []),
  noLeidos: z.array(z.object({ documentoId: id, motivo: z.string() })).nullable().transform((v) => v ?? []),
  soloComplemento: z.boolean(),
  /** Elementos cuya geometría la fuente no puede guardar (010 T023). */
  sinForma: z.array(z.string()).nullish().transform((v) => v ?? []),
  requiereRevision: z.boolean(),
  /** Otras tablas que el cambio modifica (RF-055f de 006): aplicar exige confirmarlas. */
  tablasAfectadas: z.array(z.string()).nullable().transform((v) => v ?? []),
  /** Expresiones que siguen usando el nombre anterior de una columna (RF-055i de 006): aplicar exige confirmarlas. */
  expresionesAfectadas: z.array(z.object({ origen: z.string(), expresion: z.string() })).nullable().transform((v) => v ?? []),
});
export type PropuestaEdicionDTO = z.infer<typeof propuestaEdicionDTO>;

export const aplicacionDTO = z.object({
  revisiones: z.record(z.string(), z.number()).nullable().transform((v) => v ?? {}),
  operacionId: z.string().optional(),
  grupos: z.array(z.object({ grupoId: id, estado: z.string(), motivo: z.string().optional(), codigo: z.string().optional() })).nullable().transform((v) => v ?? []),
});
export type AplicacionDTO = z.infer<typeof aplicacionDTO>;

export interface OperacionGraficaEntrada {
  tipo: string;
  documentoId: string;
  revision: number;
  elementoId?: string;
  parametros?: Record<string, string>;
  /** Mueve o redimensiona varios elementos a la vez (010 T023). */
  geometrias?: GeometriaEntrada[];
}
export interface GeometriaEntrada {
  elementoId: string;
  x: number;
  y: number;
  ancho: number;
  alto: number;
}
export interface RenombrarEntrada {
  documentoId: string;
  elementoId: string;
  nombre: string;
  ambito: "documento" | "proyecto";
}
export interface SeleccionAplicar {
  ocurrencias?: number[];
  grupos?: string[];
  confirmarAfectadas?: boolean;
}
