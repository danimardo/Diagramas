// 005 · Controles de la vista del lienzo que comparten la cinta (RF-152) y los
// motores: mano (RF-136), cuadrícula, minimapa, «Ajustar a la ventana» y el
// plegado de la cinta. Hay uno por ventana.
import type { Arrastre } from "./motor";

const CLAVE_MANO = "diagramas.lienzo.mano";
const CLAVE_PLEGADA = "diagramas.cinta.plegada";

type Almacen = Pick<Storage, "getItem" | "setItem">;

function almacenLocal(): Almacen | undefined {
  try {
    return localStorage;
  } catch {
    return undefined;
  }
}

export class ControlesLienzo {
  /** Formato copiado con Ctrl+Alt+C. */
  formatoCopiado: Record<string, string> | null = null;
  readonly #almacen: Almacen | undefined;
  /** Mano inteligente, activada por omisión; dura entre sesiones. */
  mano = $state(true);
  /** Espacio mantenido: mano pura temporal. */
  espacio = $state(false);
  cuadricula = $state(false);
  minimapa = $state(false);
  /** Cada valor nuevo pide «Ajustar a la ventana» (RF-137). */
  ajuste = $state(0);
  /** La persona plegó la cinta. */
  plegada = $state(false);

  constructor(almacen: Almacen | undefined = almacenLocal()) {
    this.#almacen = almacen;
    this.mano = this.#leer(CLAVE_MANO) !== "0";
    this.plegada = this.#leer(CLAVE_PLEGADA) === "1";
  }

  get arrastre(): Arrastre {
    return this.espacio ? "mano" : this.mano ? "inteligente" : "recuadro";
  }

  alternarMano(): void {
    this.mano = !this.mano;
    this.#guardar(CLAVE_MANO, this.mano);
  }

  alternarPlegado(): void {
    this.plegada = !this.plegada;
    this.#guardar(CLAVE_PLEGADA, this.plegada);
  }

  #leer(clave: string): string | null {
    try {
      return this.#almacen?.getItem(clave) ?? null;
    } catch {
      return null;
    }
  }

  #guardar(clave: string, valor: boolean): void {
    try {
      this.#almacen?.setItem(clave, valor ? "1" : "0");
    } catch {
      /* sin almacenamiento local: dura la sesión */
    }
  }
}
