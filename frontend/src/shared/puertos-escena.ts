// Puertos de 003 (escena). Van aparte para que cada funcionalidad tenga sus dobles.
import { getContext, setContext } from "svelte";
import type { EscenaListaEvento, ResultadoEscenaDTO, SolicitudEscenaDTO } from "./contratos-escena";

export interface PuertosEscena {
  solicitar(s: SolicitudEscenaDTO): Promise<{ operacionId: string }>;
  resultado(operacionId: string): Promise<ResultadoEscenaDTO>;
  cancelar(operacionId: string): Promise<void>;
  alEscenaLista(cb: (e: EscenaListaEvento) => void): () => void;
}

const CLAVE = Symbol("puertos-escena");

export function fijarPuertosEscena(p: PuertosEscena): void {
  setContext(CLAVE, p);
}

export function usarPuertosEscena(): PuertosEscena {
  const p = getContext<PuertosEscena | undefined>(CLAVE);
  if (!p) throw new Error("Puertos de escena sin fijar");
  return p;
}
