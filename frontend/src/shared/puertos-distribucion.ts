// Puertos de 016. Son opcionales en la ventana: el arnés aislado puede no
// tenerlos. Las pruebas de componente pasan dobles en memoria.
import type { AcercaDe, AvisoRestauracion, EstadoActualizacion, EstadoPolitica, FiltroRegistros, Paquete, Registros } from "./contratos-distribucion";

export interface PuertosDistribucion {
  acercaDe(): Promise<AcercaDe>;
  diagnostico: {
    registros(f: FiltroRegistros): Promise<Registros>;
    vistaPrevia(): Promise<Paquete>;
    /** Pide la ruta con el diálogo nativo y escribe el ZIP. Falso si se cancela. */
    guardarPaquete(): Promise<boolean>;
  };
  politica: {
    estado(): Promise<EstadoPolitica>;
    alCambiar(cb: (e: EstadoPolitica) => void): () => void;
  };
  actualizacion: {
    estado(): Promise<EstadoActualizacion>;
    alCambiar(cb: (e: EstadoActualizacion) => void): () => void;
    /** Una sola vez: tras leerlo, Go lo borra. */
    avisoRestauracion(): Promise<AvisoRestauracion>;
    buscar(): Promise<void>;
    descargar(): Promise<void>;
    cancelar(): Promise<void>;
    instalar(): Promise<void>;
  };
}
