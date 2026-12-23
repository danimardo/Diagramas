// Adaptador de 010 (único punto que importa los bindings, ARCHITECTURE):
// edición bidireccional e historial compartido.
import { EdicionService, HistorialService } from "../../bindings/diagramas/services";
import type { OperacionGraficaDTO } from "../../bindings/diagramas/services/models";
import * as c from "../shared/contratos-edicion";
import type { PuertosEdicion } from "../shared/puertos-edicion";
import { llamar } from "./wails-espacio";

export function crearPuertosEdicionWails(): PuertosEdicion {
  return {
    capacidades: (documentoId) => llamar(EdicionService.Capacidades({ documentoId }), c.capacidadesDTO),
    proponer: (op) => llamar(EdicionService.Proponer(op as OperacionGraficaDTO), c.propuestaEdicionDTO),
    renombrar: (r) => llamar(EdicionService.Renombrar(r), c.propuestaEdicionDTO),
    aplicar: (propuestaId, s) =>
      llamar(EdicionService.Aplicar({ propuestaId, ...(s?.ocurrencias ? { ocurrencias: s.ocurrencias } : {}), ...(s?.grupos ? { grupos: s.grupos } : {}), ...(s?.confirmarAfectadas ? { confirmarAfectadas: true } : {}) }), c.aplicacionDTO),
    descartar: (propuestaId) => llamar(EdicionService.Descartar({ propuestaId }), null),
    deshacerOperacion: (operacionId) => llamar(EdicionService.DeshacerOperacion({ operacionId }), c.aplicacionDTO),
    historial: {
      entradas: (documentoId) => llamar(HistorialService.Entradas({ documentoId }), c.entradasHistorialDTO),
      puntos: (documentoId) => llamar(HistorialService.Puntos({ documentoId }), c.puntosDTO),
      previsualizar: (puntoId) => llamar(HistorialService.Previsualizar({ puntoId }), c.previsualizacionEntradaDTO),
      restaurar: (puntoId) => llamar(HistorialService.Restaurar({ puntoId }), c.revisionDTO),
      crearPunto: (documentoId) => llamar(HistorialService.CrearPunto({ documentoId }), c.puntoDTO),
    },
  };
}
