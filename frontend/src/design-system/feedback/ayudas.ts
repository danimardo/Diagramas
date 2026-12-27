// Frases de ayuda de los botones propios del sistema de diseño. El sistema no
// tiene textos: la aplicación los aporta, ya traducidos.
import { getContext, setContext } from "svelte";

export interface AyudasSistema {
  cerrarDialogo?: string;
  cerrarAviso?: string;
}

const CLAVE = Symbol("diagramas:ayudas-sistema");

/** `leer` se consulta al dibujar, así que sigue el idioma vigente. */
export const fijarAyudasSistema = (leer: () => AyudasSistema): void => void setContext(CLAVE, leer);
export const usarAyudasSistema = (): (() => AyudasSistema) => getContext<(() => AyudasSistema) | undefined>(CLAVE) ?? (() => ({}));
