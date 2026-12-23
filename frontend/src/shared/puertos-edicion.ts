// Puertos de 010: edición bidireccional e historial compartido. Van aparte
// para que la funcionalidad tenga sus dobles.
import { getContext, setContext } from "svelte";
import type {
  AplicacionDTO,
  CapacidadDTO,
  EntradaHistorialDTO,
  OperacionGraficaEntrada,
  PrevisualizacionEntradaDTO,
  PuntoDTO,
  PropuestaEdicionDTO,
  RenombrarEntrada,
  RevisionDTO,
  SeleccionAplicar,
} from "./contratos-edicion";

export interface PuertosEdicion {
  capacidades(documentoId: string): Promise<CapacidadDTO[]>;
  proponer(op: OperacionGraficaEntrada): Promise<PropuestaEdicionDTO>;
  renombrar(r: RenombrarEntrada): Promise<PropuestaEdicionDTO>;
  aplicar(propuestaId: string, seleccion?: SeleccionAplicar): Promise<AplicacionDTO>;
  descartar(propuestaId: string): Promise<void>;
  deshacerOperacion(operacionId: string): Promise<AplicacionDTO>;
  historial: {
    entradas(documentoId: string): Promise<EntradaHistorialDTO[]>;
    /** Puntos recuperables del documento (manuales y previos a una operación). */
    puntos(documentoId: string): Promise<PuntoDTO[]>;
    previsualizar(puntoId: string): Promise<PrevisualizacionEntradaDTO>;
    restaurar(puntoId: string): Promise<RevisionDTO>;
    /** Punto manual con el texto vigente (002 RF-010). */
    crearPunto(documentoId: string): Promise<PuntoDTO>;
  };
}

const CLAVE = Symbol("puertos-edicion");

export function fijarPuertosEdicion(p: PuertosEdicion): void {
  setContext(CLAVE, p);
}

/** Puertos de la edición; undefined si la ventana no los fijó (arnés aislado). */
export function usarPuertosEdicion(): PuertosEdicion | undefined {
  return getContext<PuertosEdicion | undefined>(CLAVE);
}
