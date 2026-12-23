// Puertos de 011 (exportación e importación). Son opcionales en la ventana:
// el arnés aislado puede no tenerlos. Las pruebas de componente pasan dobles.
import type { DocumentoDTO } from "./contratos-espacio";
import type {
  Confirmaciones,
  DimensionesImagenDTO,
  PaginaPrevisualizadaDTO,
  PerfilDTO, SeleccionPerfilDTO,
  PlanExportacionDTO,
  PlantillaDTO,
  ProgresoExportacionDTO,
  PropuestaImportacionDTO,
  OpcionesExportacion,
  SolicitudExportacion,
} from "./contratos-intercambio";

export interface PuertosIntercambio {
  exportacion: {
    planificar(s: SolicitudExportacion): Promise<PlanExportacionDTO>;
    exportar(planId: string, c: Confirmaciones): Promise<{ tareaId: string }>;
    previsualizar(proyectoId: string, documentoId: string, pagina: number, ancho: number, o: OpcionesExportacion): Promise<PaginaPrevisualizadaDTO>;
    /** Píxeles y memoria de la imagen, sin escribir nada (CA-041). */
    dimensiones(proyectoId: string, documentoId: string, o: OpcionesExportacion): Promise<DimensionesImagenDTO>;
    perfiles(proyectoId: string): Promise<PerfilDTO[]>;
    /** Lo que elige un perfil o un borrador sin nombre, calculado en Go (RF-035). */
    seleccion(proyectoId: string, perfil: PerfilDTO): Promise<SeleccionPerfilDTO>;
    guardarPerfil(proyectoId: string, perfil: PerfilDTO): Promise<void>;
    borrarPerfil(proyectoId: string, nombre: string): Promise<void>;
    plantillas(): Promise<PlantillaDTO[]>;
    alProgreso(cb: (p: ProgresoExportacionDTO) => void): () => void;
  };
  importacion: {
    analizar(ruta: string, dialecto?: string): Promise<PropuestaImportacionDTO>;
    confirmar(propuestaId: string, seleccion: string[]): Promise<DocumentoDTO>;
    /** Escribe un SQL del dialecto en la ruta absoluta; devuelve los avisos. */
    exportarDDL(documentoId: string, dialecto: string, ruta: string): Promise<{ codigo: string; parametros?: Record<string, string> | undefined }[]>;
    exportarDrawio(documentoId: string, ruta: string): Promise<string[]>;
  };
}
