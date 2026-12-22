// Puerto de la segunda ventana (005 T012). El estado compartido vive en Go.
import type { ResultadoEscenaDTO } from "./contratos-escena";
import type { ComplementoCambio, OrigenVentana, VentanaLienzo, VistaCambio } from "./contratos-ventana-lienzo";

export interface PuertosVentanaLienzo {
  estado(): Promise<VentanaLienzo>;
  abrir(titulo: string): Promise<void>;
  cerrar(): Promise<void>;
  fijarDocumento(documentoId: string): Promise<void>;
  fijarSeleccion(documentoId: string, elementos: string[], origen: OrigenVentana): Promise<void>;
  escena(documentoId: string): Promise<ResultadoEscenaDTO>;
  alCambiar(cb: (d: VentanaLienzo) => void): () => void;
  alCambiarComplemento(cb: (d: ComplementoCambio) => void): () => void;
  alCambiarVista(cb: (d: VistaCambio) => void): () => void;
}
