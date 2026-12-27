// 017 · Vista panorámica de los grafos grandes (RNF-072). Con el modelo entero a
// la vista, cada tabla y cada relación son varios elementos del DOM (miles en
// total) que el navegador recorre en cada paso de zoom. A zoom muy alejado nada
// se lee, así que un solo lienzo dibuja las cajas y las relaciones y los nodos
// reales vuelven al acercar. Sin Svelte ni @xyflow.
import { ladosDeRelacion, type Caja } from "./geometria";

/** Por debajo de este zoom un modelo grande se dibuja como panorámica. */
export const ZOOM_PANORAMICO = 0.25;
/** Margen para no alternar nodos y panorámica en el umbral. */
export const HISTERESIS_ZOOM = 0.02;
/** Con menos nodos que esto el DOM completo es asumible a cualquier zoom. */
export const MIN_ELEMENTOS_PANORAMICA = 150;

export function usarPanoramica(zoom: number, nodos: number, activa: boolean): boolean {
  if (nodos <= MIN_ELEMENTOS_PANORAMICA) return false;
  return zoom < (activa ? ZOOM_PANORAMICO + HISTERESIS_ZOOM : ZOOM_PANORAMICO);
}

export interface NodoPanoramico extends Caja {
  /** Carril o grupo: se dibuja detrás y solo con contorno. */
  contenedor: boolean;
  /** Color CSS de la tabla (006 RF-054f): franja del alto de la cabecera. */
  color?: string | undefined;
}

/** Alto de la cabecera de una tabla en unidades de la escena. */
const CABECERA = 32;

export interface VistaLienzo {
  x: number;
  y: number;
  zoom: number;
}

/** Segmentos de las relaciones como `x1,y1,x2,y2` consecutivos, de lado a lado de cada caja. */
export function segmentosDe(relaciones: readonly { origen: Caja; destino: Caja }[]): number[] {
  const s: number[] = [];
  for (const { origen: o, destino: d } of relaciones) {
    const [lo, ld] = ladosDeRelacion(o, d);
    const [x1, y1] = punto(o, lo);
    const [x2, y2] = punto(d, ld);
    s.push(x1, y1, x2, y2);
  }
  return s;
}

function punto(c: Caja, lado: ReturnType<typeof ladosDeRelacion>[0]): [number, number] {
  switch (lado) {
    case "izquierda":
      return [c.x, c.y + c.alto / 2];
    case "derecha":
      return [c.x + c.ancho, c.y + c.alto / 2];
    case "arriba":
      return [c.x + c.ancho / 2, c.y];
    default:
      return [c.x + c.ancho / 2, c.y + c.alto];
  }
}

/** Elemento bajo un punto en coordenadas del lienzo (píxeles): lo que no es contenedor tiene prioridad. */
export function elementoEn(nodos: readonly NodoPanoramico[], v: VistaLienzo, px: number, py: number): string | undefined {
  const x = (px - v.x) / v.zoom;
  const y = (py - v.y) / v.zoom;
  let contenedor: string | undefined;
  for (let i = nodos.length - 1; i >= 0; i--) {
    const n = nodos[i]!;
    if (x < n.x || x > n.x + n.ancho || y < n.y || y > n.y + n.alto) continue;
    if (!n.contenedor) return n.id;
    contenedor ??= n.id;
  }
  return contenedor;
}

/** Lo mínimo de `CanvasRenderingContext2D` que usa el dibujo. */
export interface ContextoPanoramica {
  fillStyle: string | CanvasGradient | CanvasPattern;
  strokeStyle: string | CanvasGradient | CanvasPattern;
  lineWidth: number;
  setTransform(a: number, b: number, c: number, d: number, e: number, f: number): void;
  clearRect(x: number, y: number, w: number, h: number): void;
  beginPath(): void;
  moveTo(x: number, y: number): void;
  lineTo(x: number, y: number): void;
  stroke(): void;
  fillRect(x: number, y: number, w: number, h: number): void;
  strokeRect(x: number, y: number, w: number, h: number): void;
}

export interface ColoresPanoramica {
  relleno: string;
  borde: string;
  relacion: string;
  seleccion: string;
}

export function dibujarPanoramica(
  ctx: ContextoPanoramica,
  tam: { ancho: number; alto: number; dpr: number },
  v: VistaLienzo,
  nodos: readonly NodoPanoramico[],
  segmentos: readonly number[],
  seleccion: ReadonlySet<string>,
  colores: ColoresPanoramica,
): void {
  ctx.setTransform(tam.dpr, 0, 0, tam.dpr, 0, 0);
  ctx.clearRect(0, 0, tam.ancho, tam.alto);
  const { zoom } = v;

  // Relaciones: un único trazo con todas las visibles.
  ctx.strokeStyle = colores.relacion;
  ctx.lineWidth = 1;
  ctx.beginPath();
  for (let i = 0; i + 3 < segmentos.length; i += 4) {
    const x1 = segmentos[i]! * zoom + v.x;
    const y1 = segmentos[i + 1]! * zoom + v.y;
    const x2 = segmentos[i + 2]! * zoom + v.x;
    const y2 = segmentos[i + 3]! * zoom + v.y;
    if ((x1 < 0 && x2 < 0) || (x1 > tam.ancho && x2 > tam.ancho) || (y1 < 0 && y2 < 0) || (y1 > tam.alto && y2 > tam.alto)) continue;
    ctx.moveTo(x1, y1);
    ctx.lineTo(x2, y2);
  }
  ctx.stroke();

  // Cajas: los contenedores detrás, solo con contorno.
  ctx.fillStyle = colores.relleno;
  ctx.strokeStyle = colores.borde;
  for (const pasada of [true, false]) {
    for (const n of nodos) {
      if (n.contenedor !== pasada) continue;
      const x = n.x * zoom + v.x;
      const y = n.y * zoom + v.y;
      const w = Math.max(n.ancho * zoom, 1);
      const h = Math.max(n.alto * zoom, 1);
      if (x + w < 0 || y + h < 0 || x > tam.ancho || y > tam.alto) continue;
      if (pasada) ctx.strokeRect(x, y, w, h);
      else {
        ctx.fillRect(x, y, w, h);
        ctx.strokeRect(x, y, w, h);
      }
    }
  }

  // Franjas de color de las tablas, encima de sus cajas.
  for (const n of nodos) {
    if (!n.color || n.contenedor) continue;
    const x = n.x * zoom + v.x;
    const y = n.y * zoom + v.y;
    const w = Math.max(n.ancho * zoom, 1);
    const h = Math.max(Math.min(CABECERA, n.alto) * zoom, 1);
    if (x + w < 0 || y + h < 0 || x > tam.ancho || y > tam.alto) continue;
    ctx.fillStyle = n.color;
    ctx.fillRect(x, y, w, h);
  }

  // Selección encima, con más grosor.
  if (seleccion.size > 0) {
    ctx.strokeStyle = colores.seleccion;
    ctx.lineWidth = 2;
    for (const n of nodos) if (seleccion.has(n.id)) ctx.strokeRect(n.x * zoom + v.x - 1, n.y * zoom + v.y - 1, Math.max(n.ancho * zoom, 1) + 2, Math.max(n.alto * zoom, 1) + 2);
  }
}
