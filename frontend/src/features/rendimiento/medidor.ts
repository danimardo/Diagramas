// 017 · Mide los FPS del lienzo solo mientras se navega (zoom, desplazamiento o
// arrastre, RNF-072): en reposo no pide cuadros ni gasta energía. Entrega como
// máximo una muestra por segundo (contracts/rendimiento.md).
import type { MuestraFps } from "../../shared/contratos-rendimiento";

/** Tiempo sin actividad tras el que se deja de medir. */
export const REPOSO_MS = 1000;
const INTERVALO_MS = 1000;
const MAX_FPS = 1000;

export interface BaseTiempo {
  ahora(): number;
  pedir(f: () => void): number;
  cancelar(id: number): void;
}

const NAVEGADOR: BaseTiempo = {
  ahora: () => performance.now(),
  pedir: (f) => requestAnimationFrame(f),
  cancelar: (id) => cancelAnimationFrame(id),
};

export class MedidorFps {
  #ultima = 0;
  #inicio = 0;
  #cuadros = 0;
  #peticion: number | null = null;
  readonly #origen: number;

  constructor(
    private readonly enviar: (m: MuestraFps) => void,
    private readonly base: BaseTiempo = NAVEGADOR,
  ) {
    this.#origen = Date.now() - base.ahora();
  }

  /** Avisa de un gesto de navegación. */
  actividad(): void {
    const t = this.base.ahora();
    this.#ultima = t;
    if (this.#peticion !== null) return;
    this.#inicio = t;
    this.#cuadros = 0;
    this.#peticion = this.base.pedir(this.#cuadro);
  }

  parar(): void {
    if (this.#peticion !== null) this.base.cancelar(this.#peticion);
    this.#peticion = null;
  }

  #cuadro = (): void => {
    const t = this.base.ahora();
    this.#cuadros++;
    const paso = t - this.#inicio;
    if (paso >= INTERVALO_MS) {
      const fps = Math.min(MAX_FPS, (this.#cuadros * 1000) / paso);
      this.enviar({ instante: new Date(this.#origen + t).toISOString(), fps });
      this.#inicio = t;
      this.#cuadros = 0;
    }
    this.#peticion = t - this.#ultima > REPOSO_MS ? null : this.base.pedir(this.#cuadro);
  };
}
