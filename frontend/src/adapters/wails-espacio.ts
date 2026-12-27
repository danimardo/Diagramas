// Adaptador de los bindings de 002 (único punto que los importa, ARCHITECTURE).
// Valida cada respuesta con Zod y convierte los rechazos en FalloDominio.
import { Dialogs, Events } from "@wailsio/runtime";
import { CopiasService, DocumentosService, HistorialService, ProyectosService, RecuperacionService, SesionService } from "../../bindings/diagramas/services";
import { AlmacenEstado, AplicacionAbrir, CopiaFallo, CopiaNube, CopiaOmitidos, DocumentoEstado, DocumentoRevision, HistorialLimite, RecuperacionPendiente, VentanaCerrar } from "../../bindings/events";
import { aErrorDominio } from "../shared/contratos";
import * as c from "../shared/contratos-espacio";
import { FalloDominio } from "../shared/puertos";
import type { PuertosEspacio } from "../shared/puertos-espacio";
import type { z } from "zod";

export async function llamar<T>(promesa: Promise<unknown>, esquema: z.ZodType<T> | null): Promise<T> {
  let valor: unknown;
  try {
    valor = await promesa;
  } catch (e) {
    throw new FalloDominio(aErrorDominio(e));
  }
  if (!esquema) return undefined as T;
  const r = esquema.safeParse(valor);
  if (!r.success) throw new FalloDominio({ codigo: "APP-RESPUESTA-INVALIDA" });
  return r.data;
}

export function oir<T>(nombre: string, esquema: z.ZodType<T>, cb: (d: T) => void): () => void {
  return Events.On(nombre, (ev) => {
    const r = esquema.safeParse(ev.data);
    if (r.success) cb(r.data);
  });
}

async function ruta(p: Promise<string | string[]>): Promise<string | null> {
  try {
    const r = await p;
    const v = Array.isArray(r) ? r[0] : r;
    return v ? v : null;
  } catch {
    return null; // cancelado o sin diálogos nativos (server build)
  }
}

const FILTROS = [
  { DisplayName: "Diagramas", Pattern: "*.dbml;*.mmd;*.mermaid;*.puml;*.plantuml;*.seq;*.bpmn;*.diagramas" },
  { DisplayName: "*.*", Pattern: "*.*" },
];

