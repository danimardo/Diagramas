// Adaptador de los bindings de 005 (único punto que los importa, ARCHITECTURE).
import { ComplementoService, DistribucionService } from "../../bindings/diagramas/services";
import type { AplicarCambiosVisualesDTO as AplicarBinding, GuardarEstilosDTO as GuardarBinding } from "../../bindings/diagramas/services/models";
import * as c from "../shared/contratos-lienzo";
import { operacionDTO } from "../shared/contratos-escena";
import type { PuertosLienzo } from "../shared/puertos-lienzo";
import { llamar } from "./wails-espacio";

// Los DTO de los bindings no admiten undefined explícito (exactOptionalPropertyTypes); Go valida
// la forma completa (VAL-002), así que el adaptador solo ajusta el tipo.
export function crearPuertosLienzoWails(): PuertosLienzo {
  return {
    obtener: (documentoId, vistaId) => llamar(ComplementoService.Obtener({ documentoId, ...(vistaId ? { vistaId } : {}) }), c.complementoDTO),
    aplicar: (x) => llamar(ComplementoService.AplicarCambiosVisuales(x as unknown as AplicarBinding), c.revisionVisualDTO),
    resolver: (documentoId, elementoId, vistaId) =>
      llamar(ComplementoService.ResolverEstilo({ documentoId, elementoId, ...(vistaId ? { vistaId } : {}) }), c.valoresResueltosDTO),
    quitarAjuste: (documentoId, elementoId, propiedad, vistaId) =>
      llamar(ComplementoService.QuitarAjuste({ documentoId, elementoId, propiedad, ...(vistaId ? { vistaId } : {}) }), c.revisionVisualDTO),
    estilos: (documentoId) => llamar(ComplementoService.Estilos({ documentoId }), c.estilosDTO),
    guardarEstilos: (x) => llamar(ComplementoService.GuardarEstilos(x as unknown as GuardarBinding), c.estilosDTO),
    deshacer: (documentoId) => llamar(ComplementoService.Deshacer({ documentoId }), c.revisionVisualDTO),
    rehacer: (documentoId) => llamar(ComplementoService.Rehacer({ documentoId }), c.revisionVisualDTO),
    distribuir: (s) => llamar(DistribucionService.Distribuir(s), operacionDTO),
    resultadoDistribucion: (operacionId) => llamar(DistribucionService.Resultado({ operacionId }), c.resultadoDistribucionDTO),
    aplicarDistribucion: (operacionId) => llamar(DistribucionService.Aplicar({ operacionId }), c.revisionVisualDTO),
    cancelarDistribucion: (operacionId) => llamar(DistribucionService.Cancelar({ operacionId }), null),
  };
}
