// 003 · Esquemas zod de contracts/escena.md: validan en el adaptador lo que
// llega de Go antes de que lo vea la interfaz.
import { z } from "zod";

const rango = z.object({ desde: z.number().int().nonnegative(), hasta: z.number().int().nonnegative() });
const rect = z.object({ x: z.number(), y: z.number(), ancho: z.number(), alto: z.number() });
const lista = <T extends z.ZodType>(e: T) => z.array(e).nullish().transform((v) => v ?? []);

/** 006 RF-054c · Familias de tipo que clasifica Go. */
export const FAMILIAS_CAMPO = ["numero", "texto", "fecha", "logico", "enumeracion", "json", "binario", "identificador", "otro"] as const;
export type FamiliaCampo = (typeof FAMILIAS_CAMPO)[number];

const campo = z.object({
  tipo: z.string().optional(), familia: z.enum(FAMILIAS_CAMPO),
  nulable: z.boolean().optional(), pk: z.boolean().optional(), fk: z.boolean().optional(), unico: z.boolean().optional(), indice: z.boolean().optional(),
});
export type CampoEscena = z.infer<typeof campo>;

export const diagnosticoDTO = z.object({
  codigo: z.string().min(1),
  gravedad: z.enum(["error", "advertencia", "recomendacion", "informacion"]),
  clase: z.enum(["sintaxis", "semantica"]),
  rango: rango.optional(),
  parametros: z.record(z.string(), z.string()).optional(),
  documentoId: z.string(),
});
export type DiagnosticoDTO = z.infer<typeof diagnosticoDTO>;

export const escenaDTO = z.object({
  documentoId: z.string(),
  revision: z.number().int(),
  estado: z.enum(["vigente", "obsoleta"]),
  motor: z.object({ nombre: z.string(), version: z.string() }),
  elementos: lista(z.object({
    id: z.string(), tipo: z.string(), geometria: rect,
    estilo: z.string().optional(), etiqueta: z.string().optional(), rango: rango.optional(), padre: z.string().optional(),
    color: z.string().optional(), colorOscuro: z.string().optional(),
    area: z.string().optional(), areaColor: z.string().optional(), areaColorOscuro: z.string().optional(),
    campo: campo.nullish(),
  })),
  relaciones: lista(z.object({
    id: z.string(), tipo: z.string(), origen: z.string(), destino: z.string(),
    puntos: lista(z.object({ x: z.number(), y: z.number() })),
    estilo: z.string().optional(), cardinalidad: z.string().optional(), rango: rango.optional(),
  })),
  limites: rect,
});
export type EscenaDTO = z.infer<typeof escenaDTO>;

export const resultadoEscenaDTO = z.object({
  operacionId: z.string(),
  terminada: z.boolean(),
  estado: z.enum(["terminada", "cancelada", "fallida"]).optional(),
  escena: escenaDTO.nullish(),
  diagnosticos: lista(diagnosticoDTO),
});
export type ResultadoEscenaDTO = z.input<typeof resultadoEscenaDTO>;
export type ResultadoEscena = z.output<typeof resultadoEscenaDTO>;

export const operacionDTO = z.object({ operacionId: z.string().min(1) });

export const escenaListaEventoDTO = z.object({ documentoId: z.string(), revision: z.number().int(), operacionId: z.string() });
export type EscenaListaEvento = z.infer<typeof escenaListaEventoDTO>;

export interface OpcionesEscenaDTO {
  tema?: string;
  detalle?: "completo" | "resumen";
  vistaGuardadaId?: string;
}

/** Sin fuente: Go toma el texto de la revisión indicada (contracts/escena.md). */
export interface SolicitudEscenaDTO {
  documentoId: string;
  revision: number;
  lenguaje: "dbml" | "secuencias" | "bpmn" | "mermaid";
  opciones: OpcionesEscenaDTO;
}
