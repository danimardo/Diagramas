// Adaptador de 016: único punto que importa los bindings de diagnóstico,
// política y actualización. Valida con Zod cada respuesta y evento.
import { Dialogs } from "@wailsio/runtime";
import { ActualizacionService, DiagnosticoService, PoliticaService } from "../../bindings/diagramas/services";
import { ActualizacionEstado, PoliticaEstado } from "../../bindings/events";
import * as c from "../shared/contratos-distribucion";
import type { PuertosDistribucion } from "../shared/puertos-distribucion";
import { llamar, oir } from "./wails-espacio";

async function rutaPaquete(): Promise<string | null> {
  try {
    const r = await Dialogs.SaveFile({ Title: "Diagnóstico", Filename: "diagramas-diagnostico.zip", Filters: [{ DisplayName: "ZIP", Pattern: "*.zip" }] });
    return r ? r : null;
  } catch {
    return null; // cancelado o sin diálogos nativos (server build)
  }
}

export function crearPuertosDistribucionWails(): PuertosDistribucion {
  return {
    acercaDe: () => llamar(DiagnosticoService.AcercaDe(), c.acercaDeDTO),
    diagnostico: {
      registros: (f) => llamar(DiagnosticoService.Registros({ niveles: f.niveles ?? [], codigo: f.codigo ?? "", desde: "", hasta: "", pagina: f.pagina ?? 0, tamano: f.tamano ?? 0 }), c.registrosDTO),
      vistaPrevia: () => llamar(DiagnosticoService.VistaPreviaPaquete(), c.paqueteDTO),
      guardarPaquete: async () => {
        const ruta = await rutaPaquete();
        if (!ruta) return false;
        await llamar(DiagnosticoService.GenerarPaquete(ruta), null);
        return true;
      },
    },
    politica: {
      estado: () => llamar(PoliticaService.Estado(), c.estadoPoliticaDTO),
      alCambiar: (cb) => oir(PoliticaEstado, c.estadoPoliticaDTO, cb),
    },
    actualizacion: {
      estado: () => llamar(ActualizacionService.Estado(), c.estadoActualizacionDTO),
      alCambiar: (cb) => oir(ActualizacionEstado, c.estadoActualizacionDTO, cb),
      avisoRestauracion: () => llamar(ActualizacionService.AvisoRestauracion(), c.avisoRestauracionDTO),
      buscar: () => llamar(ActualizacionService.Buscar(), null),
      descargar: () => llamar(ActualizacionService.Descargar(), null),
      cancelar: () => llamar(ActualizacionService.Cancelar(), null),
      instalar: () => llamar(ActualizacionService.Instalar(), null),
    },
  };
}
