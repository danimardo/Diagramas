// Contratos de 015 (comparación y migraciones): se validan con Zod en la
// frontera. La aplicación nunca ejecuta SQL: solo prepara archivos.
import { z } from "zod";

export const diferenciaCmpDTO = z.object({
  id: z.string(),
  tipo: z.string(),
  elementoTipo: z.string(),
  objeto: z.string(),
  nombre: z.string(),
  aspecto: z.string().optional(),
  valorAntes: z.string().optional(),
  valorDespues: z.string().optional(),
  tabla: z.string().optional(),
  destino: z.string().optional(),
  nivel: z.string().optional(),
  estado: z.string().optional(),
  // A tres bandas: quién cambió (local, remoto o ambos).
  origen: z.string().optional(),
  antesId: z.string().optional(),
});
// La estructura comparada de cada lado (RF-062i).
const objetoGraficoDTO = z.object({
  id: z.string(),
  tipo: z.string(),
  nombre: z.string(),
  partes: z.array(z.object({ id: z.string(), tipo: z.string(), nombre: z.string(), detalle: z.string().optional(), referencia: z.string().optional() })),
});
export type ObjetoGrafico = z.infer<typeof objetoGraficoDTO>;
export const conflictoDTO = z.object({
  id: z.string(),
  objeto: z.string(),
  aspecto: z.string(),
  base: z.string(),
  local: z.string(),
  remoto: z.string(),
  resolucion: z.string(),
  manual: z.string().optional(),
});
export const comparacionCmpDTO = z.object({
  id: z.string(),
  alcance: z.string(),
  diferencias: z.array(diferenciaCmpDTO),
  conflictos: z.array(conflictoDTO),
  soloOrigen: z.array(z.string()),
  soloDestino: z.array(z.string()),
  sinDiferencias: z.boolean(),
  informe: z.string().optional(),
  fueraDeVista: z.array(z.string()).optional(),
  sinConfirmar: z.array(z.string()).optional(),
  noComparados: z.array(z.string()).optional(),
  estructura: z.object({ antes: z.array(objetoGraficoDTO), despues: z.array(objetoGraficoDTO) }),
  // A tres bandas: qué hará la migración con cada cambio (RF-060a).
  resumenMigracion: z.array(z.object({ id: z.string(), objeto: z.string(), aspecto: z.string().optional(), consecuencia: z.string(), motivo: z.string().optional() })).optional(),
});

// «Actualizar el modelo» (RF-060b): propuesta sin efectos y operación aplicada.
export const propuestaModeloDTO = z.object({
  propuestaId: z.string().optional(),
  cambios: z.array(z.object({ id: z.string(), objeto: z.string(), aspecto: z.string().optional(), antes: z.string(), despues: z.string() })),
  manuales: z.array(z.object({ id: z.string(), objeto: z.string(), aspecto: z.string().optional(), motivo: z.string() })),
});
export const actualizacionModeloDTO = z.object({ operacionId: z.string() });
export type PropuestaModelo = z.infer<typeof propuestaModeloDTO>;

// Comparaciones guardadas en el proyecto (RF-062j).
export const resumenGuardadaDTO = z.object({ id: z.string(), nombre: z.string(), creada: z.string() });
export const resumenGuardadasDTO = z.array(resumenGuardadaDTO);
export const comparacionGuardadaDTO = resumenGuardadaDTO.extend({ comparacion: comparacionCmpDTO });
export type ResumenGuardada = z.infer<typeof resumenGuardadaDTO>;
export type ComparacionGuardada = z.infer<typeof comparacionGuardadaDTO>;

