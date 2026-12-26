// Adaptador de 015: único punto que importa los bindings de comparación y
// migraciones. Valida con Zod cada respuesta y evento.
import { ComparacionService, MigracionesService } from "../../bindings/diagramas/services";
import { SimulacionProgreso } from "../../bindings/events";
import * as c from "../shared/contratos-migraciones";
import type { PuertosMigraciones } from "../shared/puertos-migraciones";
import { llamar, oir } from "./wails-espacio";

export function crearPuertosMigracionesWails(): PuertosMigraciones {
  return {
    comparacion: {
      comparar: (proyectoId, origen, destino, base) => llamar(ComparacionService.Comparar({ proyectoId, origen, destino, ...(base ? { base } : {}) } as never), c.comparacionCmpDTO),
      compararVistas: (proyectoId, documentoId, vistaA, vistaB, ruta) =>
        llamar(ComparacionService.CompararVistas({ proyectoId, documentoId, vistaA, vistaB, ...(ruta ? { ruta } : {}) }), c.comparacionCmpDTO),
      resolver: (comparacionId, conflictos, resolucion, manual) => llamar(ComparacionService.Resolver({ comparacionId, conflictos, resolucion, manual: manual ?? "" }), c.comparacionCmpDTO),
      proponerModelo: (comparacionId) => llamar(ComparacionService.ProponerModelo({ comparacionId }), c.propuestaModeloDTO),
      aplicarModelo: (propuestaId) => llamar(ComparacionService.AplicarModelo({ propuestaId }), c.actualizacionModeloDTO),
      descartarModelo: (propuestaId) => llamar(ComparacionService.DescartarModelo({ propuestaId }), null),
      deshacerModelo: (operacionId) => llamar(ComparacionService.DeshacerModelo({ operacionId }), null),
      guardar: (proyectoId, comparacionId, nombre) => llamar(ComparacionService.Guardar({ proyectoId, comparacionId, nombre }), c.resumenGuardadaDTO),
      guardadas: (proyectoId) => llamar(ComparacionService.Guardadas({ proyectoId }), c.resumenGuardadasDTO),
      abrir: (proyectoId, id) => llamar(ComparacionService.Abrir({ proyectoId, id }), c.comparacionGuardadaDTO),
      correspondencias: (x) => llamar(ComparacionService.Correspondencias(x), c.resultadoCorrespondenciasDTO),
      vincular: (proyectoId, conjuntoId, modo, origenes) => llamar(ComparacionService.Vincular({ proyectoId, conjuntoId, modo, ...(origenes ? { origenes } : {}) }), c.conjuntoDTO),
      publicar: (proyectoId, conjuntoId, origen) => llamar(ComparacionService.Publicar({ proyectoId, conjuntoId, origen }), c.conjuntoDTO),
      exportar: (proyectoId, conjuntoId, ruta) => llamar(ComparacionService.Exportar({ proyectoId, conjuntoId, ruta }), null),
      importar: (proyectoId, comparacionId, ruta, ubicacion) => llamar(ComparacionService.Importar({ proyectoId, comparacionId, ruta, ubicacion }), c.conjuntoDTO),
    },
    migraciones: {
      preparar: (proyectoId, comparacionId, motor, version) => llamar(MigracionesService.Preparar({ proyectoId, comparacionId, motor, version }), c.migracionDTO),
      configurar: (proyectoId, migracionId, cfg) => llamar(MigracionesService.Configurar({ proyectoId, migracionId, ...cfg } as never), c.migracionDTO),
      simular: async (proyectoId, migracionId) => (await llamar(MigracionesService.Simular({ proyectoId, migracionId }), c.tareaSimulacionDTO)).tareaId,
      cancelarSimulacion: (tareaId) => llamar(MigracionesService.CancelarSimulacion({ tareaId }), null),
      obtener: (proyectoId, migracionId) => llamar(MigracionesService.Obtener({ proyectoId, migracionId }), c.migracionDTO),
      descartarSimulacion: (proyectoId, migracionId) => llamar(MigracionesService.DescartarSimulacion({ proyectoId, migracionId }), c.migracionDTO),
      generar: (proyectoId, migracionId, ruta) => llamar(MigracionesService.Generar({ proyectoId, migracionId, ruta }), c.conjuntoGeneradoDTO),
      alProgreso: (cb) => oir(SimulacionProgreso, c.progresoSimulacionDTO, cb),
    },
  };
}
