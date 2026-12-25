// Adaptador de 014: único punto que importa los bindings de ingeniería
// inversa y avisos. Valida con Zod cada respuesta y evento.
import { z } from "zod";
import { AvisosService, IngenieriaInversaService } from "../../bindings/diagramas/services";
import { AvisoAbrirComparacion, AvisosCambio, ComprobacionEstado } from "../../bindings/events";
import * as c from "../shared/contratos-ingenieria";
import type { PuertosIngenieria } from "../shared/puertos-ingenieria";
import { llamar, oir } from "./wails-espacio";

export function crearPuertosIngenieriaWails(): PuertosIngenieria {
  return {
    inversa: {
      explorar: (proyectoId, conexionId) => llamar(IngenieriaInversaService.Explorar({ proyectoId, conexionId }), c.arbolDTO),
      proponer: (proyectoId, conexionId, p) =>
        llamar(
          IngenieriaInversaService.Proponer({
            proyectoId,
            conexionId,
            perfil: { esquemas: p.esquemas ?? [], exclusiones: p.exclusiones ?? [], sentido: p.sentido ?? "", profundidad: p.profundidad ?? 0 },
          }),
          c.propuestaDTO,
        ),
      confirmar: (propuestaId, conservarDefiniciones) => llamar(IngenieriaInversaService.Confirmar({ propuestaId, conservarDefiniciones }), c.resultadoImportacionDTO),
      comparar: (documentoId) => llamar(IngenieriaInversaService.Comparar({ documentoId }), c.comparacionDTO),
      definiciones: (documentoId) => llamar(IngenieriaInversaService.Definiciones({ documentoId }), c.definicionesDTO),
      vistasBase: (documentoId) => llamar(IngenieriaInversaService.VistasBase({ documentoId }), z.array(c.vistaBaseDTO)),
      linaje: (documentoId, objetoId, sentido, profundidad) => llamar(IngenieriaInversaService.Linaje({ documentoId, objetoId, sentido, profundidad }), c.grafoLinajeDTO),
      retirarDefiniciones: (documentoId) => llamar(IngenieriaInversaService.RetirarDefiniciones({ documentoId }), c.definicionesDTO),
      aplicar: (a) => llamar(IngenieriaInversaService.AplicarDiferencias(a), c.aplicacionDTO),
      programar: (proyectoId, conexionId, p) =>
        llamar(IngenieriaInversaService.Programar({ proyectoId, conexionId, intervaloMinutos: p.intervaloMinutos ?? 0, zona: p.zona ?? "", alAbrir: p.alAbrir ?? false, produccion: p.produccion ?? false }), c.programacionEstadoDTO),
      pausar: (proyectoId, conexionId) => llamar(IngenieriaInversaService.Pausar({ proyectoId, conexionId }), c.programacionEstadoDTO),
      reanudar: (proyectoId, conexionId) => llamar(IngenieriaInversaService.Reanudar({ proyectoId, conexionId }), c.programacionEstadoDTO),
      alComprobar: (cb) => oir(ComprobacionEstado, c.comprobacionEstadoDTO, cb),
    },
    avisos: {
      listar: (f) => llamar(AvisosService.Listar({ proyectoId: f.proyectoId ?? "", conexionId: "", estado: f.estado ?? "", importancia: "" }), z.array(c.avisoDTO)),
      resolver: (id, motivo) => llamar(AvisosService.Resolver({ id, motivo }), null),
      descartar: (id, modo, hasta, motivo) => llamar(AvisosService.Descartar({ id, modo, hasta: hasta ?? "", motivo: motivo ?? "" }), null),
      reglas: (proyectoId) => llamar(AvisosService.Reglas({ proyectoId }), z.array(c.reglaDTO)),
      guardarRegla: (r) =>
        llamar(AvisosService.GuardarRegla({ id: r.id ?? "", proyectoId: r.proyectoId, ambito: r.ambito, objetivo: r.objetivo ?? "", tipoCambio: r.tipoCambio ?? "", importancia: r.importancia, prioridad: r.prioridad ?? 0 }), null),
      borrarRegla: (proyectoId, id) => llamar(AvisosService.BorrarRegla({ proyectoId, id }), null),
      exclusiones: (proyectoId) => llamar(AvisosService.Exclusiones({ proyectoId }), z.array(c.exclusionDTO)),
      borrarExclusion: (proyectoId, id) => llamar(AvisosService.BorrarExclusion({ proyectoId, id }), null),
      recordatorios: () => llamar(AvisosService.ConfiguracionRecordatorios(), z.array(c.recordatorioDTO)),
      configurarRecordatorio: (r) => llamar(AvisosService.ConfigurarRecordatorio(r), null),
      alCambiar: (cb) => oir(AvisosCambio, c.contadoresDTO, cb),
      alAbrirComparacion: (cb) => oir(AvisoAbrirComparacion, c.abrirComparacionDTO, cb),
    },
  };
}
