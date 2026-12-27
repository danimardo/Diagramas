// 004 · Esquemas zod de contracts/servicios.md (búsqueda, reglas y correcciones):
// validan en el adaptador lo que llega de Go. La validación de la consulta es
// solo el mensaje inmediato (VAL-001): decide Go, con RE2.
import { z } from "zod";

const rango = z.object({ desde: z.number().int().nonnegative(), hasta: z.number().int().nonnegative() });
const lista = <T extends z.ZodType>(e: T) => z.array(e).nullish().transform((v) => v ?? []);

export const MODOS_BUSQUEDA = ["texto", "definicion", "referencias"] as const;
export const AMBITOS_BUSQUEDA = ["documento", "abiertos", "proyecto"] as const;
export type ModoBusqueda = (typeof MODOS_BUSQUEDA)[number];
export type AmbitoBusqueda = (typeof AMBITOS_BUSQUEDA)[number];
export const MAX_TEXTO_BUSQUEDA = 1024;

export interface ConsultaBusquedaDTO {
  texto: string;
  modo: ModoBusqueda;
  ambito: AmbitoBusqueda;
  documentoId?: string | undefined;
  exacta?: boolean | undefined;
  mayusculas?: boolean | undefined;
  regex?: boolean | undefined;
  tipos?: string[] | undefined;
}

/** Códigos que comparten Zod y Go (tests/validation/casos-004.json). */
export type CodigoConsulta = "BUS-CONSULTA-NO-VALIDA" | "BUS-REGEX-NO-VALIDA" | "VAL-TOPE-SUPERADO";

/**
 * Mensaje inmediato de una consulta: devuelve el código que daría Go o null.
 * Las expresiones de JavaScript admiten cosas que RE2 rechaza (anticipaciones,
 * referencias hacia atrás): ahí Go decide y esta función puede aceptar.
 */
export function validarConsulta(c: ConsultaBusquedaDTO): CodigoConsulta | null {
  if (!(MODOS_BUSQUEDA as readonly string[]).includes(c.modo) || !(AMBITOS_BUSQUEDA as readonly string[]).includes(c.ambito)) return "BUS-CONSULTA-NO-VALIDA";
  if (c.texto === "") return "BUS-CONSULTA-NO-VALIDA";
  if ([...c.texto].length > MAX_TEXTO_BUSQUEDA) return "VAL-TOPE-SUPERADO";
  if (c.ambito === "documento" && !c.documentoId) return "BUS-CONSULTA-NO-VALIDA";
  if (c.regex) {
    try {
      new RegExp(c.texto, "u");
    } catch {
      return "BUS-REGEX-NO-VALIDA";
    }
  }
  return null;
}

export const coincidenciaDTO = z.object({ rango, contexto: z.string(), elementoId: z.string().optional() });
export const grupoBusquedaDTO = z.object({
  proyecto: z.string(),
  documentoId: z.string(),
  nombreProyecto: z.string(),
  nombreDocumento: z.string(),
  coincidencias: lista(coincidenciaDTO),
});
export const resultadoBusquedaDTO = z.object({
  operacionId: z.string(),
  terminada: z.boolean(),
  estado: z.enum(["completo", "parcial", "cancelado"]).optional(),
  grupos: lista(grupoBusquedaDTO),
});
export type ResultadoBusqueda = z.output<typeof resultadoBusquedaDTO>;
export type GrupoBusqueda = z.output<typeof grupoBusquedaDTO>;
export type Coincidencia = z.output<typeof coincidenciaDTO>;

export const operacionBusquedaDTO = z.object({ operacionId: z.string().min(1) });
export const busquedaProgresoEventoDTO = z.object({ operacionId: z.string(), encontrados: z.number().int().nonnegative() });
export type BusquedaProgresoEvento = z.infer<typeof busquedaProgresoEventoDTO>;

export const reglaCalidadDTO = z.object({
  lenguaje: z.string(),
  codigo: z.string(),
  gravedadPorDefecto: z.enum(["error", "advertencia", "recomendacion", "informacion"]),
  desactivable: z.boolean(),
  activa: z.boolean(),
});
export type ReglaCalidad = z.infer<typeof reglaCalidadDTO>;

export const correccionDTO = z.object({
  id: z.string(),
  diagnosticoCodigo: z.string(),
  documentoId: z.string(),
  revisionBase: z.number().int(),
  diferencias: lista(z.object({ desde: z.number().int(), hasta: z.number().int(), antes: z.string(), despues: z.string() })),
});
export type Correccion = z.output<typeof correccionDTO>;
export type Diferencia = Correccion["diferencias"][number];

export const revisionAplicadaDTO = z.object({ revision: z.number().int().nonnegative() });
