// Puertos de 014. La ventana los recibe por el adaptador de Wails; las
// pruebas de componente y el arnés aislado pasan dobles en memoria.
import type {
  Aplicacion,
  Arbol,
  Aviso,
  ComprobacionEstado,
  Comparacion,
  AbrirComparacion, Contadores,
  Exclusion,
  ModoDescarte,
  PerfilImportacion,
  ProgramacionEntrada,
  ProgramacionEstado,
  Propuesta,
  Regla,
  ResultadoImportacion,
  Definiciones,
  Recordatorio,
  GrafoLinaje,
  SentidoLinaje,
  VistaBaseDTO,
} from "./contratos-ingenieria";

export interface PuertosIngenieria {
  inversa: {
    explorar(proyectoId: string, conexionId: string): Promise<Arbol>;
    proponer(proyectoId: string, conexionId: string, perfil: PerfilImportacion): Promise<Propuesta>;
    confirmar(propuestaId: string, conservarDefiniciones: boolean): Promise<ResultadoImportacion>;
    comparar(documentoId: string): Promise<Comparacion>;
    definiciones(documentoId: string): Promise<Definiciones>;
    /** Vistas de la base de la importación del documento (RF-057a). */
    vistasBase(documentoId: string): Promise<VistaBaseDTO[]>;
    /** Recorrido del linaje ya calculado; profundidad -1 es completa. */
    linaje(documentoId: string, objetoId: string, sentido: SentidoLinaje, profundidad: number): Promise<GrafoLinaje>;
    retirarDefiniciones(documentoId: string): Promise<Definiciones>;
    aplicar(a: { documentoId: string; revisionBase: number; seleccion: string[]; renombrados: string[]; bajasConfirmadas: string[]; simular: boolean }): Promise<Aplicacion>;
    programar(proyectoId: string, conexionId: string, p: ProgramacionEntrada): Promise<ProgramacionEstado>;
    pausar(proyectoId: string, conexionId: string): Promise<ProgramacionEstado>;
    reanudar(proyectoId: string, conexionId: string): Promise<ProgramacionEstado>;
    alComprobar(cb: (e: ComprobacionEstado) => void): () => void;
  };
  avisos: {
    listar(f: { proyectoId?: string; estado?: "resuelto" }): Promise<Aviso[]>;
    resolver(id: string, motivo: "incorporado" | "descartado" | "desaparecido"): Promise<void>;
    descartar(id: string, modo: ModoDescarte, hasta?: string, motivo?: string): Promise<void>;
    reglas(proyectoId: string): Promise<Regla[]>;
    guardarRegla(r: Regla): Promise<void>;
    borrarRegla(proyectoId: string, id: string): Promise<void>;
    exclusiones(proyectoId: string): Promise<Exclusion[]>;
    borrarExclusion(proyectoId: string, id: string): Promise<void>;
    recordatorios(): Promise<Recordatorio[]>;
    configurarRecordatorio(r: Recordatorio): Promise<void>;
    alCambiar(cb: (c: Contadores) => void): () => void;
    /** Se pulsó la notificación del sistema de un aviso (CA-059h). */
    alAbrirComparacion(cb: (e: AbrirComparacion) => void): () => void;
  };
}
