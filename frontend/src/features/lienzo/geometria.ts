// 005 · Geometría pura del lienzo: cuadrícula magnética, alineación y
// distribución uniforme (CA-LIENZO-01). Sin Svelte ni motor de dibujo.

export interface Caja {
  id: string;
  x: number;
  y: number;
  ancho: number;
  alto: number;
}

export interface Movimiento {
  id: string;
  x: number;
  y: number;
}

/** Posición y tamaño que pide un redimensionado (010 RF-116). */
export type Redimension = Movimiento & { ancho: number; alto: number };

/** Lado mínimo: el objetivo de 24×24 px de WCAG 2.5.8. */
export const TAMANO_MINIMO = 24;

export type ModoAlineacion = "izquierda" | "centro-h" | "derecha" | "arriba" | "centro-v" | "abajo";
export type EjeDistribucion = "horizontal" | "vertical";

/** Paso de la cuadrícula magnética en unidades de la escena. */
export const PASO_CUADRICULA = 8;

export function ajustarACuadricula(v: number, paso: number = PASO_CUADRICULA): number {
  return paso > 0 ? Math.round(v / paso) * paso : v;
}

/** Los movimientos que realmente cambian algo. */
function cambian(cajas: readonly Caja[], destino: Map<string, Movimiento>): Movimiento[] {
  const out: Movimiento[] = [];
  for (const c of cajas) {
    const m = destino.get(c.id);
    if (m && (m.x !== c.x || m.y !== c.y)) out.push(m);
  }
  return out;
}

/** Alinea las cajas con la primera de la selección como referencia de extremo. */
export function alinear(cajas: readonly Caja[], modo: ModoAlineacion): Movimiento[] {
  if (cajas.length < 2) return [];
  const izq = Math.min(...cajas.map((c) => c.x));
  const der = Math.max(...cajas.map((c) => c.x + c.ancho));
  const arr = Math.min(...cajas.map((c) => c.y));
  const aba = Math.max(...cajas.map((c) => c.y + c.alto));
  const destino = new Map<string, Movimiento>();
  for (const c of cajas) {
    let { x, y } = c;
    switch (modo) {
      case "izquierda":
        x = izq;
        break;
      case "derecha":
        x = der - c.ancho;
        break;
      case "centro-h":
        x = (izq + der) / 2 - c.ancho / 2;
        break;
      case "arriba":
        y = arr;
        break;
      case "abajo":
        y = aba - c.alto;
        break;
      case "centro-v":
        y = (arr + aba) / 2 - c.alto / 2;
        break;
    }
    destino.set(c.id, { id: c.id, x, y });
  }
  return cambian(cajas, destino);
}

/** Reparte las cajas con huecos iguales entre la primera y la última del eje. */
export function distribuirUniforme(cajas: readonly Caja[], eje: EjeDistribucion): Movimiento[] {
  if (cajas.length < 3) return [];
  const h = eje === "horizontal";
  const orden = [...cajas].sort((a, b) => (h ? a.x - b.x : a.y - b.y) || a.id.localeCompare(b.id));
  const primera = orden[0];
  const ultima = orden[orden.length - 1];
  if (!primera || !ultima) return [];
  const tam = (c: Caja) => (h ? c.ancho : c.alto);
  const pos = (c: Caja) => (h ? c.x : c.y);
  const total = pos(ultima) + tam(ultima) - pos(primera);
  const ocupado = orden.reduce((s, c) => s + tam(c), 0);
  const hueco = (total - ocupado) / (orden.length - 1);
  const destino = new Map<string, Movimiento>();
  let cursor = pos(primera);
  for (const c of orden) {
    destino.set(c.id, { id: c.id, x: h ? cursor : c.x, y: h ? c.y : cursor });
    cursor += tam(c) + hueco;
  }
  return cambian(cajas, destino);
}

/** Desplaza las cajas, ajustando a la cuadrícula si se pide. */
export function desplazar(cajas: readonly Caja[], dx: number, dy: number, cuadricula: number | null): Movimiento[] {
  return cajas.map((c) => ({
    id: c.id,
    x: cuadricula ? ajustarACuadricula(c.x + dx, cuadricula) : c.x + dx,
    y: cuadricula ? ajustarACuadricula(c.y + dy, cuadricula) : c.y + dy,
  }));
}

