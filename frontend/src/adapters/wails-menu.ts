// Adaptador de la barra de menú nativa (001 T053): único punto que importa sus bindings.
import { AplicacionService } from "../../bindings/diagramas/services";
import { MenuAccion } from "../../bindings/events";
import { menuAccionEventoDTO } from "../shared/contratos-menu";
import type { PuertosMenu } from "../shared/puertos-menu";
import { llamar, oir } from "./wails-espacio";

export function crearPuertosMenuWails(): PuertosMenu {
  return {
    fijarEtiquetas: (etiquetas) => llamar(AplicacionService.FijarMenu(etiquetas), null).then(() => undefined),
    fijarHabilitadas: (acciones) => llamar(AplicacionService.FijarMenuHabilitado(acciones), null).then(() => undefined),
    salir: () => llamar(AplicacionService.Salir(), null).then(() => undefined),
    alAccion: (cb) => oir(MenuAccion, menuAccionEventoDTO, (e) => cb(e.accion)),
  };
}
