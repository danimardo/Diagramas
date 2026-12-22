// 006 · Esquemas zod de contracts/servicios.md (ModeloService): validan en el
// adaptador lo que llega de Go antes de que lo vea la interfaz.
import { z } from "zod";

const lista = <T extends z.ZodType>(e: T) => z.array(e).nullish().transform((v) => v ?? []);

export const TIPOS_RELACION = ["fisica", "logica", "sugerida"] as const;
export type TipoRelacionModelo = (typeof TIPOS_RELACION)[number];
export const DIRECCIONES = ["ascendente", "descendente", "ambas"] as const;
export type Direccion = (typeof DIRECCIONES)[number];
export const NIVELES_DETALLE = ["esquematico", "relaciones", "compacto", "completo", "detallado"] as const;
export type NivelDetalle = (typeof NIVELES_DETALLE)[number];

export const extremoDTO = z.object({ tabla: z.string(), columnas: lista(z.string()) });
export type ExtremoDTO = z.infer<typeof extremoDTO>;

export const sugerenciaDTO = z.object({
  id: z.string(),
  origen: extremoDTO,
  destino: extremoDTO,
  motivo: z.string(),
  estado: z.enum(["propuesta", "aceptada", "rechazada", "oculta"]),
});
export type SugerenciaDTO = z.infer<typeof sugerenciaDTO>;
export const sugerenciasDTO = lista(sugerenciaDTO);

export const relacionLogicaDTO = z.object({ id: z.string(), origen: extremoDTO, destino: extremoDTO });
export type RelacionLogicaDTO = z.infer<typeof relacionLogicaDTO>;
export const relacionesLogicasDTO = lista(relacionLogicaDTO);

export const exploracionPreviaDTO = z.object({
  tablas: lista(z.object({ id: z.string(), nivel: z.number().int() })),
  relaciones: lista(z.string()),
});
export type ExploracionPreviaDTO = z.infer<typeof exploracionPreviaDTO>;

export interface ExploracionParametros {
  origen: string;
  profundidad: number;
  direccion: Direccion;
  tipos: TipoRelacionModelo[];
  esquemas: string[];
}

export const exploracionVistaDTO = z.object({
  origen: z.string(),
  profundidad: z.number().int(),
  direccion: z.enum(DIRECCIONES),
  tipos: lista(z.enum(TIPOS_RELACION)),
  esquemas: lista(z.string()),
});

export const personalizacionDTO = z.object({
  nivel: z.string(),
  fijada: z.boolean().default(false),
  camposOcultos: lista(z.string()),
});
export type PersonalizacionDTO = z.infer<typeof personalizacionDTO>;

export const vistaGuardadaDTO = z.object({
  documentoId: z.string(),
  id: z.string().optional(),
  nombre: z.string(),
  modalidad: z.enum(["estatica", "dinamica"]),
  exploracion: exploracionVistaDTO,
  tablas: lista(z.string()),
  distribucion: z.record(z.string(), z.object({ x: z.number(), y: z.number() })).nullish().transform((v) => v ?? {}),
  personalizaciones: z.record(z.string(), personalizacionDTO).nullish().transform((v) => v ?? {}),
});
export type VistaGuardadaDTO = z.infer<typeof vistaGuardadaDTO>;

export const vistaIdDTO = z.object({ vistaId: z.string() });
export const vistaResumenDTO = z.object({
  id: z.string(),
  nombre: z.string(),
  modalidad: z.enum(["estatica", "dinamica"]),
  desactualizada: z.boolean(),
  tablas: lista(z.string()),
});
export type VistaResumenDTO = z.infer<typeof vistaResumenDTO>;
export const vistasResumenDTO = lista(vistaResumenDTO);

/** Vista guardada tal como la lista el explorador (002 T044). */
export const vistaNombreDTO = z.object({ id: z.string(), nombre: z.string(), modalidad: z.enum(["estatica", "dinamica"]) });
export type VistaNombreDTO = z.infer<typeof vistaNombreDTO>;
export const vistasNombreDTO = lista(vistaNombreDTO);

export const diferenciasVistaDTO = z.object({ altas: lista(z.string()), bajas: lista(z.string()) });
export type DiferenciasVistaDTO = z.infer<typeof diferenciasVistaDTO>;

/** Lo que se envía al guardar una vista. */
export interface VistaAGuardar {
  documentoId: string;
  revision: number;
  nombre: string;
  modalidad: "estatica" | "dinamica";
  exploracion: ExploracionParametros;
  tablas: string[];
  distribucion: Record<string, { x: number; y: number }>;
  personalizaciones: Record<string, { nivel: string; fijada: boolean; camposOcultos: string[] }>;
}

export const columnaDetalleDTO = z.object({
  id: z.string(),
  nombre: z.string(),
  tipo: z.string(),
  nulable: z.boolean(),
  pk: z.boolean(),
  unica: z.boolean(),
  incremento: z.boolean(),
  predeterminado: z.string().optional(),
  nota: z.string().optional(),
});
export const tablaDetalleDTO = z.object({
  id: z.string(),
  nota: z.string().optional(),
  columnas: lista(columnaDetalleDTO),
  indices: lista(z.object({ nombre: z.string(), columnas: lista(z.string()), unico: z.boolean(), pk: z.boolean() })),
});
export type TablaDetalleDTO = z.infer<typeof tablaDetalleDTO>;
export const tablasDetalleDTO = lista(tablaDetalleDTO);