export const operacionMigDTO = z.object({
  id: z.string(),
  tipo: z.string(),
  objeto: z.string(),
  riesgo: z.string(),
  reversibilidad: z.string(),
  destructiva: z.boolean(),
  estado: z.enum(["incluida", "excluida", "revision-manual"]),
  motivo: z.string().optional(),
  bloqueo: z.string().optional(),
  decision: z.string().optional(),
  dependencias: z.array(z.string()),
  autorizada: z.boolean(),
  transaccion: z.string().optional(),
});
export interface RamaMig {
  operacion: string;
  requisito: string;
  ramas: RamaMig[];
}
const ramaMig: z.ZodType<RamaMig> = z.lazy(() => z.object({ operacion: z.string(), requisito: z.string(), ramas: z.array(ramaMig) }));
export const arbolMigDTO = z.object({ raiz: z.string(), ramas: z.array(ramaMig) });
export const simulacionDTO = z.object({
  vigente: z.boolean(),
  completadaEn: z.string(),
  correctas: z.array(z.string()),
  errores: z.array(z.object({ operacion: z.string(), codigo: z.string() }).passthrough()),
  bloqueadas: z.array(z.object({ operacion: z.string(), causa: z.string() })),
  advertencias: z.array(z.string()),
});
export const migracionDTO = z.object({
  id: z.string(),
  proyectoId: z.string(),
  motor: z.string(),
  version: z.string(),
  estrategia: z.string(),
  modalidad: z.string(),
  recomendacion: z.object({ estrategia: z.string(), motivo: z.string() }),
  avisos: z.array(z.object({ codigo: z.string(), operaciones: z.array(z.string()) })),
  operaciones: z.array(operacionMigDTO),
  arboles: z.record(z.string(), arbolMigDTO),
  simulacion: simulacionDTO.nullish(),
  simulacionDescartada: z.boolean(),
  secciones: z.array(z.object({ id: z.string(), estado: z.string(), motivo: z.string().optional() })),
  generarHabilitado: z.boolean(),
  motivoGenerar: z.string().optional(),
  instantaneaAnterior: z.boolean(),
  modoRecalculo: z.enum(["automatico", "manual"]),
  factorRecalculo: z.enum(["preferencia", "tablas", "columnas", "relaciones", "operaciones", "profundidad"]).optional(),
  // RF-063q: la simulación anterior superó el umbral; solo se ofrece pasar a manual.
  ofertaManual: z.boolean(),
  // RF-018a: de dónde viene cada valor.
  origenModo: z.enum(["proyecto", "general", "predeterminado"]),
  origenUmbral: z.enum(["proyecto", "general", "predeterminado"]),
  umbralSegundos: z.number(),
  tareaId: z.string().optional(),
  causaObsoleta: z.string().optional(),
  pendientes: z.array(z.string()),
});
export const tareaSimulacionDTO = z.object({ tareaId: z.string() });
export const progresoSimulacionDTO = z.object({ tareaId: z.string(), migracionId: z.string(), estado: z.string(), progreso: z.number() });
export const conjuntoGeneradoDTO = z.object({
  id: z.string(),
  escrito: z.boolean(),
  ruta: z.string().optional(),
  archivos: z.array(z.object({ nombre: z.string(), orden: z.number(), tipo: z.string(), contenido: z.string() })),
  nadaGenerable: z.boolean(),
  codigo: z.string().optional(),
});

const extremo = z.object({ nombre: z.string(), huella: z.string() });
const correspondenciaDTO = z.object({
  diferenciaId: z.string().optional(),
  origen: extremo,
  destino: extremo,
  confianza: z.number(),
  nivel: z.enum(["alta", "media", "baja"]),
  estado: z.string(),
  marcada: z.boolean().optional(),
});
export const conjuntoDTO = z.object({
  id: z.string(),
  nombre: z.string(),
  ubicacion: z.enum(["proyecto", "biblioteca"]),
  modo: z.string(),
  version: z.number(),
  correspondencias: z.array(correspondenciaDTO),
  excepciones: z.array(correspondenciaDTO),
  cambios: z.array(z.object({ origen: z.string(), actual: z.string().optional(), nuevo: z.string().optional(), conflicto: z.boolean() })),
});
const aplicacionConjuntoDTO = z.object({
  simulada: z.boolean(),
  aplicadas: z.array(z.string()),
  conflictos: z.array(z.object({ origen: z.string(), actual: z.string(), nuevo: z.string() })),
  pendientes: z.array(z.string()),
});
export const resultadoCorrespondenciasDTO = z.object({
  propuestas: z.array(correspondenciaDTO),
  conjuntos: z.array(conjuntoDTO),
  aplicacion: aplicacionConjuntoDTO.nullish(),
});
export type Correspondencia = z.infer<typeof correspondenciaDTO>;
export type Conjunto = z.infer<typeof conjuntoDTO>;
export type AplicacionConjunto = z.infer<typeof aplicacionConjuntoDTO>;
export type ResultadoCorrespondencias = z.infer<typeof resultadoCorrespondenciasDTO>;
export interface PeticionCorrespondencias {
  proyectoId: string;
  comparacionId: string;
  accion: "listar" | "confirmar" | "pendiente" | "enlazar" | "guardar" | "aplicar" | "excepcionar" | "eliminar";
  diferenciaId?: string;
  origen?: string;
  destino?: string;
  conjuntoId?: string;
  nombre?: string;
  ubicacion?: string;
  origenes?: string[];
  simular?: boolean;
}

export type DiferenciaCmp = z.infer<typeof diferenciaCmpDTO>;
export type ComparacionCmp = z.infer<typeof comparacionCmpDTO>;
export type Migracion = z.infer<typeof migracionDTO>;
export type OperacionMig = z.infer<typeof operacionMigDTO>;
export type ConjuntoGenerado = z.infer<typeof conjuntoGeneradoDTO>;
export type ProgresoSimulacion = z.infer<typeof progresoSimulacionDTO>;
export type OrigenRef = { tipo: "documento" | "vista" | "conexion" | "importacion"; documentoId?: string; vistaId?: string; conexionId?: string; motor?: string };
export type ConfigurarMig = Partial<{
  motor: string;
  version: string;
  estrategia: string;
  modalidad: string;
  excluir: string[];
  incluir: string[];
  autorizar: string[];
  revocar: string[];
  confirmarRevision: string[];
  decidir: string[];
  recalculoManual: boolean;
  umbralSegundos: number;
  restablecerModo: boolean;
  restablecerUmbral: boolean;
}>;
