// 005 · Zoom y desplazamiento del lienzo de cada documento (002 RF-006 y
// RF-016). La composición aporta el almacén; sin él (arneses y la ventana del
// lienzo) los motores se comportan como siempre.
import { getContext, setContext } from "svelte";

export interface VistaLienzo {
  x: number;
  y: number;
  zoom: number;
}

export interface MemoriaVistas {
  vistaLienzo(documentoId: string): VistaLienzo | undefined;
  recordarLienzo(documentoId: string, vista: VistaLienzo): void;
}

const CLAVE = Symbol("diagramas:vista-lienzo");

export const fijarMemoriaVistas = (m: MemoriaVistas): void => void setContext(CLAVE, m);
export const usarMemoriaVistas = (): MemoriaVistas | undefined => getContext<MemoriaVistas | undefined>(CLAVE);
