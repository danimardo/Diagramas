// Adaptador de VentanaLienzoService (005 T012): único punto que importa sus bindings.
import { VentanaLienzoService } from "../../bindings/diagramas/services";
import { LienzoComplemento, LienzoVentana, ModeloVista } from "../../bindings/events";
import { resultadoEscenaDTO } from "../shared/contratos-escena";
import { complementoCambioDTO, ventanaLienzoDTO, vistaCambioDTO } from "../shared/contratos-ventana-lienzo";
import type { PuertosVentanaLienzo } from "../shared/puertos-ventana-lienzo";
import { llamar, oir } from "./wails-espacio";

export function crearPuertosVentanaLienzoWails(): PuertosVentanaLienzo {
  return {
    estado: () => llamar(VentanaLienzoService.Estado(), ventanaLienzoDTO),
    abrir: (titulo) => llamar(VentanaLienzoService.Abrir({ titulo }), null).then(() => undefined),
    cerrar: () => llamar(VentanaLienzoService.Cerrar(), null).then(() => undefined),
    fijarDocumento: (documentoId) => llamar(VentanaLienzoService.FijarDocumento(documentoId), null).then(() => undefined),
    fijarSeleccion: (documentoId, elementos, origen) => llamar(VentanaLienzoService.FijarSeleccion({ documentoId, elementos, origen }), null).then(() => undefined),
    escena: (documentoId) => llamar(VentanaLienzoService.Escena(documentoId), resultadoEscenaDTO),
    alCambiar: (cb) => oir(LienzoVentana, ventanaLienzoDTO, cb),
    alCambiarComplemento: (cb) => oir(LienzoComplemento, complementoCambioDTO, cb),
    alCambiarVista: (cb) => oir(ModeloVista, vistaCambioDTO, cb),
  };
}
