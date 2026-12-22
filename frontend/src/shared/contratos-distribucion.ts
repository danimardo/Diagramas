// Contratos de 016 (distribución y mantenimiento): «Acerca de», diagnóstico,
// política de versión mínima y actualizador. Validan con Zod lo que llega de
// Go (VAL-001); los nombres coinciden con los DTO de services/.
import { z } from "zod";

const texto = (max: number) => z.string().max(max);

export const novedadDTO = z.strictObject({ version: texto(64), fecha: texto(32).optional(), texto: texto(20_000) });
export const licenciaTerceroDTO = z.strictObject({
  nombre: texto(256),
  version: texto(128),
  ecosistema: z.enum(["go", "npm"]),
  licencia: texto(256),
  texto: texto(256 * 1024).optional(),
});
export const acercaDeDTO = z.strictObject({
  producto: texto(64),
  version: texto(64),
  licencia: texto(64),
  novedades: z.array(novedadDTO).max(1000),
  licencias: z.array(licenciaTerceroDTO).max(5000),
});
export type AcercaDe = z.infer<typeof acercaDeDTO>;

export const NIVELES_REGISTRO = ["DEBUG", "INFO", "WARN", "ERROR"] as const;
export type NivelRegistro = (typeof NIVELES_REGISTRO)[number];
export const entradaRegistroDTO = z.strictObject({
  instante: texto(64),
  nivel: z.enum(NIVELES_REGISTRO),
  codigo: texto(48),
  campos: z.record(texto(32), texto(4096)),
});
export const registrosDTO = z.strictObject({ total: z.number().int().nonnegative(), entradas: z.array(entradaRegistroDTO).max(500) });
export type EntradaRegistro = z.infer<typeof entradaRegistroDTO>;
export type Registros = z.infer<typeof registrosDTO>;
export interface FiltroRegistros {
  niveles?: NivelRegistro[];
  codigo?: string;
  pagina?: number;
  tamano?: number;
}

export const paqueteDTO = z.strictObject({
  archivos: z.array(z.strictObject({ nombre: texto(64), contenido: texto(4 * 1024 * 1024) })).max(16),
  errores: z.number().int().nonnegative(),
});
export type Paquete = z.infer<typeof paqueteDTO>;

export const estadoPoliticaDTO = z.strictObject({
  modo: z.enum(["normal", "restringido"]),
  version: texto(64),
  minima: texto(64).optional(),
  emitida: texto(64).optional(),
  origen: texto(32).optional(),
  enCurso: z.number().int().nonnegative(),
  bloqueadas: z.array(z.strictObject({ operacion: texto(32), motivo: texto(64) })).max(64).nullable().transform((v) => v ?? []),
  avisos: z
    .array(z.strictObject({ tipo: z.enum(["seguridad", "incompatibilidad"]), texto: texto(500), versiones: texto(2048).optional() }))
    .max(16)
    .nullable()
    .transform((v) => v ?? []),
});
export type EstadoPolitica = z.infer<typeof estadoPoliticaDTO>;

export const ESTADOS_ACTUALIZACION = ["inactivo", "comprobando", "al-dia", "disponible", "descargando", "verificando", "lista", "instalando", "fallo"] as const;
export const estadoActualizacionDTO = z.strictObject({
  disponible: z.boolean(),
  versionInstalada: texto(64),
  estado: z.enum(ESTADOS_ACTUALIZACION),
  version: texto(64).optional(),
  notas: texto(20_000).optional(),
  escrito: z.number().nonnegative(),
  total: z.number().nonnegative(),
  intentos: z.number().int().nonnegative(),
  error: texto(64).optional(),
  bloqueos: z
    .array(z.strictObject({ tipo: z.enum(["trabajo", "proceso-cli", "sin-guardar", "conflicto", "proceso-escritorio"]), detalle: texto(256).optional() }))
    .max(64)
    .nullable()
    .transform((v) => v ?? []),
  canal: z.enum(["estable", "preliminar"]),
  automatica: z.boolean(),
});
export type EstadoActualizacion = z.infer<typeof estadoActualizacionDTO>;

/** Aviso de que se volvió a la versión anterior (T026); Go lo da una sola vez. */
export const avisoRestauracionDTO = z.strictObject({
  hay: z.boolean(),
  versionFallida: texto(64).optional(),
  versionRestaurada: texto(64).optional(),
});
export type AvisoRestauracion = z.infer<typeof avisoRestauracionDTO>;
