// Puertos de 007: conversión de secuencias entre sintaxis.
import { getContext, setContext } from "svelte";
import type { InformeConversionDTO, MotorPlantUMLDTO } from "./contratos-conversion";
import type { DocumentoDTO } from "./contratos-espacio";

export interface PuertosConversion {
  previsualizar(documentoId: string, revision: number, destino: string): Promise<InformeConversionDTO>;
  crear(documentoId: string, revision: number, destino: string, huella?: string): Promise<DocumentoDTO>;
  /** Motor PlantUML oficial opcional (RF-110): se configura solo en este equipo. */
  motor: {
    estado(): Promise<MotorPlantUMLDTO>;
    configurar(javaRuta: string, motorRuta: string): Promise<MotorPlantUMLDTO>;
  };
}

const CLAVE = Symbol("puertos-conversion");

export function fijarPuertosConversion(p: PuertosConversion): void {
  setContext(CLAVE, p);
}

/** Puertos de la conversión; undefined si la ventana no los fijó (arnés aislado). */
export function usarPuertosConversion(): PuertosConversion | undefined {
  return getContext<PuertosConversion | undefined>(CLAVE);
}
