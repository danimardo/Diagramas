// Puertos de 015. La ventana los recibe del adaptador de Wails; las pruebas y
// el arnés aislado pasan dobles en memoria. Ninguno ejecuta SQL.
import type { ComparacionCmp, ComparacionGuardada, ResumenGuardada, ConfigurarMig, Conjunto, ConjuntoGenerado, Migracion, OrigenRef, PeticionCorrespondencias, ProgresoSimulacion, ResultadoCorrespondencias, PropuestaModelo } from "./contratos-migraciones";

export interface PuertosMigraciones {
  comparacion: {
    /** Con base «importacion» compara a tres bandas (RF-060). */
    comparar(proyectoId: string, origen: OrigenRef, destino: OrigenRef, base?: OrigenRef): Promise<ComparacionCmp>;
    /** Compara dos vistas guardadas (RF-062a); con ruta, escribe además el informe. */
    compararVistas(proyectoId: string, documentoId: string, vistaA: string, vistaB: string, ruta?: string): Promise<ComparacionCmp>;
    resolver(comparacionId: string, conflictos: string[], resolucion: string, manual?: string): Promise<ComparacionCmp>;
    /** Calcula, sin escribir, lo que «Actualizar el modelo» haría (RF-060b). */
    proponerModelo(comparacionId: string): Promise<PropuestaModelo>;
    aplicarModelo(propuestaId: string): Promise<{ operacionId: string }>;
    descartarModelo(propuestaId: string): Promise<void>;
    deshacerModelo(operacionId: string): Promise<void>;
    /** Guarda en el proyecto el resultado y la estructura comparada (RF-062j). */
    guardar(proyectoId: string, comparacionId: string, nombre: string): Promise<ResumenGuardada>;
    guardadas(proyectoId: string): Promise<ResumenGuardada[]>;
    /** Reabre una comparación guardada sin leer las fuentes. */
    abrir(proyectoId: string, id: string): Promise<ComparacionGuardada>;
    correspondencias(x: PeticionCorrespondencias): Promise<ResultadoCorrespondencias>;
    /** Incorpora un conjunto de la biblioteca o acepta los cambios elegidos de un vínculo. */
    vincular(proyectoId: string, conjuntoId: string, modo: "copia" | "vinculo" | "aceptar", origenes?: string[]): Promise<Conjunto>;
    publicar(proyectoId: string, conjuntoId: string, origen: string): Promise<Conjunto>;
    exportar(proyectoId: string, conjuntoId: string, ruta: string): Promise<void>;
    importar(proyectoId: string, comparacionId: string, ruta: string, ubicacion: string): Promise<Conjunto>;
  };
  migraciones: {
    preparar(proyectoId: string, comparacionId: string, motor: string, version: string): Promise<Migracion>;
    configurar(proyectoId: string, migracionId: string, c: ConfigurarMig): Promise<Migracion>;
    simular(proyectoId: string, migracionId: string): Promise<string>;
    cancelarSimulacion(tareaId: string): Promise<void>;
    obtener(proyectoId: string, migracionId: string): Promise<Migracion>;
    descartarSimulacion(proyectoId: string, migracionId: string): Promise<Migracion>;
    generar(proyectoId: string, migracionId: string, ruta: string): Promise<ConjuntoGenerado>;
    alProgreso(cb: (p: ProgresoSimulacion) => void): () => void;
  };
}
