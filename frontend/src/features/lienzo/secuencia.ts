// 005 · Reglas de dibujo de una secuencia, sin biblioteca: orden de capas,
// contenedores sin relleno y puntas de los mensajes. internal/export/secuencia.go
// aplica las mismas al exportar.
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { Lenguaje } from "./extensiones";

interface Punto {
  x: number;
  y: number;
}

const LINEA_DE_VIDA = "linea-de-vida";

/** Mermaid delega sus secuencias en 007: la escena, y no la sintaxis, decide el motor. */
export function lenguajeDeDibujo(lenguaje: Lenguaje | undefined, escena: Pick<EscenaDTO, "elementos">): Lenguaje | undefined {
  return lenguaje === "mermaid" && escena.elementos.some((e) => e.tipo === LINEA_DE_VIDA) ? "secuencias" : lenguaje;
}

/** Zoom inicial mínimo: una secuencia larga empieza arriba y legible en vez de caber entera e ilegible. */
const ZOOM_LEGIBLE = 0.5;
export function zoomInicial(escena: { ancho: number; alto: number }, vista: { ancho: number; alto: number }): number {
  const cabe = Math.min((vista.ancho - 40) / Math.max(escena.ancho, 1), (vista.alto - 40) / Math.max(escena.alto, 1));
  return Math.min(1, Math.max(ZOOM_LEGIBLE, cabe));
}

export interface Extension {
  x0: number;
  y0: number;
  x1: number;
  y1: number;
}

export function seCruzan(a: Extension, b: Extension): boolean {
  return a.x0 <= b.x1 && b.x0 <= a.x1 && a.y0 <= b.y1 && b.y0 <= a.y1;
}

export type FormaSecuencia = "contenedor" | "linea" | "texto" | "bloque";

export function formaDe(tipo: string): FormaSecuencia {
  if (tipo === "caja" || (tipo.startsWith("fragmento-") && tipo !== "fragmento-ref")) return "contenedor";
  if (tipo === LINEA_DE_VIDA || tipo === "rama") return "linea";
  if (tipo === "etiqueta-mensaje") return "texto";
  return "bloque";
}

/** Capa de un elemento; los mensajes van en la 3, entre las activaciones y los textos. */
export const CAPA_MENSAJES = 3;
export function capaDe(tipo: string): number {
  if (tipo === "caja") return 0;
  if (formaDe(tipo) === "contenedor" || tipo === "rama") return 1;
  if (tipo === LINEA_DE_VIDA) return 1;
  if (tipo === "activacion") return 2;
  return CAPA_MENSAJES + 1;
}

/** Rótulo visible: un fragmento lleva su operador delante de la condición. */
export function rotuloDe(tipo: string, etiqueta: string | undefined): string {
  const texto = etiqueta ?? "";
  if (tipo === "rama") return texto && `[${texto}]`;
  if (!tipo.startsWith("fragmento-")) return texto;
  const operador = tipo.slice("fragmento-".length);
  return operador === "resaltado" ? texto : `${operador}${texto && ` [${texto}]`}`;
}

export interface TrazoPunta {
  puntos: number[];
  /** Triángulo relleno; si no, solo líneas. */
  rellena: boolean;
}

export interface EstiloMensaje {
  discontinuo: boolean;
  puntas: TrazoPunta[];
}

const LARGO = 9;
const MEDIO = 4.5;

function flecha(desde: Punto, hasta: Punto, rellena: boolean): TrazoPunta | null {
  const d = Math.hypot(hasta.x - desde.x, hasta.y - desde.y);
  if (d === 0) return null;
  const [ux, uy] = [(hasta.x - desde.x) / d, (hasta.y - desde.y) / d];
  const [bx, by] = [hasta.x - ux * LARGO, hasta.y - uy * LARGO];
  return { rellena, puntos: [bx - uy * MEDIO, by + ux * MEDIO, hasta.x, hasta.y, bx + uy * MEDIO, by - ux * MEDIO] };
}

/** `estilo` es «trazo-punta» (internal/languages/sequence): continuo-llena, discontinuo-abierta… */
export function estiloMensaje(estilo: string | undefined, puntos: readonly Punto[]): EstiloMensaje {
  const [trazo, punta = "llena"] = (estilo ?? "").split("-");
  const puntas: (TrazoPunta | null)[] = [];
  const fin = puntos.at(-1);
  const previo = puntos.at(-2);
  if (fin && previo) {
    if (punta === "cruz") {
      puntas.push({ rellena: false, puntos: [fin.x - MEDIO, fin.y - MEDIO, fin.x + MEDIO, fin.y + MEDIO] }, { rellena: false, puntos: [fin.x - MEDIO, fin.y + MEDIO, fin.x + MEDIO, fin.y - MEDIO] });
    } else if (punta !== "ninguna") {
      puntas.push(flecha(previo, fin, punta !== "abierta"));
      if (punta === "doble") puntas.push(flecha(puntos[1]!, puntos[0]!, true));
    }
  }
  return { discontinuo: trazo === "discontinuo", puntas: puntas.filter((p) => p !== null) };
}
