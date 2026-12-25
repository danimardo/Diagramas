// Adaptador de 011: único punto que importa los bindings de exportación e
// importación. Valida con Zod cada respuesta y cada evento.
import { z } from "zod";
import { ExportacionService, ImportacionService } from "../../bindings/diagramas/services";
import { ExportacionProgreso } from "../../bindings/events";
import { documentoDTO } from "../shared/contratos-espacio";
import * as c from "../shared/contratos-intercambio";
import type { PuertosIntercambio } from "../shared/puertos-intercambio";
import { llamar, oir } from "./wails-espacio";

const avisosDDL = z.array(z.object({ codigo: z.string(), parametros: z.record(z.string(), z.string()).nullish().transform((v) => v ?? undefined) })).nullable().transform((v) => v ?? []);
const textos = z.array(z.string()).nullable().transform((v) => v ?? []);

// Los bindings no admiten claves opcionales con valor undefined.
const aPerfil = (p: c.PerfilDTO) => JSON.parse(JSON.stringify(p)) as Parameters<typeof ExportacionService.GuardarPerfil>[0]["perfil"];

const aSolicitud = (s: c.SolicitudExportacion) => JSON.parse(JSON.stringify(s)) as Parameters<typeof ExportacionService.Planificar>[0];
const aOpciones = (o: c.OpcionesExportacion) => JSON.parse(JSON.stringify(o)) as Parameters<typeof ExportacionService.Dimensiones>[0]["opciones"];

export function crearPuertosIntercambioWails(): PuertosIntercambio {
  return {
    exportacion: {
      planificar: (s) => llamar(ExportacionService.Planificar(aSolicitud(s)), c.planExportacionDTO),
      exportar: (planId, confirmaciones) => llamar(ExportacionService.Exportar({ planId, confirmaciones }), c.tareaExportacionDTO),
      previsualizar: (proyectoId, documentoId, pagina, ancho, opciones) =>
        llamar(ExportacionService.Previsualizar({ proyectoId, documentoId, pagina, ancho, opciones: aOpciones(opciones) }), c.paginaPrevisualizadaDTO),
      dimensiones: (proyectoId, documentoId, opciones) => llamar(ExportacionService.Dimensiones({ proyectoId, documentoId, opciones: aOpciones(opciones) }), c.dimensionesImagenDTO),
      perfiles: (proyectoId) => llamar(ExportacionService.Perfiles({ proyectoId }), c.perfilDTO.array().nullable().transform((v) => v ?? [])),
      seleccion: (proyectoId, perfil) => llamar(ExportacionService.Seleccion({ proyectoId, perfil: aPerfil(perfil) }), c.seleccionPerfilDTO),
      guardarPerfil: (proyectoId, perfil) => llamar(ExportacionService.GuardarPerfil({ proyectoId, perfil: aPerfil(perfil) }), null),
      borrarPerfil: (proyectoId, nombre) => llamar(ExportacionService.BorrarPerfil({ proyectoId, nombre }), null),
      plantillas: () => llamar(ExportacionService.Plantillas(), c.plantillaDTO.array().nullable().transform((v) => v ?? [])),
      alProgreso: (cb) => oir(ExportacionProgreso, c.progresoExportacionDTO, cb),
    },
    importacion: {
      analizar: (ruta, dialecto) => llamar(ImportacionService.Analizar({ ruta, ...(dialecto ? { dialecto } : {}) }), c.propuestaImportacionDTO),
      confirmar: (propuestaId, seleccion) => llamar(ImportacionService.Confirmar({ propuestaId, seleccion }), documentoDTO),
      exportarDDL: (documentoId, dialecto, ruta) => llamar(ImportacionService.ExportarDDL({ documentoId, dialecto, ruta }), avisosDDL),
      exportarDrawio: (documentoId, ruta) => llamar(ImportacionService.ExportarDrawio({ documentoId, ruta }), textos),
    },
  };
}
