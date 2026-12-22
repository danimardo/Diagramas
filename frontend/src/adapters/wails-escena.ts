// Adaptador de los bindings de 003 (único punto que los importa, ARCHITECTURE).
import { RenderizadoService } from "../../bindings/diagramas/services";
import { EscenaLista } from "../../bindings/events";
import * as c from "../shared/contratos-escena";
import type { PuertosEscena } from "../shared/puertos-escena";
import { llamar, oir } from "./wails-espacio";

export function crearPuertosEscenaWails(): PuertosEscena {
  return {
    solicitar: (s) => llamar(RenderizadoService.Solicitar(s), c.operacionDTO),
    resultado: (operacionId) => llamar(RenderizadoService.Resultado({ operacionId }), c.resultadoEscenaDTO),
    cancelar: (operacionId) => llamar(RenderizadoService.Cancelar({ operacionId }), null),
    alEscenaLista: (cb) => oir(EscenaLista, c.escenaListaEventoDTO, cb),
  };
}