export function crearPuertosEspacioWails(): PuertosEspacio {
  return {
    documentos: {
      abrir: (ref) => llamar(DocumentosService.Abrir(ref), c.documentoDTO),
      nuevo: (tipo, ejemplo) => llamar(DocumentosService.Nuevo({ tipo, ...(ejemplo ? { ejemplo } : {}) }), c.documentoDTO),
      aplicarCambios: (s) => llamar(DocumentosService.AplicarCambios(s), c.revisionDTO),
      pasarAUTF8: (id) => llamar(DocumentosService.PasarAUTF8({ documentoId: id }), c.revisionDTO),
      deshacer: (id) => llamar(DocumentosService.Deshacer({ documentoId: id }), c.revisionDTO),
      rehacer: (id) => llamar(DocumentosService.Rehacer({ documentoId: id }), c.revisionDTO),
      guardar: (id) => llamar(DocumentosService.Guardar({ documentoId: id }), c.resultadoGuardadoDTO),
      guardarComo: (id, destino) => llamar(DocumentosService.GuardarComo({ documentoId: id, destino }), c.resultadoGuardadoDTO),
      guardarAlcance: (alcance, id, documentos) =>
        llamar(DocumentosService.GuardarAlcance({ alcance, ...(id ? { id } : {}), ...(documentos ? { documentos } : {}) }), c.resultadoGuardadoDTO.array().nullable()).then((r) => r ?? []),
      resolverConflicto: (id, accion, destino) => llamar(DocumentosService.ResolverConflicto({ documentoId: id, accion, ...(destino ? { destino } : {}) }), c.documentoDTO),
      cerrar: (ids, decision) => llamar(DocumentosService.Cerrar({ documentos: ids, decision }), c.resultadoCierreDTO),
    },
    proyectos: {
      abrirCarpeta: (r, copia) => llamar(ProyectosService.AbrirCarpeta({ ruta: r, ...(copia ? { copiaSoloLectura: true } : {}) }), c.proyectoDTO),
      abrirPaquete: (r, copia) => llamar(ProyectosService.AbrirPaquete({ ruta: r, ...(copia ? { copiaSoloLectura: true } : {}) }), c.proyectoDTO),
      convertir: (proyectoId, destino, incluirDefiniciones) =>
        llamar(ProyectosService.Convertir({ proyectoId, destino, ...(incluirDefiniciones ? { incluirDefiniciones } : {}) }), c.proyectoDTO),
      crear: (r, nombre) => llamar(ProyectosService.CrearProyecto({ ruta: r, nombre }), c.proyectoDTO),
      explorar: (r) => llamar(ProyectosService.ExplorarCarpeta({ ruta: r }), c.inventarioDTO),
      crearDesdeCarpeta: (r, nombre, documentos, { lectura, escritura }) =>
        llamar(ProyectosService.CrearDesdeCarpeta({ ruta: r, nombre, documentos, ...(lectura ? { concederLectura: true } : {}), ...(escritura ? { concederEscritura: true } : {}) }), c.proyectoDTO),
      incorporar: (proyectoId, documentos) => llamar(ProyectosService.IncorporarDocumentos({ proyectoId, documentos }), c.incorporacionDTO),
      recientes: () => llamar(ProyectosService.Recientes(), c.recienteDTO.array().nullable()).then((r) => r ?? []),
      cerrar: (proyectoId) => llamar(ProyectosService.CerrarProyecto({ proyectoId }), null),
      quitarReciente: (clave) => llamar(ProyectosService.QuitarReciente({ clave }), null),
      acceso: (proyectoId) => llamar(ProyectosService.Acceso({ proyectoId }), c.accesoDTO),
      concederAcceso: (proyectoId, recurso, lectura, escritura) =>
        llamar(ProyectosService.ConcederAcceso({ proyectoId, recurso, lectura, escritura }), c.accesoDTO),
      relocalizar: (documentoId, r) => llamar(ProyectosService.Relocalizar({ documentoId, ruta: r }), c.documentoDTO),
      etiquetar: (proyectoId, documentoId, etiquetas) => llamar(ProyectosService.EtiquetarDocumento({ proyectoId, documentoId, etiquetas }), c.proyectoDTO),
    },
    historial: {
      puntos: (documentoId) => llamar(HistorialService.Puntos({ documentoId }), c.puntoDTO.array().nullable()).then((r) => r ?? []),
      crearPunto: (documentoId, etiqueta) => llamar(HistorialService.CrearPunto({ documentoId, ...(etiqueta ? { etiqueta } : {}) }), c.puntoDTO),
      previsualizar: (puntoId) => llamar(HistorialService.Previsualizar({ puntoId }), c.previsualizacionDTO),
      restaurar: (puntoId) => llamar(HistorialService.Restaurar({ puntoId }), c.revisionDTO),
    },
    recuperacion: {
      pendientes: () => llamar(RecuperacionService.Pendientes(), c.pendienteDTO.array().nullable()).then((r) => r ?? []),
      resolver: (operacionId, accion) => llamar(RecuperacionService.Resolver({ operacionId, accion }), null),
    },
    copias: {
      crear: (proyectoId, destino, cifrar, contrasena, incluirVinculados) =>
        llamar(CopiasService.Crear({ proyectoId, destino, ...(cifrar ? { cifrar } : {}), ...(contrasena ? { contrasena } : {}), ...(incluirVinculados ? { incluirVinculados } : {}) }), c.copiaDTO),
      listar: (proyectoId) => llamar(CopiasService.Listar({ proyectoId }), c.copiaDTO.array().nullable()).then((r) => r ?? []),
      ajustes: (proyectoId) => llamar(CopiasService.Ajustes({ proyectoId }), c.ajustesCopiaDTO),
      configurar: (x) => llamar(CopiasService.Configurar(x), null),
      atenderAvisoNube: (proyectoId) => llamar(CopiasService.AtenderAvisoNube({ proyectoId }), null),
      fijarDefiniciones: (proyectoId, incluir) => llamar(CopiasService.FijarDefiniciones({ proyectoId, incluir }), null),
      verificar: (copiaId, contrasena) => llamar(CopiasService.Verificar({ copiaId, ...(contrasena ? { contrasena } : {}) }), null),
      restaurar: (copiaId, destino, contrasena) => llamar(CopiasService.Restaurar({ copiaId, destino, ...(contrasena ? { contrasena } : {}) }), c.restauracionDTO),
    },
    almacenamiento: {
      consultar: () => llamar(HistorialService.Almacenamiento(), c.almacenamientoDTO),
      previsualizarLiberacion: (proyectos) => llamar(HistorialService.PrevisualizarLiberacion({ proyectos }), c.liberacionDTO),
      liberar: (proyectos) => llamar(HistorialService.Liberar({ proyectos }), c.liberacionDTO),
      previsualizarLimites: (l) => llamar(HistorialService.PrevisualizarLimites(l), c.liberacionDTO),
      guardarLimites: (l) => llamar(HistorialService.GuardarLimites(l), c.almacenamientoDTO),
      caches: () => llamar(HistorialService.Caches(), c.cachesDTO),
      limpiarCaches: () => llamar(HistorialService.LimpiarCaches(), c.cachesDTO),
      apartados: () => llamar(HistorialService.CambiosApartados(), c.apartadosDTO),
      abrirApartado: (nombre) => llamar(HistorialService.AbrirApartado({ nombre }), null),
      eliminarApartado: (nombre) => llamar(HistorialService.EliminarApartado({ nombre }), null),
    },
    sesion: {
      guardar: (pestanas) => llamar(SesionService.Guardar({ pestanas: pestanas.map((x) => ({ documentoId: x.documentoId, vista: x.vista, ...(x.activa ? { activa: true } : {}) })) }), null),
      cargar: () => llamar(SesionService.Cargar(), c.sesionDTO).then((r) => r.pestanas ?? []),
      recuperarBorrador: (documentoId, nombre, tipo) => llamar(SesionService.RecuperarBorrador({ documentoId, nombre, tipo }), c.documentoDTO),
      permitirCierre: () => llamar(SesionService.PermitirCierre(), null),
    },
    eventos: {
      alRevision: (cb) => oir(DocumentoRevision, c.revisionEventoDTO, cb),
      alEstado: (cb) => oir(DocumentoEstado, c.estadoEventoDTO, cb),
      alAlmacen: (cb) => oir(AlmacenEstado, c.almacenEventoDTO, cb),
      alLimiteHistorial: (cb) => oir(HistorialLimite, c.limiteHistorialEventoDTO, cb),
      alFalloCopia: (cb) => oir(CopiaFallo, c.falloCopiaEventoDTO, cb),
      alAvisoNube: (cb) => oir(CopiaNube, c.copiaNubeEventoDTO, cb),
      alOmitidosCopia: (cb) => oir(CopiaOmitidos, c.copiaOmitidosEventoDTO, cb),
      alRecuperacion: (cb) => oir(RecuperacionPendiente, c.recuperacionEventoDTO, cb),
      alAbrir: (cb) => oir(AplicacionAbrir, c.abrirEventoDTO, cb),
      alCerrarVentana: (cb) => oir(VentanaCerrar, c.cerrarVentanaEventoDTO, () => cb()),
    },
    dialogos: {
      elegirArchivo: () => ruta(Dialogs.OpenFile({ CanChooseFiles: true, Filters: FILTROS })),
      elegirCarpeta: () => ruta(Dialogs.OpenFile({ CanChooseDirectories: true, CanChooseFiles: false })),
      elegirDestino: (nombre) => ruta(Dialogs.SaveFile({ Filename: nombre })),
    },
  };
}
