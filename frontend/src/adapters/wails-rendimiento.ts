// Adaptador de los bindings de 017 (único punto que los importa, ARCHITECTURE).
import { RendimientoService } from "../../bindings/diagramas/services";
import { RendimientoModo } from "../../bindings/events";
import { modoRendimientoDTO, modoRendimientoEventoDTO } from "../shared/contratos-rendimiento";
import type { PuertosRendimiento } from "../shared/puertos-rendimiento";
import { llamar, oir } from "./wails-espacio";

export function crearPuertosRendimientoWails(): PuertosRendimiento {
  return {
    estado: (documentoId) => llamar(RendimientoService.Estado(documentoId), modoRendimientoDTO),
    muestras: (documentoId, muestras) => llamar(RendimientoService.Muestras(documentoId, muestras), modoRendimientoDTO),
    alCambiar: (cb) => oir(RendimientoModo, modoRendimientoEventoDTO, cb),
  };
}
