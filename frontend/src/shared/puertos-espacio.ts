// Puertos de 002 (proyectos, documentos, historial, recuperación y copias).
// Van aparte de los de 001 para que cada funcionalidad tenga sus dobles.
import { getContext, setContext } from "svelte";
import type {
  AlmacenamientoDTO,
  ApartadosDTO,
  CachesDTO,
  LiberacionDTO,
  LimitesHistorialDTO, AjustesCopiaDTO, FalloCopia, CopiaNube, CopiaOmitidos,
  AbrirEvento,
  AccesoDTO,
  AccionConflicto,
  CopiaDTO,
  DecisionCierre,
  DocumentoDTO,
  PestanaSesionDTO,
  EstadoAlmacen,
  EstadoEvento,
  IncorporacionDTO,
  Incorporado,
  InventarioDTO,
  PendienteDTO,
  PrevisualizacionDTO,
  ProyectoDTO,
  PuntoDTO,
  RecienteDTO,
  RefDocumento,
  RestauracionDTO,
  ResultadoCierreDTO,
  ResultadoGuardadoDTO,
  RevisionDTO,
  RevisionEvento,
  SolicitudCambios,
} from "./contratos-espacio";

type Liberar = () => void;

export interface PuertosEspacio {
  documentos: {
    abrir(ref: RefDocumento): Promise<DocumentoDTO>;
    /** `ejemplo`: idioma del ejemplo con el que empieza; sin él, en blanco (RF-020d). */
    nuevo(tipo: string, ejemplo?: string): Promise<DocumentoDTO>;
    aplicarCambios(s: SolicitudCambios): Promise<RevisionDTO>;
    deshacer(id: string): Promise<RevisionDTO>;
    /** Pasa la declaración de un .bpmn de ISO-8859-1 a UTF-8; no guarda. */
    pasarAUTF8(id: string): Promise<RevisionDTO>;
    rehacer(id: string): Promise<RevisionDTO>;
    guardar(id: string): Promise<ResultadoGuardadoDTO>;
    guardarComo(id: string, destino: string): Promise<ResultadoGuardadoDTO>;
    guardarAlcance(alcance: "todo" | "proyecto" | "ventana", id?: string, documentos?: string[]): Promise<ResultadoGuardadoDTO[]>;
    resolverConflicto(id: string, accion: AccionConflicto, destino?: string): Promise<DocumentoDTO>;
    cerrar(ids: string[], decision: DecisionCierre): Promise<ResultadoCierreDTO>;
  };
  proyectos: {
    /** `copiaSoloLectura` confirma abrir un duplicado aislado y sin escritura (RF-015a). */
    abrirCarpeta(ruta: string, copiaSoloLectura?: boolean): Promise<ProyectoDTO>;
    abrirPaquete(ruta: string, copiaSoloLectura?: boolean): Promise<ProyectoDTO>;
    /** Sin `incluirDefiniciones`, el paquete no lleva las definiciones SQL completas (014 RF-058). */
    convertir(proyectoId: string, destino: string, incluirDefiniciones?: boolean): Promise<ProyectoDTO>;
    /** Proyecto nuevo en una carpeta vacía o inexistente (RF-020a). */
    crear(ruta: string, nombre: string): Promise<ProyectoDTO>;
    /** Lo que incluiría convertir la carpeta; no escribe (RF-020b). */
    explorar(ruta: string): Promise<InventarioDTO>;
    /** `concesion`: casillas del diálogo (RF-020b); Go la valida y la aplica. */
    crearDesdeCarpeta(ruta: string, nombre: string, documentos: string[], concesion: { lectura: boolean; escritura: boolean }): Promise<ProyectoDTO>;
    /** Copia documentos sueltos en un proyecto abierto (RF-020c). */
    incorporar(proyectoId: string, documentos: Incorporado[]): Promise<IncorporacionDTO>;
    /** Retira un proyecto sin documentos abiertos; no toca sus archivos (RF-007b). */
    cerrar(proyectoId: string): Promise<void>;
    recientes(): Promise<RecienteDTO[]>;
    quitarReciente(clave: string): Promise<void>;
    acceso(proyectoId: string): Promise<AccesoDTO>;
    concederAcceso(proyectoId: string, recurso: string, lectura: boolean, escritura: boolean): Promise<AccesoDTO>;
    relocalizar(documentoId: string, ruta: string): Promise<DocumentoDTO>;
    /** 011 RF-034: sustituye las etiquetas de un documento. */
    etiquetar(proyectoId: string, documentoId: string, etiquetas: string[]): Promise<ProyectoDTO>;
  };
  historial: {
    puntos(documentoId: string): Promise<PuntoDTO[]>;
    crearPunto(documentoId: string, etiqueta?: string): Promise<PuntoDTO>;
    previsualizar(puntoId: string): Promise<PrevisualizacionDTO>;
    restaurar(puntoId: string): Promise<RevisionDTO>;
  };
  /** Preferencias › Almacenamiento (RF-088); ausente en los arneses que no la usan. */
  almacenamiento?: {
    consultar(): Promise<AlmacenamientoDTO>;
    previsualizarLiberacion(proyectos: string[]): Promise<LiberacionDTO>;
    liberar(proyectos: string[]): Promise<LiberacionDTO>;
    previsualizarLimites(limites: LimitesHistorialDTO): Promise<LiberacionDTO>;
    guardarLimites(limites: LimitesHistorialDTO): Promise<AlmacenamientoDTO>;
    caches(): Promise<CachesDTO>;
    limpiarCaches(): Promise<CachesDTO>;
    /** Carpetas de cambios apartados (RF-014); nada se borra solo. */
    apartados(): Promise<ApartadosDTO>;
    abrirApartado(nombre: string): Promise<void>;
    eliminarApartado(nombre: string): Promise<void>;
  };
  recuperacion: {
    pendientes(): Promise<PendienteDTO[]>;
    resolver(operacionId: string, accion: string): Promise<void>;
  };
  copias: {
    crear(proyectoId: string, destino: string, cifrar?: boolean, contrasena?: string, incluirVinculados?: boolean): Promise<CopiaDTO>;
    listar(proyectoId: string): Promise<CopiaDTO[]>;
    ajustes(proyectoId: string): Promise<AjustesCopiaDTO>;
    /** RF-082: definiciones SQL completas en las copias manuales y automáticas. */
    fijarDefiniciones(proyectoId: string, incluir: boolean): Promise<void>;
    /** RF-081: el aviso de OneDrive de este proyecto no vuelve. */
    atenderAvisoNube(proyectoId: string): Promise<void>;
    /** `contrasena` vacía conserva la guardada en el llavero. */
    configurar(c: { proyectoId: string; activas: boolean; carpeta: string; cifrar: boolean; contrasena?: string; guardarEnLlavero?: boolean }): Promise<void>;
    verificar(copiaId: string, contrasena?: string): Promise<void>;
    restaurar(copiaId: string, destino: string, contrasena?: string): Promise<RestauracionDTO>;
  };
  sesion: {
    guardar(pestanas: PestanaSesionDTO[]): Promise<void>;
    cargar(): Promise<PestanaSesionDTO[]>;
    recuperarBorrador(documentoId: string, nombre: string, tipo: string): Promise<DocumentoDTO>;
    /** Autoriza cerrar la ventana tras resolver el diálogo de cierre (RF-007). */
    permitirCierre(): Promise<void>;
  };
  eventos: {
    alRevision(cb: (e: RevisionEvento) => void): Liberar;
    alEstado(cb: (e: EstadoEvento) => void): Liberar;
    alAlmacen(cb: (e: { estado: EstadoAlmacen }) => void): Liberar;
    /** Los límites del historial se superan y solo quedan protegidos (CA-009). */
    alLimiteHistorial(cb: (e: { soloProtegidos: boolean }) => void): Liberar;
    /** La copia automática falla (RF-081); `codigo` vacío retira el aviso. */
    alFalloCopia(cb: (e: FalloCopia) => void): Liberar;
    alAvisoNube(cb: (e: CopiaNube) => void): Liberar;
    /** La última copia dejó fuera referencias (RF-082); sin archivos retira el aviso. */
    alOmitidosCopia(cb: (e: CopiaOmitidos) => void): Liberar;
    alRecuperacion(cb: (e: { proyectos: string[] }) => void): Liberar;
    alAbrir(cb: (e: AbrirEvento) => void): Liberar;
    /** La ventana se quiso cerrar con cambios sin guardar. */
    alCerrarVentana(cb: () => void): Liberar;
  };
  /** Diálogos nativos; devuelven null si se cancelan o no existen (server build). */
  dialogos: {
    elegirArchivo(): Promise<string | null>;
    elegirCarpeta(): Promise<string | null>;
    elegirDestino(nombre: string): Promise<string | null>;
  };
}

const CLAVE = Symbol("puertos-espacio");

export function fijarPuertosEspacio(p: PuertosEspacio): void {
  setContext(CLAVE, p);
}

export function usarPuertosEspacio(): PuertosEspacio {
  const p = getContext<PuertosEspacio | undefined>(CLAVE);
  if (!p) throw new Error("Puertos de espacio sin fijar");
  return p;
}
