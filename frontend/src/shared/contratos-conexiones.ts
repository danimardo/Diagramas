// Contratos de 013 (conexiones): se validan con Zod en la frontera, como los
// demás. Ningún contrato contiene credenciales, cadenas de conexión ni datos:
// el secreto solo viaja en la entrada de `credenciales` y nunca vuelve.
import { z } from "zod";

export const MOTORES = ["postgres", "sqlserver", "mysql", "mariadb", "sqlite", "odbc"] as const;
export type Motor = (typeof MOTORES)[number];

const lista = <T extends z.ZodType>(x: T) =>
  z
    .array(x)
    .nullish()
    .transform((v) => v ?? []);

export const parametrosDTO = z.object({
  servidor: z.string().optional(),
  instancia: z.string().optional(),
  puerto: z.number().optional(),
  base: z.string().optional(),
  ruta: z.string().optional(),
  dsn: z.string().optional(),
  controlador: z.string().optional(),
  usuario: z.string().optional(),
  autenticacion: z.string().optional(),
  opciones: z.record(z.string(), z.string().optional()).nullish(),
});

export const conexionDTO = z.object({
  id: z.string().optional(),
  nombre: z.string(),
  ambito: z.string(),
  proyectoId: z.string().optional(),
  motor: z.string(),
  parametros: parametrosDTO,
  categoriaId: z.string(),
  carpeta: z.string().optional(),
  etiquetas: lista(z.string()),
  favorita: z.boolean().optional(),
  credencialRef: z.string().optional(),
  conectarS: z.number().optional(),
  catalogoS: z.number().optional(),
  confirmarSalida: z.string().optional(),
  reintentos: z.object({ activos: z.boolean(), esperasMin: lista(z.number()) }).nullish(),
});

export const guardadoDTO = z.object({ conexion: conexionDTO, autorizacionInvalidada: lista(z.string()) });

export const categoriaDTO = z.object({
  id: z.string().optional(),
  nombre: z.string(),
  color: z.string().optional(),
  icono: z.string().optional(),
  etiqueta: z.string(),
  avisoAlConectar: z.boolean().optional(),
  clase: z.string(),
});

export const infoServidorDTO = z.object({ motor: z.string(), version: z.string(), admitida: z.boolean() });

export const autorizacionDTO = z.object({
  proyectoId: z.string(),
  conexionId: z.string(),
  horarios: lista(z.string()),
  zona: z.string(),
  aceptadaEn: z.string(),
  suspendidaHasta: z.string().optional(),
  vigente: z.boolean(),
  motivo: z.string().optional(),
  proximas: lista(z.string()),
});

export const lecturaDTO = z.object({
  id: z.string(),
  conexionId: z.string(),
  proyectos: lista(z.string()),
  origen: z.string(),
  inicio: z.string(),
  fin: z.string(),
  resultado: z.string(),
  claseFallo: z.string().optional(),
  partesNoLeidas: lista(z.string()),
});

export const estadoEventoDTO = z.object({
  conexionId: z.string(),
  resultado: z.string(),
  claseFallo: z.string().optional(),
  suspendida: z.boolean().optional(),
  intento: z.number().optional(),
  intentos: z.number().optional(),
  proximo: z.string().optional(),
  enCurso: z.boolean().optional(),
});
export const comprobacionAhoraDTO = z.object({ comparada: z.boolean(), nuevos: z.number(), resueltos: z.number(), parcial: z.boolean() });
export const avisoEventoDTO = z.object({ conexionId: z.string(), proyectoId: z.string().optional(), codigo: z.string() });

export type Parametros = z.infer<typeof parametrosDTO>;
export type Conexion = z.infer<typeof conexionDTO>;
export type Guardado = z.infer<typeof guardadoDTO>;
export type Categoria = z.infer<typeof categoriaDTO>;
export type InfoServidor = z.infer<typeof infoServidorDTO>;
export type Autorizacion = z.infer<typeof autorizacionDTO>;
export type Lectura = z.infer<typeof lecturaDTO>;
export type EstadoEvento = z.infer<typeof estadoEventoDTO>;
export type ComprobacionAhora = z.infer<typeof comprobacionAhoraDTO>;
export type AvisoEvento = z.infer<typeof avisoEventoDTO>;
