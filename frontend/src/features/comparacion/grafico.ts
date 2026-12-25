// Disposición y marcas del gráfico en paralelo (RF-062i). Los dos lados usan
// las mismas casillas: cada objeto queda enfrente de su pareja.
import type { ComparacionCmp, ObjetoGrafico } from "../../shared/contratos-migraciones";

export type Lado = "antes" | "despues";
export interface Marca {
  /** Diferencia o conflicto que la causa. */
  id: string;
  tipo: "alta" | "baja" | "cambio" | "renombrado" | "conflicto";
}
export type Marcas = Record<Lado, Map<string, Marca[]>>;

export const SIMBOLO: Record<Marca["tipo"], string> = { alta: "+", baja: "−", cambio: "~", renombrado: "↔", conflicto: "!" };

/** Elementos marcados en cada lado; `filtro` vacío deja todas las marcas. */
export function marcas(datos: ComparacionCmp, filtro: string): Marcas {
  const r: Marcas = { antes: new Map(), despues: new Map() };
  const poner = (lado: Lado, elemento: string | undefined, m: Marca) => {
    if (!elemento || (filtro && m.tipo !== filtro)) return;
    r[lado].set(elemento, [...(r[lado].get(elemento) ?? []), m]);
  };
  for (const d of datos.diferencias) {
    const m: Marca = { id: d.id, tipo: d.tipo as Marca["tipo"] };
    if (d.origen) {
      // A tres versiones los lados no son el antes y el después de la
      // diferencia: se marca donde exista el elemento.
      for (const lado of ["antes", "despues"] as const) {
        poner(lado, d.objeto, m);
        poner(lado, d.destino, m);
      }
      continue;
    }
    if (d.tipo !== "alta") poner("antes", d.antesId ?? d.objeto, m);
    if (d.tipo !== "baja") poner("despues", d.tipo === "renombrado" ? d.destino : d.objeto, m);
  }
  for (const c of datos.conflictos) {
    poner("antes", c.objeto, { id: c.id, tipo: "conflicto" });
    poner("despues", c.objeto, { id: c.id, tipo: "conflicto" });
  }
  return r;
}

export const ANCHO = 300;
export const FILA = 24;
const HUECO = 32;

export interface Casilla {
  clave: string;
  x: number;
  y: number;
  alto: number;
  antes?: ObjetoGrafico;
  despues?: ObjetoGrafico;
}

const tocado = (o: ObjetoGrafico | undefined, m: Map<string, Marca[]>) => !!o && (m.has(o.id) || o.partes.some((p) => m.has(p.id)));

/** Casillas en rejilla, ordenadas por nombre. Con `soloMarcados` quedan los
 * objetos con alguna marca. */
export function disponer(datos: ComparacionCmp, m: Marcas, soloMarcados: boolean): Casilla[] {
  const pareja = new Map<string, string>();
  for (const d of datos.diferencias) {
    if (d.tipo === "renombrado" && d.destino) pareja.set(d.destino, d.objeto);
    else if (d.antesId) pareja.set(d.objeto, d.antesId);
  }
  const porClave = new Map<string, Casilla>();
  const casilla = (clave: string) => {
    let c = porClave.get(clave);
    if (!c) porClave.set(clave, (c = { clave, x: 0, y: 0, alto: 0 }));
    return c;
  };
  for (const o of datos.estructura.antes) casilla(o.id).antes = o;
  for (const o of datos.estructura.despues) casilla(pareja.get(o.id) ?? o.id).despues = o;
  const lista = [...porClave.values()]
    .filter((c) => !soloMarcados || tocado(c.antes, m.antes) || tocado(c.despues, m.despues))
    .sort((a, b) => (a.antes ?? a.despues)!.nombre.localeCompare((b.antes ?? b.despues)!.nombre));
  const columnas = Math.max(1, Math.min(3, Math.ceil(Math.sqrt(lista.length))));
  let y = 0;
  for (let i = 0; i < lista.length; i += columnas) {
    const fila = lista.slice(i, i + columnas);
    let alto = 0;
    for (const [j, c] of fila.entries()) {
      c.x = j * (ANCHO + HUECO);
      c.y = y;
      // Cabecera más una línea por parte.
      c.alto = (1 + Math.max(c.antes?.partes.length ?? 0, c.despues?.partes.length ?? 0)) * FILA;
      alto = Math.max(alto, c.alto);
    }
    y += alto + HUECO;
  }
  return lista;
}

/** Punto del elemento que causa una diferencia, para llevar la vista hasta él. */
export function puntoDe(casillas: Casilla[], m: Marcas, diferencia: string): { x: number; y: number } | null {
  const causa = (l: Map<string, Marca[]>, id: string) => l.get(id)?.some((x) => x.id === diferencia) ?? false;
  for (const c of casillas) {
    for (const lado of ["antes", "despues"] as const) {
      const o = c[lado];
      if (!o) continue;
      const fila = causa(m[lado], o.id) ? 0 : o.partes.findIndex((p) => causa(m[lado], p.id)) + 1;
      if (causa(m[lado], o.id) || fila > 0) return { x: c.x + ANCHO / 2, y: c.y + fila * FILA + FILA / 2 };
    }
  }
  return null;
}
