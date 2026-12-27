// 011 · Esquemas zod de contracts/servicios.md (ExportacionService e
// ImportacionService): validan en el adaptador lo que llega de Go.
import { z } from "zod";

const lista = <T extends z.ZodType>(e: T) => z.array(e).nullish().transform((v) => v ?? []);
const parametros = z.record(z.string(), z.string()).nullish().transform((v) => v ?? undefined);

export const incidenciaDTO = z.object({ codigo: z.string().min(1), linea: z.number().int().optional(), parametros });
export type IncidenciaDTO = z.infer<typeof incidenciaDTO>;

export const entradaPlanDTO = z.object({
  documento: z.string(),
  nombre: z.string(),
  formato: z.string(),
  destino: z.string(),
  paginas: z.number().int().nonnegative(),
  existe: z.boolean(),
  error: z.string().optional(),
  anchoPx: z.number().int().nonnegative(),
  altoPx: z.number().int().nonnegative(),
});
export type EntradaPlanDTO = z.infer<typeof entradaPlanDTO>;

export const planExportacionDTO = z.object({
  planId: z.string().min(1),
  entradas: lista(entradaPlanDTO),
  avisos: lista(incidenciaDTO),
  incompletos: lista(z.string()),
  caduca: z.string(),
});
export type PlanExportacionDTO = z.infer<typeof planExportacionDTO>;

export const dimensionesImagenDTO = z.object({ ancho: z.number().int().positive(), alto: z.number().int().positive(), memoriaMb: z.number().int().nonnegative(), avisos: lista(incidenciaDTO) });
export type DimensionesImagenDTO = z.infer<typeof dimensionesImagenDTO>;

export const ESTADOS_RESULTADO = ["completo", "omitido", "incompleto", "requiere-decision", "conflicto", "fallido"] as const;
export const resultadoExportacionDTO = z.object({
  documento: z.string(),
  formato: z.string(),
  destino: z.string(),
  estado: z.enum(ESTADOS_RESULTADO),
  motivo: z.string().optional(),
  omisiones: lista(z.string()),
  avisos: lista(z.string()),
});
export type ResultadoExportacionDTO = z.infer<typeof resultadoExportacionDTO>;

export const progresoExportacionDTO = z.object({
  tareaId: z.string(),
  hechas: z.number().int().nonnegative(),
  total: z.number().int().nonnegative(),
  terminada: z.boolean(),
  resultados: lista(resultadoExportacionDTO),
});
export type ProgresoExportacionDTO = z.infer<typeof progresoExportacionDTO>;

export const tareaExportacionDTO = z.object({ tareaId: z.string().min(1) });
export const paginaPrevisualizadaDTO = z.object({ png: z.string().min(1), paginas: z.number().int().positive() });
export type PaginaPrevisualizadaDTO = z.infer<typeof paginaPrevisualizadaDTO>;

export const plantillaDTO = z.object({ id: z.string(), nombre: z.string(), primario: z.string(), acento: z.string() });
export type PlantillaDTO = z.infer<typeof plantillaDTO>;

/** Identidad escrita sobre una plantilla (RF-036); un campo ausente es el de la plantilla. */
export const identidadPlantillaDTO = z.object({
  logotipo: z.string().optional(),
  colorPrimario: z.string().optional(),
  colorAcento: z.string().optional(),
  colorTexto: z.string().optional(),
  colorFondo: z.string().optional(),
  tipografiaTitulos: z.string().optional(),
  tipografiaTexto: z.string().optional(),
  encabezado: z.string().optional(),
  pie: z.string().optional(),
  titulo: z.string().optional(),
  descripcion: z.string().optional(),
  autor: z.string().optional(),
});
export type IdentidadPlantillaDTO = z.infer<typeof identidadPlantillaDTO>;

/** Perfil de exportación del proyecto (RF-034). */
export interface PerfilDTO {
  nombre: string;
  manual: string[];
  dinamica?: { carpetas: string[]; nombres: string[]; tipos: string[]; etiquetas: string[] } | undefined;
  excluidos: string[];
  /** true o ausente: la fuente queda fuera (RF-035). */
  fuente?: boolean | undefined;
  sql?: boolean | undefined;
  formatos: string[];
  plantilla?: string | undefined;
  identidad?: IdentidadPlantillaDTO | undefined;
  tema?: string | undefined;
  pagina?: string | undefined;
  escala?: number | undefined;
  umbralTexto?: number | undefined;
}
export const perfilDTO: z.ZodType<PerfilDTO> = z.object({
  nombre: z.string(),
  manual: lista(z.string()),
  dinamica: z
    .object({ carpetas: lista(z.string()), nombres: lista(z.string()), tipos: lista(z.string()), etiquetas: lista(z.string()) })
    .nullish()
    .transform((v) => v ?? undefined),
  excluidos: lista(z.string()),
  fuente: z.boolean().nullish().transform((v) => v ?? undefined),
  sql: z.boolean().optional(),
  formatos: lista(z.string()),
  plantilla: z.string().optional(),
  identidad: identidadPlantillaDTO.nullish().transform((v) => v ?? undefined),
  tema: z.string().optional(),
  pagina: z.string().optional(),
  escala: z.number().nullish().transform((v) => v ?? undefined),
  umbralTexto: z.number().nullish().transform((v) => v ?? undefined),
});
export const seleccionPerfilDTO = z.object({ documentos: lista(z.string()), excluidos: lista(z.string()) });
export type SeleccionPerfilDTO = z.infer<typeof seleccionPerfilDTO>;

export interface OpcionesExportacion {
  plantilla?: string;
  tema?: string;
  pagina?: string;
  orientacion?: string;
  modo?: string;
  escala?: number;
  umbralTexto?: number;
  escalaImagen?: number;
  ancho?: number;
  alto?: number;
  dpi?: number;
  calidad?: number;
  fondo?: string;
  identidad?: IdentidadPlantillaDTO;
  /** RF-042a: vacío es el completo. */
  nivel?: "titulos" | "claves" | "compacto";
}

export interface SolicitudExportacion {
  proyectoId: string;
  perfil?: string;
  documentos?: string[];
  formatos?: string[];
  consolidado?: boolean;
  titulo?: string;
  descripcion?: string;
  destino: string;
  incluirFuente?: boolean;
  /** Definiciones SQL completas en PDF, HTML y Markdown (014 RF-058). */
  incluirDefiniciones?: boolean;
  opciones: OpcionesExportacion;
  /** «Exportar de todos modos (incompleto)», ya confirmado (RF-053). */
  incompleto?: boolean;
}

export interface Confirmaciones {
  permitirParcial?: boolean;
  estricto?: boolean;
  sobrescribir?: boolean;
}

export const objetoImportacionDTO = z.object({
  id: z.string(),
  tipo: z.string(),
  etiqueta: z.string(),
  seleccionado: z.boolean(),
  perdidas: lista(z.string()),
});
export const propuestaImportacionDTO = z.object({
  propuestaId: z.string().min(1),
  origen: z.string(),
  dialecto: z.string().optional(),
  objetos: lista(objetoImportacionDTO),
  sentenciasNoInterpretadas: lista(z.object({ linea: z.number().int(), texto: z.string() })),
  errores: lista(incidenciaDTO),
  avisos: lista(incidenciaDTO),
});
export type PropuestaImportacionDTO = z.infer<typeof propuestaImportacionDTO>;
