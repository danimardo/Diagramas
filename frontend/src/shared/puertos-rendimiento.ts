// Puerto de 017: modo de rendimiento por documento. La regla vive en Go; la
// interfaz solo envía muestras y pinta el estado.
import type { ModoRendimiento, ModoRendimientoEvento, MuestraFps } from "./contratos-rendimiento";

export interface PuertosRendimiento {
  estado(documentoId: string): Promise<ModoRendimiento>;
  muestras(documentoId: string, muestras: MuestraFps[]): Promise<ModoRendimiento>;
  alCambiar(cb: (d: ModoRendimientoEvento) => void): () => void;
}
