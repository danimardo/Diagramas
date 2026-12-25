// 006 · Un EstadoDbml por documento abierto.
import type { PuertosModelo } from "../../shared/puertos-modelo";
import type { Seleccion } from "../lienzo/seleccion.svelte";
import { EstadoDbml, type PuertosVistasBd } from "./estado.svelte";

export class GestorDbml {
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- contabilidad interna; cada EstadoDbml es reactivo por sí mismo
  #estados = new Map<string, EstadoDbml>();
  constructor(
    private readonly puertos: PuertosModelo,
    private readonly ingenieria?: PuertosVistasBd,
  ) {}

  de(documentoId: string, seleccion: Seleccion): EstadoDbml {
    let e = this.#estados.get(documentoId);
    if (!e) {
      e = new EstadoDbml(this.puertos, documentoId, seleccion, this.ingenieria);
      this.#estados.set(documentoId, e);
    }
    return e;
  }

  /** El estado ya creado de un documento, sin crear ninguno. */
  existente(documentoId: string): EstadoDbml | undefined {
    return this.#estados.get(documentoId);
  }

  cerrar(documentoId: string): void {
    this.#estados.delete(documentoId);
  }
}
