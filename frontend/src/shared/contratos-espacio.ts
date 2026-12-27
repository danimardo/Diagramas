// Contratos de los servicios de 002 (specs/002-proyectos/contracts/servicios.md)
// en el frontend. Zod valida lo que llega de Go; Go sigue siendo la autoridad.
import { z } from "zod";

const id = z.string().max(64);
const texto = z.string();

export const ESTADOS_DOCUMENTO = ["limpio", "modificado", "guardando", "en-conflicto", "fallo-al-guardar"] as const;
export const estadoDocumento = z.enum(ESTADOS_DOCUMENTO);
export type EstadoDocumento = z.infer<typeof estadoDocumento>;

export const TIPOS_DOCUMENTO = ["dbml", "mermaid", "plantuml", "diagrams", "bpmn"] as const;
export type TipoDocumento = (typeof TIPOS_DOCUMENTO)[number];

export const documentoDTO = z.strictObject({
  id,
  nombre: z.string().max(260),
  tipo: z.string().max(32),
  revision: z.number().int().nonnegative(),
  texto,
  estado: estadoDocumento,
  soloLectura: z.boolean(),
  motivo: z.string().max(64).optional(),
  proyectoId: id.optional(),
});
export type DocumentoDTO = z.infer<typeof documentoDTO>;

export const revisionDTO = z.strictObject({ revision: z.number().int().nonnegative() });
export type RevisionDTO = z.infer<typeof revisionDTO>;

export const resultadoGuardadoDTO = z.strictObject({
  documentoId: id,
  revision: z.number().int().nonnegative(),
  estado: z.union([estadoDocumento, z.literal("")]),
  codigo: z.string().max(64).optional(),
  motivo: z.string().max(64).optional(),
});
export type ResultadoGuardadoDTO = z.infer<typeof resultadoGuardadoDTO>;

export const resultadoCierreDTO = z.strictObject({
  cerrados: z.array(id),
  abiertos: z.array(resultadoGuardadoDTO),
});
export type ResultadoCierreDTO = z.infer<typeof resultadoCierreDTO>;

export const documentoProyectoDTO = z.strictObject({
  id,
  ruta: z.string().max(1024),
  tipo: z.string().max(32),
  vinculado: z.boolean(),
  pendiente: z.boolean(),
  // 011 RF-034: etiquetas portables del documento.
  etiquetas: z.array(z.string().max(200)).max(20).optional(),
});
export type DocumentoProyectoDTO = z.infer<typeof documentoProyectoDTO>;

export const proyectoDTO = z.strictObject({
  id,
  nombre: z.string().max(260),
  paquete: z.boolean(),
  soloLectura: z.boolean(),
  ajeno: z.boolean(),
  // RF-015a: duplicado abierto aislado y en solo lectura.
  copia: z.boolean(),
  documentos: z.array(documentoProyectoDTO),
  // 002 RF-014: cambios que no llegaron al paquete .diagramas.
  pendiente: z.strictObject({ tipo: z.enum(["recuperado", "apartado"]), carpeta: z.string().max(4096) }).nullable().optional(),
});
export type ProyectoDTO = z.infer<typeof proyectoDTO>;

// 002 RF-020b: lo que se muestra antes de convertir una carpeta.
export const inventarioDTO = z.strictObject({
  nombre: z.string().max(260),
  documentos: z.array(z.strictObject({ ruta: texto, tipo: z.string().max(32) })),
  omitidos: z.array(z.strictObject({ ruta: texto, motivo: z.string().max(32) })),
});
export type InventarioDTO = z.infer<typeof inventarioDTO>;

// 002 RF-020c: proyecto ampliado y sustitución de cada documento suelto.
export const incorporacionDTO = z.strictObject({
  proyecto: proyectoDTO,
  documentos: z.array(z.strictObject({ anterior: id, documento: documentoDTO })),
});
export type IncorporacionDTO = z.infer<typeof incorporacionDTO>;

export interface Incorporado {
  documentoId: string;
  ruta: string;
  sobrescribir?: boolean;
}

export const recienteDTO = z.strictObject({
  clave: z.string().max(1024),
  tipo: z.enum(["proyecto", "documento"]),
  nombre: z.string().max(260),
  ruta: z.string().max(1024),
  ultimoUso: z.string().max(64),
  disponible: z.boolean(),
  motivo: z.string().max(64).optional(),
});
export type RecienteDTO = z.infer<typeof recienteDTO>;

