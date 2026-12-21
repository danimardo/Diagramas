// 005 · Un EstadoLienzo por documento abierto.
import type { PuertosLienzo } from "../../shared/puertos-lienzo";
import { EstadoLienzo } from "./estado.svelte";

export class GestorLienzo {
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- contabilidad interna; cada EstadoLienzo es reactivo por sí mismo
  #estados = new Map<string, EstadoLienzo>();
  constructor(private readonly puertos: PuertosLienzo) {}

  de(documentoId: string): EstadoLienzo {
    let e = this.#estados.get(documentoId);
    if (!e) {
      e = new EstadoLienzo(this.puertos, documentoId);
      this.#estados.set(documentoId, e);
    }
    return e;
  }

  cerrar(documentoId: string): void {
    this.#estados.delete(documentoId);
  }
}
