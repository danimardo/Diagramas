// Adaptador de los bindings de 004 (único punto que los importa, ARCHITECTURE).
// Valida cada respuesta con Zod y convierte los rechazos en FalloDominio.
import { BusquedaService, CorreccionesService, ReglasService } from "../../bindings/diagramas/services";
import { BusquedaProgreso } from "../../bindings/events";
import * as c from "../shared/contratos-editor";
import type { PuertosEditor } from "../shared/puertos-editor";
import { llamar, oir } from "./wails-espacio";

export function crearPuertosEditorWails(): PuertosEditor {
  return {
    busqueda: {
      buscar: (q) =>
        llamar(
          BusquedaService.Buscar({
            texto: q.texto, modo: q.modo, ambito: q.ambito, exacta: q.exacta ?? false, mayusculas: q.mayusculas ?? false,
            regex: q.regex ?? false, tipos: q.tipos ?? [], ...(q.documentoId ? { documentoId: q.documentoId } : {}),
          }),
          c.operacionBusquedaDTO,
        ),
      resultado: (operacionId) => llamar(BusquedaService.Resultado({ operacionId }), c.resultadoBusquedaDTO),
      cancelar: (operacionId) => llamar(BusquedaService.Cancelar({ operacionId }), null),
      alProgreso: (cb) => oir(BusquedaProgreso, c.busquedaProgresoEventoDTO, cb),
    },
    reglas: {
      listar: (lenguaje) => llamar(ReglasService.Listar({ lenguaje }), c.reglaCalidadDTO.array().nullable()).then((r) => r ?? []),
      activar: (lenguaje, codigo, activa) => llamar(ReglasService.Activar({ lenguaje, codigo, activa }), c.reglaCalidadDTO),
    },
    correcciones: {
      proponer: (documentoId, revision, codigos) =>
        llamar(CorreccionesService.Proponer({ documentoId, revision, codigos: codigos ?? [] }), c.correccionDTO.array().nullable()).then((r) => r ?? []),
      aplicar: (documentoId, revision, correcciones) => llamar(CorreccionesService.Aplicar({ documentoId, revision, correcciones }), c.revisionAplicadaDTO),
    },
  };
}