/**
 * Cambia ancho y alto sin mover la esquina superior izquierda. No baja del
 * mínimo (ni agranda lo que ya era menor) y omite lo que no cambia. Los
 * `proporcionales` (eventos y compuertas de BPMN) escalan los dos lados a la
 * vez: manda el eje pedido.
 */
export function redimensionar(cajas: readonly Caja[], dAncho: number, dAlto: number, cuadricula: number | null, proporcionales?: ReadonlySet<string>): Redimension[] {
  const lado = (actual: number, d: number) => {
    if (d === 0) return actual;
    const v = cuadricula ? ajustarACuadricula(actual + d, cuadricula) : actual + d;
    return Math.max(v, Math.min(actual, TAMANO_MINIMO));
  };
  const escalado = (c: Caja) => {
    const [actual, d] = dAncho !== 0 ? [c.ancho, dAncho] : [c.alto, dAlto];
    const minimo = (v: number) => Math.min(v, TAMANO_MINIMO) / v;
    const factor = Math.max(lado(actual, d) / actual, minimo(c.ancho), minimo(c.alto));
    return { ancho: c.ancho * factor, alto: c.alto * factor };
  };
  return cajas
    .map((c) => ({ id: c.id, x: c.x, y: c.y, ...(proporcionales?.has(c.id) ? escalado(c) : { ancho: lado(c.ancho, dAncho), alto: lado(c.alto, dAlto) }) }))
    .filter((r, i) => r.ancho !== cajas[i]!.ancho || r.alto !== cajas[i]!.alto);
}

/**
 * Mover un contenedor (un carril de BPMN, un grupo de tablas) arrastra a todo
 * lo que contiene: cada descendiente recibe el mismo desplazamiento. Lo que ya
 * viaja en `movs`, lo fijado y lo que no está dentro no se toca. `padres` da el
 * padre de cada elemento de la escena y `contenedores` los ids que lo son.
 */
export function acompanarContenedores(
  movs: readonly Movimiento[],
  cajas: ReadonlyMap<string, Caja>,
  padres: ReadonlyMap<string, string | undefined>,
  contenedores: ReadonlySet<string>,
  fijados: ReadonlySet<string>,
): Movimiento[] {
  const salida = [...movs];
  const ya = new Set(movs.map((m) => m.id));  
  for (const m of movs) {
    const origen = cajas.get(m.id);
    if (!origen || !contenedores.has(m.id)) continue;
    const dx = m.x - origen.x;
    const dy = m.y - origen.y;
    if (dx === 0 && dy === 0) continue;
    for (const [id, c] of cajas) {
      if (ya.has(id) || fijados.has(id)) continue;
      let p = padres.get(id);
      for (let i = 0; p !== undefined && i < 64 && p !== m.id; i++) p = padres.get(p);
      if (p !== m.id) continue;
      ya.add(id);
      salida.push({ id, x: c.x + dx, y: c.y + dy });
    }
  }
  return salida;
}

export type LadoNodo = "izquierda" | "derecha" | "arriba" | "abajo";

/**
 * Lados por los que se une una relación: los que se miran en el eje con más
 * separación, para que la línea no pase por detrás de sus propias tablas. Con
 * las cajas solapadas o la relación consigo misma, de derecha a izquierda.
 */
export function ladosDeRelacion(o: Caja, d: Caja): [LadoNodo, LadoNodo] {
  const h = Math.max(d.x - (o.x + o.ancho), o.x - (d.x + d.ancho));
  const v = Math.max(d.y - (o.y + o.alto), o.y - (d.y + d.alto));
  if (h < 0 && v < 0) return ["derecha", "izquierda"];
  if (h >= v) return d.x >= o.x ? ["derecha", "izquierda"] : ["izquierda", "derecha"];
  return d.y >= o.y ? ["abajo", "arriba"] : ["arriba", "abajo"];
}

export interface Limites {
  x: number;
  y: number;
  ancho: number;
  alto: number;
}

export function limitesDe(cajas: readonly Caja[]): Limites {
  if (cajas.length === 0) return { x: 0, y: 0, ancho: 0, alto: 0 };
  const x = Math.min(...cajas.map((c) => c.x));
  const y = Math.min(...cajas.map((c) => c.y));
  return {
    x,
    y,
    ancho: Math.max(...cajas.map((c) => c.x + c.ancho)) - x,
    alto: Math.max(...cajas.map((c) => c.y + c.alto)) - y,
  };
}
