// 017 · Modo de rendimiento por documento. Go decide (contracts/rendimiento.md);
// aquí se guarda lo último que dijo, por consulta o por evento.
import { getContext, setContext } from "svelte";
import { SvelteMap } from "svelte/reactivity";
import type { ModoRendimiento, MuestraFps } from "../../shared/contratos-rendimiento";
import type { PuertosRendimiento } from "../../shared/puertos-rendimiento";

const INACTIVO: ModoRendimiento = { activo: false };
const CLAVE = Symbol("gestor-rendimiento");

export class GestorRendimiento {
  readonly #modos = new SvelteMap<string, ModoRendimiento>();
  constructor(private readonly puertos: PuertosRendimiento) {}

  de(documentoId: string | undefined): ModoRendimiento {
    return (documentoId && this.#modos.get(documentoId)) || INACTIVO;
  }

  conectar(): () => void {
    return this.puertos.alCambiar(({ documentoId, ...modo }) => this.#modos.set(documentoId, modo));
  }

  async consultar(documentoId: string): Promise<void> {
    try {
      this.#modos.set(documentoId, await this.puertos.estado(documentoId));
    } catch {
      /* el modo es una ayuda: sin respuesta se sigue sin él */
    }
  }

  async enviar(documentoId: string, m: MuestraFps): Promise<void> {
    try {
      await this.puertos.muestras(documentoId, [m]); // el cambio llega por el evento
    } catch {
      /* una muestra perdida no interrumpe la navegación */
    }
  }
}

export function fijarRendimiento(g: GestorRendimiento): void {
  setContext(CLAVE, g);
}

export function usarRendimiento(): GestorRendimiento | undefined {
  return getContext<GestorRendimiento | undefined>(CLAVE);
}