export const permisoDTO = z.strictObject({
  recurso: z.string().max(1024),
  lectura: z.boolean(),
  escritura: z.boolean(),
  concedida: z.string().max(64),
});
export const accesoDTO = z.strictObject({ ajeno: z.boolean(), recursos: z.array(permisoDTO) });
export type AccesoDTO = z.infer<typeof accesoDTO>;

export const puntoDTO = z.strictObject({
  id,
  documentoId: id,
  clase: z.enum(["automatico", "borrador", "manual", "emergencia"]),
  creado: z.string().max(64),
  etiqueta: z.string().max(256).optional(),
  tamano: z.number().int().nonnegative(),
});
export type PuntoDTO = z.infer<typeof puntoDTO>;
export const previsualizacionDTO = z.strictObject({ punto: puntoDTO, texto });
export type PrevisualizacionDTO = z.infer<typeof previsualizacionDTO>;

// 002 T086 · Preferencias › Almacenamiento (RF-088).
const bytes = z.number().int().nonnegative();
export const limitesHistorialDTO = z.strictObject({ dias: z.number().int(), versiones: z.number().int(), megabytes: z.number().int() });
export type LimitesHistorialDTO = z.infer<typeof limitesHistorialDTO>;
export const almacenamientoDTO = z.strictObject({
  bytes,
  proyectos: z
    .strictObject({
      id: z.string().max(64),
      nombre: z.string().max(512),
      bytes,
      tipos: z.strictObject({ tipo: z.enum(["manual", "emergencia", "borrador", "deshacer", "automatico"]), bytes }).array().nullable(),
    })
    .array()
    .nullable(),
  limites: limitesHistorialDTO,
});
export type AlmacenamientoDTO = z.infer<typeof almacenamientoDTO>;
export const liberacionDTO = z.strictObject({ puntos: z.number().int().nonnegative(), bytes: z.number().int() });
export type LiberacionDTO = z.infer<typeof liberacionDTO>;
// 002 T093 · Cachés de dibujo e índices de búsqueda en memoria.
// Cambios apartados (RF-014).
export const apartadoDTO = z.strictObject({
  nombre: z.string().max(260),
  proyecto: z.string().max(260),
  fecha: z.string().max(64),
  bytes: z.number().int().nonnegative(),
  ruta: z.string().max(1024),
});
export type ApartadoDTO = z.infer<typeof apartadoDTO>;
export const apartadosDTO = z.strictObject({ carpetas: apartadoDTO.array().nullable(), puedeAbrir: z.boolean() });
export type ApartadosDTO = z.infer<typeof apartadosDTO>;
export const cachesDTO = z.strictObject({ dibujos: z.number().int().nonnegative(), indices: z.number().int().nonnegative() });
export type CachesDTO = z.infer<typeof cachesDTO>;

export const pendienteDTO = z.strictObject({
  id,
  proyectoId: id,
  tipo: z.string().max(32),
  estado: z.string().max(32),
  creada: z.string().max(64),
  elementos: z.array(z.strictObject({ documentoId: id, ruta: z.string().max(1024), situacion: z.enum(["aplicado", "sin-aplicar", "cambiado"]) })),
  opciones: z.array(z.enum(["completar", "revertir", "manual"])),
});
export type PendienteDTO = z.infer<typeof pendienteDTO>;

export const omitidoDTO = z.strictObject({ ruta: z.string().max(1024), motivo: z.string().max(64) });
export type OmitidoDTO = z.infer<typeof omitidoDTO>;
export const copiaDTO = z.strictObject({
  id,
  proyectoId: id,
  ruta: z.string().max(1024),
  creada: z.string().max(64),
  estado: z.string().max(32),
  cifrada: z.boolean(),
  // Archivos vinculados que no entraron en la copia recién creada (CA-082).
  dependencias: z.number().int().nonnegative().optional(),
  // Referencias de ingeniería que no entraron en la copia recién creada (RF-082).
  omitidos: omitidoDTO.array().nullable().optional(),
});
export type CopiaDTO = z.infer<typeof copiaDTO>;
// Copias automáticas (RF-081, RF-083). `carpeta` vacía es la carpeta por omisión.
export const ajustesCopiaDTO = z.strictObject({
  activas: z.boolean(),
  carpeta: z.string().max(1024),
  carpetaEfectiva: z.string().max(1024),
  cifrar: z.boolean(),
  claveGuardada: z.boolean(),
  incluirDefiniciones: z.boolean(),
  enOneDrive: z.boolean(),
});
export type AjustesCopiaDTO = z.infer<typeof ajustesCopiaDTO>;
export const falloCopiaEventoDTO = z.strictObject({ proyectoId: id, nombre: z.string().max(260), codigo: z.string().max(64) });
export type FalloCopia = z.infer<typeof falloCopiaEventoDTO>;
export const copiaNubeEventoDTO = z.strictObject({ proyectoId: id, nombre: z.string().max(260), activo: z.boolean() });
export type CopiaNube = z.infer<typeof copiaNubeEventoDTO>;
export const copiaOmitidosEventoDTO = z.strictObject({ proyectoId: id, nombre: z.string().max(260), archivos: omitidoDTO.array() });
export type CopiaOmitidos = z.infer<typeof copiaOmitidosEventoDTO>;
export const restauracionDTO = z.strictObject({ carpeta: z.string().max(1024), proyectoId: id, dependencias: z.number().int().nonnegative() });
export type RestauracionDTO = z.infer<typeof restauracionDTO>;

