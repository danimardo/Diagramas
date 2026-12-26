// Puertos de 005 (complemento visual y distribución). Van aparte para que
// cada funcionalidad tenga sus dobles.
import { getContext, setContext } from "svelte";
import type {
  AplicarCambiosVisualesDTO,
  ComplementoDTO,
  EstilosDTO,
  GuardarEstilosDTO,
  ResultadoDistribucionDTO,
  RevisionVisualDTO,
  SolicitudDistribucionDTO,
  ValorResueltoDTO,
} from "./contratos-lienzo";

export interface PuertosLienzo {
  obtener(documentoId: string, vistaId?: string): Promise<ComplementoDTO>;
  aplicar(c: AplicarCambiosVisualesDTO): Promise<RevisionVisualDTO>;
  resolver(documentoId: string, elementoId: string, vistaId?: string): Promise<ValorResueltoDTO[]>;
  quitarAjuste(documentoId: string, elementoId: string, propiedad: string, vistaId?: string): Promise<RevisionVisualDTO>;
  estilos(documentoId: string): Promise<EstilosDTO>;
  guardarEstilos(e: GuardarEstilosDTO): Promise<EstilosDTO>;
  deshacer(documentoId: string): Promise<RevisionVisualDTO>;
  rehacer(documentoId: string): Promise<RevisionVisualDTO>;
  distribuir(s: SolicitudDistribucionDTO): Promise<{ operacionId: string }>;
  resultadoDistribucion(operacionId: string): Promise<ResultadoDistribucionDTO>;
  aplicarDistribucion(operacionId: string): Promise<RevisionVisualDTO>;
  cancelarDistribucion(operacionId: string): Promise<void>;
}

const CLAVE = Symbol("puertos-lienzo");

export function fijarPuertosLienzo(p: PuertosLienzo): void {
  setContext(CLAVE, p);
}

/** Puertos del lienzo; undefined si la ventana no los fijó (arnés aislado). */
export function usarPuertosLienzo(): PuertosLienzo | undefined {
  return getContext<PuertosLienzo | undefined>(CLAVE);
}
