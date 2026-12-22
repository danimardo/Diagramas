// Adaptador de los bindings de 006 (único punto que los importa, ARCHITECTURE).
import { ModeloService } from "../../bindings/diagramas/services";
import type { VistaGuardadaDTO as VistaBinding } from "../../bindings/diagramas/services/models";
import * as c from "../shared/contratos-modelo";
import type { PuertosModelo } from "../shared/puertos-modelo";
import { llamar } from "./wails-espacio";

// Go valida la forma completa (VAL-002); el adaptador solo ajusta tipos que los bindings
// generan sin `undefined` explícito (exactOptionalPropertyTypes).
export function crearPuertosModeloWails(): PuertosModelo {
  return {
    sugerencias: (documentoId, revision) => llamar(ModeloService.Sugerencias({ documentoId, revision }), c.sugerenciasDTO),
    decidir: (documentoId, id, decision) => llamar(ModeloService.DecidirSugerencia({ documentoId, id, decision }), c.sugerenciaDTO),
    detalle: (documentoId, revision) => llamar(ModeloService.DetalleTablas({ documentoId, revision }), c.tablasDetalleDTO),
    logicas: (documentoId, revision) => llamar(ModeloService.RelacionesLogicas({ documentoId, revision }), c.relacionesLogicasDTO),
    explorar: (documentoId, revision, e) => llamar(ModeloService.Explorar({ documentoId, revision, ...e }), c.exploracionPreviaDTO),
    vistas: (documentoId, revision) => llamar(ModeloService.Vistas({ documentoId, revision }), c.vistasResumenDTO),
    vistasGuardadas: (documentoId) => llamar(ModeloService.VistasGuardadas({ documentoId }), c.vistasNombreDTO),
    guardarVista: (v) => llamar(ModeloService.GuardarVista(v as unknown as VistaBinding), c.vistaIdDTO),
    renombrarVista: (documentoId, vistaId, nombre) => llamar(ModeloService.RenombrarVista({ documentoId, vistaId, nombre }), null),
    borrarVista: (documentoId, vistaId) => llamar(ModeloService.BorrarVista({ documentoId, vistaId }), null),
    abrirVista: (documentoId, revision, vistaId) => llamar(ModeloService.AbrirVista({ documentoId, revision, vistaId }), c.vistaGuardadaDTO),
    diferencias: (documentoId, revision, vistaId) => llamar(ModeloService.DiferenciasVista({ documentoId, revision, vistaId }), c.diferenciasVistaDTO),
    aceptarDiferencias: (documentoId, revision, vistaId) => llamar(ModeloService.AceptarDiferenciasVista({ documentoId, revision, vistaId }), c.vistaGuardadaDTO),
  };
}