// Eventos (avisos; el estado se consulta después).
export const revisionEventoDTO = z.strictObject({ documentoId: id, revision: z.number().int().nonnegative(), origen: z.string().max(32) });
export type RevisionEvento = z.infer<typeof revisionEventoDTO>;
export const estadoEventoDTO = z.strictObject({ documentoId: id, estado: estadoDocumento, soloLectura: z.boolean(), motivo: z.string().max(64).optional() });
export type EstadoEvento = z.infer<typeof estadoEventoDTO>;
export const almacenEventoDTO = z.strictObject({ estado: z.enum(["normal", "degradado", "recuperado"]) });
export type EstadoAlmacen = z.infer<typeof almacenEventoDTO>["estado"];
export const limiteHistorialEventoDTO = z.strictObject({ soloProtegidos: z.boolean() });
export const recuperacionEventoDTO = z.strictObject({ proyectos: z.array(id) });
export const cerrarVentanaEventoDTO = z.strictObject({ documentos: z.array(id).nullable() });
export const abrirEventoDTO = z.strictObject({ documentos: z.array(id), proyectos: z.array(proyectoDTO), fallidas: z.number().int().nonnegative() });
export type AbrirEvento = z.infer<typeof abrirEventoDTO>;

export const pestanaSesionDTO = z.strictObject({ documentoId: z.string().max(128), activa: z.boolean().optional(), vista: z.string().max(65536) });
export const sesionDTO = z.strictObject({ pestanas: z.array(pestanaSesionDTO).nullable() });
export type PestanaSesionDTO = z.infer<typeof pestanaSesionDTO>;

/** Vista opaca de una pestaña en la sesión: cómo reabrirla y su selección. */
export const vistaSesion = z.object({
  ref: z.union([
    z.object({ proyecto: z.object({ ruta: z.string().max(1024), paquete: z.boolean(), copia: z.boolean().optional() }), proyectoId: id, documentoId: id }),
    z.object({ rutaLocal: z.string().max(1024) }),
    // `ejemplo`: idioma del ejemplo, si el documento aún no se ha modificado (RF-020d).
    z.object({ sinTitulo: z.literal(true), nombre: z.string().max(260), tipo: z.string().max(32), ejemplo: z.string().max(8).optional() }),
  ]),
  seleccion: z.tuple([z.number().int().nonnegative(), z.number().int().nonnegative()]).optional(),
  /** Zoom y desplazamiento del lienzo (RF-006). Uno no válido se ignora sin perder la pestaña. */
  lienzo: z
    .object({ x: z.number().finite(), y: z.number().finite(), zoom: z.number().positive().max(100) })
    .optional()
    .catch(undefined),
  /** La pestaña tenía cambios sin guardar: al reabrir se recupera su borrador (RF-007). */
  borrador: z.boolean().optional(),
});
export type VistaSesion = z.infer<typeof vistaSesion>;

export interface RefDocumento {
  proyectoId?: string;
  documentoId?: string;
  rutaLocal?: string;
}
export interface Cambio {
  desde: number;
  hasta: number;
  texto: string;
}
export interface SolicitudCambios {
  documentoId: string;
  revisionBase: number;
  cambios: Cambio[];
  grupo: string;
  origen: "codigo" | "lienzo" | "refactor";
}
export type DecisionCierre = "guardar" | "mantener-borradores" | "descartar";
export type AccionConflicto = "recargar" | "sobrescribir" | "guardar-como" | "mas-tarde";
