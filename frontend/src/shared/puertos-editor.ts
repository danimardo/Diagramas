// Puertos de 004 (búsqueda, reglas y correcciones). Van aparte para que cada
// funcionalidad tenga sus dobles. El editor usa además los de 002.
import { getContext, setContext } from "svelte";
import type { BusquedaProgresoEvento, ConsultaBusquedaDTO, Correccion, ReglaCalidad, ResultadoBusqueda } from "./contratos-editor";

export interface PuertosEditor {
  busqueda: {
    buscar(c: ConsultaBusquedaDTO): Promise<{ operacionId: string }>;
    resultado(operacionId: string): Promise<ResultadoBusqueda>;
    cancelar(operacionId: string): Promise<void>;
    alProgreso(cb: (e: BusquedaProgresoEvento) => void): () => void;
  };
  reglas: {
    listar(lenguaje: string): Promise<ReglaCalidad[]>;
    activar(lenguaje: string, codigo: string, activa: boolean): Promise<ReglaCalidad>;
  };
  correcciones: {
    proponer(documentoId: string, revision: number, codigos?: string[]): Promise<Correccion[]>;
    aplicar(documentoId: string, revision: number, correcciones: string[]): Promise<{ revision: number }>;
  };
}

const CLAVE = Symbol("puertos-editor");

export function fijarPuertosEditor(p: PuertosEditor): void {
  setContext(CLAVE, p);
}

export function usarPuertosEditor(): PuertosEditor {
  const p = getContext<PuertosEditor | undefined>(CLAVE);
  if (!p) throw new Error("Puertos de editor sin fijar");
  return p;
}
