// 005 · Esquemas zod de contracts/servicios.md (ComplementoService y
// DistribucionService): validan en el adaptador lo que llega de Go.
import { z } from "zod";

const lista = <T extends z.ZodType>(e: T) => z.array(e).nullish().transform((v) => v ?? []);
const mapa = z.record(z.string(), z.string()).nullish().transform((v) => v ?? {});

export const elementoVisualDTO = z.object({
  id: z.string(),
  x: z.number().optional(),
  y: z.number().optional(),
  ancho: z.number().optional(),
  alto: z.number().optional(),
  fijado: z.boolean().default(false),
  estilo: z.string().optional(),
  ajustes: mapa,
});
export type ElementoVisualDTO = z.infer<typeof elementoVisualDTO>;

export const condicionDTO = z.object({ campo: z.string(), nombre: z.string().optional(), valor: z.string() });
export const reglaDTO = z.object({ orden: z.number().int(), condicion: condicionDTO, estilo: z.string() });
export type ReglaDTO = z.infer<typeof reglaDTO>;
export const estiloDTO = z.object({ id: z.string(), nombre: z.string(), propiedades: mapa });
export type EstiloDTO = z.infer<typeof estiloDTO>;

export const complementoDTO = z.object({
  documentoId: z.string(),
  vistaId: z.string().optional(),
  revisionVisual: z.number().int(),
  elementos: lista(elementoVisualDTO),
  reglas: lista(reglaDTO),
  estilos: lista(estiloDTO),
});
export type ComplementoDTO = z.infer<typeof complementoDTO>;

export const reglaEstiloDTO = z.object({ campo: z.string(), nombre: z.string().optional(), valor: z.string(), estilo: z.string() });
export type ReglaEstiloDTO = z.infer<typeof reglaEstiloDTO>;
/** Estilos y reglas editables: los del proyecto o, sin proyecto, los del complemento (RF-043a). */
export const estilosDTO = z.object({
  ambito: z.enum(["proyecto", "documento"]),
  huella: z.string(),
  soloLectura: z.boolean(),
  estilos: lista(estiloDTO),
  reglas: lista(reglaEstiloDTO),
});
export type EstilosDTO = z.infer<typeof estilosDTO>;
export interface GuardarEstilosDTO {
  documentoId: string;
  huella: string;
  estilos: EstiloDTO[];
  reglas: ReglaEstiloDTO[];
}

export const revisionVisualDTO = z.object({ revisionVisual: z.number().int() });
export type RevisionVisualDTO = z.infer<typeof revisionVisualDTO>;

export const ORIGENES_ESTILO = ["vista", "manual", "regla", "estilo", "tipo", "tema"] as const;
export type OrigenEstilo = (typeof ORIGENES_ESTILO)[number];
export const valorResueltoDTO = z.object({
  propiedad: z.string(),
  valor: z.string(),
  origen: z.enum(ORIGENES_ESTILO),
  referencia: z.string().optional(),
});
export type ValorResueltoDTO = z.infer<typeof valorResueltoDTO>;
export const valoresResueltosDTO = lista(valorResueltoDTO);

export const resultadoDistribucionDTO = z.object({
  operacionId: z.string(),
  terminada: z.boolean(),
  estado: z.enum(["terminada", "cancelada", "fallida"]).optional(),
  codigo: z.string().optional(),
  posiciones: z.record(z.string(), z.object({ x: z.number(), y: z.number() })).nullish().transform((v) => v ?? {}),
  desplazamientoMedio: z.number(),
  cruces: z.number().int(),
  crucesAntes: z.number().int(),
});
export type ResultadoDistribucionDTO = z.infer<typeof resultadoDistribucionDTO>;

/** Un cambio del complemento; los campos que sobran para el tipo se omiten. */
export interface CambioVisualDTO {
  tipo:
    | "posicion"
    | "tamano"
    | "fijado"
    | "ajuste"
    | "quitar-ajuste"
    | "quitar-geometria"
    | "restablecer"
    | "asignar-estilo"
    | "definir-estilo"
    | "quitar-estilo"
    | "definir-regla"
    | "quitar-regla";
  elementoId?: string;
  x?: number;
  y?: number;
  ancho?: number;
  alto?: number;
  fijado?: boolean;
  propiedad?: string;
  valor?: string;
  estiloId?: string;
  estilo?: EstiloDTO;
  regla?: ReglaDTO;
  orden?: number;
}

export interface AplicarCambiosVisualesDTO {
  documentoId: string;
  vistaId?: string;
  revisionVisualBase: number;
  cambios: CambioVisualDTO[];
  grupo: string;
}

export interface SolicitudDistribucionDTO {
  documentoId: string;
  revision: number;
  vistaId?: string;
  modo: "automatica" | "inteligente";
  alcance: "todo" | "seleccion";
  seleccion?: string[];
  fijados?: string[];
}
