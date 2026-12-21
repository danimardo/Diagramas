// Puerto de 009: capacidades de edición gráfica del documento, con su familia.
import { getContext, setContext } from "svelte";
import type { CapacidadDTO } from "./contratos-mermaid";

export interface PuertosMermaid {
  capacidades(documentoId: string): Promise<CapacidadDTO[]>;
}

const CLAVE = Symbol("puertos-mermaid");

export function fijarPuertosMermaid(p: PuertosMermaid): void {
  setContext(CLAVE, p);
}

export function usarPuertosMermaid(): PuertosMermaid | undefined {
  return getContext<PuertosMermaid | undefined>(CLAVE);
}
