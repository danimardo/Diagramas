// 017 · Carga progresiva del lienzo (RNF-072): los modelos por encima del límite
// entran por lotes. Detenerla deja el modelo entero en memoria; solo faltan nodos
// por dibujar, y se puede continuar.
import { SvelteSet } from "svelte/reactivity";

/** Nodos que se dibujan de una vez (tamaño de referencia de RNF-071). */
export const UMBRAL_CARGA = 1000;
export const LOTE_CARGA = 250;

export class CargaProgresiva {
  cargados = $state(0);
  total = $state(0);
  detenida = $state(false);
  /** Elementos que se dibujan ya porque alguien los pidió (búsqueda, estructura). */
  readonly pedidos = new SvelteSet<string>();
  #documento = "";

  get completa(): boolean {
    return this.cargados >= this.total;
  }

  fijarTotal(documentoId: string, total: number): void {
    const otro = documentoId !== this.#documento;
    const estabaCompleta = !otro && this.total > 0 && this.completa;
    if (otro) {
      this.#documento = documentoId;
      this.detenida = false;
      this.pedidos.clear();
      this.cargados = 0;
    }
    this.total = total;
    if (total <= UMBRAL_CARGA || estabaCompleta) this.cargados = total;
    else this.cargados = Math.min(total, Math.max(this.cargados, LOTE_CARGA));
  }

  avanzar(): void {
    if (!this.detenida) this.cargados = Math.min(this.total, this.cargados + LOTE_CARGA);
  }

  detener(): void {
    this.detenida = true;
  }

  reanudar(): void {
    this.detenida = false;
  }

  pedir(id: string): void {
    this.pedidos.add(id);
  }
}
