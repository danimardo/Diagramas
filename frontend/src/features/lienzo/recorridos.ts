// 005 RF-154b y 008 RF-113e · Recorridos de las relaciones: las paralelas se
// apartan y las de BPMN siguen los puntos del archivo. Mismos cálculos que
// internal/export/rutas.go.
import { ladosDeRelacion, type Caja, type LadoNodo as Lado } from "./geometria";

/** Los puntos de unión sobresalen 3 unidades del nodo (mitad de su asa). */
const SALIENTE = 3;
const SEPARACION_MAXIMA = 24;
const SEPARACION_ROTULOS = 18;

export interface Punto {
  x: number;
  y: number;
}

export interface Separacion {
  desvio: number;
  rotulo: number;
  entraOrigen: number;
  entraDestino: number;
  /** Mayor desvío de su grupo. */
  maximo: number;
}

export interface Extremos {
  sx: number;
  sy: number;
  tx: number;
  ty: number;
}

const horizontalDe = (l: Lado) => l === "izquierda" || l === "derecha";

export function puntoDeLado(c: Caja, l: Lado): Punto {
  if (l === "izquierda") return { x: c.x - SALIENTE, y: c.y + c.alto / 2 };
  if (l === "derecha") return { x: c.x + c.ancho + SALIENTE, y: c.y + c.alto / 2 };
  return { x: c.x + c.ancho / 2, y: l === "arriba" ? c.y - SALIENTE : c.y + c.alto + SALIENTE };
}

/** Lo que hay que meter un extremo apartado para que toque un rombo o un círculo. */
function entrada(forma: string | undefined, c: Caja, horizontal: boolean, desvio: number): number {
  const [lado, fondo] = horizontal ? [c.alto, c.ancho] : [c.ancho, c.alto];
  if (lado <= 0) return 0;
  const p = Math.min(Math.abs((2 * desvio) / lado), 1);
  if (forma === "rombo") return (p * fondo) / 2;
  if (forma === "circulo" || forma === "doble-circulo") return ((1 - Math.sqrt(1 - p * p)) * fondo) / 2;
  return 0;
}

/** Reparte en paralelo las relaciones que comparten sus dos nodos, en su orden. */
export function separaciones(
  relaciones: readonly { id: string; origen: string; destino: string }[],
  cajas: ReadonlyMap<string, Caja>,
  forma: (nodo: string) => string | undefined,
): Map<string, Separacion> {
  const grupos = new Map<string, (typeof relaciones)[number][]>();
  for (const r of relaciones) {
    const clave = r.origen < r.destino ? `${r.origen}\n${r.destino}` : `${r.destino}\n${r.origen}`;
    const g = grupos.get(clave);
    if (g) g.push(r);
    else grupos.set(clave, [r]);
  }
  const out = new Map<string, Separacion>();
  for (const g of grupos.values()) {
    if (g.length < 2) continue;
    g.forEach((r, i) => {
      const [a, b] = [cajas.get(r.origen), cajas.get(r.destino)];
      if (!a || !b) return;
      const horizontal = horizontalDe(ladosDeRelacion(a, b)[0]);
      const lado = horizontal ? Math.min(a.alto, b.alto) : Math.min(a.ancho, b.ancho);
      const hueco = Math.min(SEPARACION_MAXIMA, Math.max(lado - 12, 0) / (g.length - 1));
      const k = i - (g.length - 1) / 2;
      const desvio = k * hueco;
      out.set(r.id, {
        desvio,
        maximo: (hueco * (g.length - 1)) / 2,
        rotulo: k * (horizontal ? Math.max(SEPARACION_ROTULOS - hueco, 0) : SEPARACION_ROTULOS),
        entraOrigen: entrada(forma(r.origen), a, horizontal, desvio),
        entraDestino: entrada(forma(r.destino), b, horizontal, desvio),
      });
    });
  }
  return out;
}

/** Los extremos apartados y el centro del tramo central (solo un eje). */
export function puntosApartados(e: Extremos, origen: Lado, destino: Lado, s: Separacion): Extremos & { centroX?: number; centroY?: number } {
  const horizontal = horizontalDe(origen);
  const haciaFuera = (l: Lado) => (l === "derecha" || l === "abajo" ? 1 : -1);
  const v = (e.tx - e.sx) * (e.ty - e.sy);
  // Con poco hueco, el tramo central no se sale de él (20 salen de cada lado).
  const libre = Math.max((horizontal ? Math.abs(e.tx - e.sx) : Math.abs(e.ty - e.sy)) / 2 - 21, 0);
  const d = s.desvio * Math.min(1, libre / (s.maximo || 1));
  const corte = v === 0 ? 0 : v > 0 ? d : -d;
  if (horizontal) {
    return {
      sx: e.sx - haciaFuera(origen) * s.entraOrigen, sy: e.sy + s.desvio,
      tx: e.tx - haciaFuera(destino) * s.entraDestino, ty: e.ty + s.desvio,
      centroX: (e.sx + e.tx) / 2 - corte,
    };
  }
  return {
    sx: e.sx + s.desvio, sy: e.sy - haciaFuera(origen) * s.entraOrigen,
    tx: e.tx + s.desvio, ty: e.ty - haciaFuera(destino) * s.entraDestino,
    centroY: (e.sy + e.ty) / 2 - corte,
  };
}

/** Trazado de los puntos del archivo y centro de su tramo medio. */
export function rutaDePuntos(puntos: readonly Punto[]): { d: string; x: number; y: number } {
  const d = puntos.map((p, i) => `${i === 0 ? "M" : "L"}${p.x},${p.y}`).join("");
  const [a, b] = [puntos[Math.floor((puntos.length - 1) / 2)]!, puntos[Math.floor(puntos.length / 2)]!];
  return { d, x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 };
}
