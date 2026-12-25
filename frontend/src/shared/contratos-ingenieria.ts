// Contratos de 014 (ingeniería inversa y avisos): se validan con Zod en la
// frontera, igual que los demás. Sin datos de conexión ni credenciales.
import { z } from "zod";

export const objetoArbolDTO = z.object({ id: z.string(), nombre: z.string() });
export const categoriaArbolDTO = z.object({ categoria: z.string(), estado: z.string(), objetos: z.array(objetoArbolDTO) });
export const esquemaArbolDTO = z.object({ esquema: z.string(), estado: z.string(), categorias: z.array(categoriaArbolDTO) });
export const arbolDTO = z.object({ motor: z.string(), esquemas: z.array(esquemaArbolDTO), noLeidas: z.array(z.string()) });

export const propuestaDTO = z.object({
  propuestaId: z.string(),
  objetos: z.array(z.string()),
  dependencias: z.array(z.string()),
  excluidos: z.array(z.string()),
  noLeidas: z.array(z.string()),
  recuento: z.record(z.string(), z.number()),
});

export const vistaDTO = z.object({ id: z.string(), tipo: z.string(), nombre: z.string().optional(), objetos: z.array(z.string()) });
export const resultadoImportacionDTO = z.object({ documento: z.object({ id: z.string(), nombre: z.string() }).passthrough(), vistas: z.array(vistaDTO) });

export const diferenciaDTO = z.object({
  id: z.string(),
  tipo: z.string(),
  objeto: z.string(),
  destino: z.string().optional(),
  elementoTipo: z.string(),
  padre: z.string().optional(),
  esquema: z.string().optional(),
  aspecto: z.string().optional(),
  antes: z.string().optional(),
  despues: z.string().optional(),
  confianza: z.number().optional(),
  ambigua: z.boolean().optional(),
  alternativas: z.array(z.string()).nullish(),
});
export const comparacionDTO = z.object({ diferencias: z.array(diferenciaDTO), noLeidas: z.array(z.string()), pendientes: z.array(z.string()) });
export const aplicacionDTO = z.object({ revision: z.number(), puntoPrevioId: z.string().optional(), afectadas: z.array(z.string()) });

export const proximaDTO = z.object({ instante: z.string(), local: z.string(), zonaLocal: z.string(), zonaConexion: z.string() });
export const programacionEstadoDTO = z.object({ pausada: z.boolean(), detenidaPorZona: z.boolean(), proximas: z.array(proximaDTO) });

export const avisoDTO = z.object({
  id: z.string(),
  proyectoId: z.string(),
  conexionId: z.string(),
  objeto: z.string(),
  elementoTipo: z.string(),
  tipo: z.string(),
  aspecto: z.string().optional(),
  antes: z.string().optional(),
  despues: z.string().optional(),
  importancia: z.enum(["alta", "media", "baja", "informativa"]),
  reglas: z.array(z.string()),
  predeterminada: z.boolean(),
  dependientes: z.number(),
  dependenciasDesconocidas: z.boolean(),
  primera: z.string(),
  ultima: z.string(),
  repeticiones: z.number(),
  estado: z.string(),
  resolucion: z.string().optional(),
  resueltoEn: z.string().optional(),
});
export const reglaDTO = z.object({
  id: z.string().optional(),
  proyectoId: z.string(),
  ambito: z.enum(["proyecto", "esquema", "tabla"]),
  objetivo: z.string().optional(),
  tipoCambio: z.string().optional(),
  importancia: z.enum(["alta", "media", "baja", "informativa"]),
  prioridad: z.number().optional(),
});
export const exclusionDTO = z.object({
  id: z.string(),
  proyectoId: z.string(),
  conexionId: z.string(),
  modo: z.enum(["plazo", "identica", "permanente"]),
  objeto: z.string(),
  tipoCambio: z.string(),
  hasta: z.string().optional(),
  motivo: z.string().optional(),
  creada: z.string(),
});
export const contadoresDTO = z.object({ proyectos: z.record(z.string(), z.object({ pendientes: z.number(), porImportancia: z.record(z.string(), z.number()) })) });
export const abrirComparacionDTO = z.object({ proyectoId: z.string(), avisoId: z.string() });
export const comprobacionEstadoDTO = z.object({ proyectoId: z.string(), conexionId: z.string(), estado: z.string(), origen: z.string().optional(), codigo: z.string().optional() });

export type Arbol = z.infer<typeof arbolDTO>;
export type Propuesta = z.infer<typeof propuestaDTO>;
export type ResultadoImportacion = z.infer<typeof resultadoImportacionDTO>;
export type Diferencia = z.infer<typeof diferenciaDTO>;
export type Comparacion = z.infer<typeof comparacionDTO>;
export type Aplicacion = z.infer<typeof aplicacionDTO>;
export type ProgramacionEstado = z.infer<typeof programacionEstadoDTO>;
export type Aviso = z.infer<typeof avisoDTO>;
export type Regla = z.infer<typeof reglaDTO>;
export type Exclusion = z.infer<typeof exclusionDTO>;
export type Contadores = z.infer<typeof contadoresDTO>;
export type AbrirComparacion = z.infer<typeof abrirComparacionDTO>;
export type ComprobacionEstado = z.infer<typeof comprobacionEstadoDTO>;
export type Importancia = Aviso["importancia"];
export type Proxima = z.infer<typeof proximaDTO>;

export interface PerfilImportacion {
  esquemas?: string[];
  exclusiones?: string[];
  sentido?: "" | "ascendente" | "descendente" | "ambas";
  profundidad?: number;
}
export interface ProgramacionEntrada {
  intervaloMinutos?: number;
  zona?: string;
  alAbrir?: boolean;
  produccion?: boolean;
}
export type ModoDescarte = "plazo" | "identica" | "permanente";

export const definicionesDTO = z.object({ conservadas: z.boolean(), cantidad: z.number() });
export type Definiciones = z.infer<typeof definicionesDTO>;
export const recordatorioDTO = z.object({ importancia: z.enum(["alta", "media", "baja", "informativa"]), horas: z.number() });
export type Recordatorio = z.infer<typeof recordatorioDTO>;

export const vistaBaseDTO = z.object({
  id: z.string(),
  esquema: z.string(),
  nombre: z.string(),
  materializada: z.boolean(),
  columnas: z.array(z.object({ id: z.string(), nombre: z.string(), tipo: z.string() })),
  dependeDe: z.array(z.string()),
});
export type VistaBaseDTO = z.infer<typeof vistaBaseDTO>;
export const grafoLinajeDTO = z.object({
  nodos: z.array(z.object({ id: z.string(), nivel: z.number() })),
  aristas: z.array(z.object({ origen: z.string(), destino: z.string(), transformacion: z.string() })),
});
export type GrafoLinaje = z.infer<typeof grafoLinajeDTO>;
export type SentidoLinaje = "ascendente" | "descendente" | "ambas";
