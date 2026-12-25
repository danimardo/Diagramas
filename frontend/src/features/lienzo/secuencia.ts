// 005 · Reglas de dibujo de una secuencia, sin biblioteca: orden de capas,
// contenedores sin relleno y puntas de los mensajes. internal/export/secuencia.go
// aplica las mismas al exportar.
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { Lenguaje } from "./extensiones";
import { TAMANO_MINIMO, type Caja, type Movimiento, type Redimension } from "./geometria";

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

// ---- 010 T022 · Separación y anchura de participantes ----

/** Lo que el complemento guarda de un participante: borde izquierdo y anchura de su cabecera. */
export interface AjusteParticipante {
  x?: number | undefined;
  ancho?: number | undefined;
}

/** Hueco mínimo entre dos cabeceras: separar o ensanchar nunca reordena ni solapa. */
const HUECO_MINIMO = 8;
const MARGEN_NOTA = 85; // media columna de la disposición de Go

type Elemento = EscenaDTO["elementos"][number];

const esParticipante = (e: Elemento) => e.tipo.startsWith("participante-");
const participantes = (escena: EscenaDTO) => escena.elementos.filter(esParticipante);

export interface Disposicion {
  escena: EscenaDTO;
  cajas: ReadonlyMap<string, Caja>;
}

/**
 * Coloca cada participante según el complemento y desplaza con él su línea de
 * vida, sus activaciones, mensajes, notas y contenedores. El orden es el de la
 * fuente: un participante nunca pasa por delante del anterior. Sin ajustes,
 * devuelve la entrada tal cual.
 */
export function disponerSecuencia(escena: EscenaDTO, cajas: ReadonlyMap<string, Caja>, ajustes: ReadonlyMap<string, AjusteParticipante>): Disposicion {
  const ps = participantes(escena);
  if (!ps.some((p) => ajustes.get(p.id)?.x !== undefined || ajustes.get(p.id)?.ancho !== undefined)) return { escena, cajas };
  const centros: { id: string; antes: number; delta: number; ancho: number }[] = [];
  for (const p of ps) {
    const a = ajustes.get(p.id);
    const antes = p.geometria.x + p.geometria.ancho / 2;
    const ancho = a?.ancho ?? p.geometria.ancho;
    const previo = centros.at(-1);
    let ahora = a?.x !== undefined ? a.x + ancho / 2 : previo ? previo.antes + previo.delta + (antes - previo.antes) : antes;
    if (previo) ahora = Math.max(ahora, previo.antes + previo.delta + (previo.ancho + ancho) / 2 + HUECO_MINIMO);
    centros.push({ id: p.id, antes, delta: ahora - antes, ancho });
  }
  const cercano = (x: number) => centros.reduce((m, c) => (Math.abs(c.antes - x) < Math.abs(m.antes - x) ? c : m), centros[0]!).delta;
  const deLinea = new Map(escena.elementos.filter((e) => e.tipo === LINEA_DE_VIDA).map((e) => [e.id, centros.find((c) => c.id === e.padre)?.delta ?? 0]));
  const mensajes = new Map(escena.relaciones.map((r) => [r.id, r]));

  const caja = (e: Elemento): Caja => {
    const g = e.geometria;
    const base = { id: e.id, x: g.x, y: g.y, ancho: g.ancho, alto: g.alto };
    const p = centros.find((c) => c.id === e.id);
    if (p) return { ...base, x: p.antes + p.delta - p.ancho / 2, ancho: p.ancho };
    if (e.tipo === "titulo") return base;
    if (e.tipo === LINEA_DE_VIDA || e.tipo === "activacion") return { ...base, x: g.x + cercano(g.x + g.ancho / 2) };
    if (e.tipo === "nota-derecha") return { ...base, x: g.x + cercano(g.x - MARGEN_NOTA) };
    if (e.tipo === "nota-izquierda") return { ...base, x: g.x + cercano(g.x + g.ancho + MARGEN_NOTA) };
    if (e.tipo === "etiqueta-mensaje") {
      const r = mensajes.get(`mensaje:${e.id.slice(e.id.indexOf(":") + 1)}`);
      if (r) return { ...base, x: g.x + ((deLinea.get(r.origen) ?? 0) + (deLinea.get(r.destino) ?? 0)) / 2 };
    }
    // Contenedores y lo que abarca participantes: cada borde sigue al extremo que encierra.
    const dentro = centros.filter((c) => c.antes >= g.x && c.antes <= g.x + g.ancho);
    const izq = dentro[0]?.delta ?? cercano(g.x);
    const der = dentro.at(-1)?.delta ?? cercano(g.x + g.ancho);
    return { ...base, x: g.x + izq, ancho: g.ancho + der - izq };
  };

  const nuevas = new Map(cajas);
  for (const e of escena.elementos) nuevas.set(e.id, caja(e));
  const relaciones = escena.relaciones.map((r) => {
    const propio = r.origen === r.destino ? (deLinea.get(r.origen) ?? 0) : undefined;
    return { ...r, puntos: r.puntos.map((p) => ({ ...p, x: p.x + (propio ?? cercano(p.x)) })) };
  });
  const limites = { ...escena.limites, ancho: escena.limites.ancho + (centros.at(-1)?.delta ?? 0) };
  return { escena: { ...escena, relaciones, limites }, cajas: nuevas };
}

/**
 * Separa un participante de su anterior (o lo acerca, sin pasar del hueco
 * mínimo). Los de su derecha le acompañan; los fijados no se tocan.
 */
export function separarParticipante(escena: EscenaDTO, cajas: ReadonlyMap<string, Caja>, id: string, dx: number, fijados: ReadonlySet<string>): Movimiento[] {
  const cs = participantes(escena).map((p) => cajas.get(p.id)!);
  const i = cs.findIndex((c) => c.id === id);
  const c = cs[i];
  if (!c || fijados.has(id)) return [];
  const previo = cs[i - 1];
  const tope = previo ? previo.x + previo.ancho + HUECO_MINIMO - c.x : -Infinity;
  const d = Math.max(dx, Math.min(0, tope));
  if (d === 0) return [];
  return cs.slice(i).filter((o) => !fijados.has(o.id)).map((o) => ({ id: o.id, x: o.x + d, y: o.y }));
}

/** Cambia la anchura de cabeceras de participante sin mover su centro. */
export function ensancharParticipantes(cajas: ReadonlyMap<string, Caja>, ids: readonly string[], dAncho: number, fijados: ReadonlySet<string>): Redimension[] {
  return ids.flatMap((id) => {
    const c = id.startsWith("participante:") && !fijados.has(id) ? cajas.get(id) : undefined;
    if (!c) return [];
    const ancho = Math.max(c.ancho + dAncho, Math.min(c.ancho, TAMANO_MINIMO));
    return ancho === c.ancho ? [] : [{ id, x: c.x + (c.ancho - ancho) / 2, y: c.y, ancho, alto: c.alto }];
  });
}
