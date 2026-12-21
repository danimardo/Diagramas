// Puertos de 015. La ventana los recibe del adaptador de Wails; las pruebas y
// el arnés aislado pasan dobles en memoria. Ninguno ejecuta SQL.
import type { ComparacionCmp, ConfigurarMig, ConjuntoGenerado, Migracion, OrigenRef, ProgresoSimulacion } from "./contratos-migraciones";

export interface PuertosMigraciones {
  comparacion: {
    comparar(proyectoId: string, origen: OrigenRef, destino: OrigenRef): Promise<ComparacionCmp>;
    resolver(comparacionId: string, conflictos: string[], resolucion: string, manual?: string): Promise<ComparacionCmp>;
    enlazar(proyectoId: string, comparacionId: string, origen: string, destino: string): Promise<void>;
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
