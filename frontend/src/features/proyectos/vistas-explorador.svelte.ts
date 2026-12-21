// 002 T044 · Vistas guardadas bajo cada modelo DBML del explorador. Se leen al expandir
// el modelo (sin analizar ni abrir su fuente) y se actualizan cuando cambian.
import { SvelteMap } from "svelte/reactivity";
import type { VistaNombreDTO } from "../../shared/contratos-modelo";

export type EstadoLista = "sin-cargar" | "cargando" | "listo" | "error";
export interface ListaVistas {
  estado: EstadoLista;
  vistas: VistaNombreDTO[];
}

const VACIA: ListaVistas = { estado: "sin-cargar", vistas: [] };

export class EstadoVistasExplorador {
  readonly #listas = new SvelteMap<string, ListaVistas>();
  readonly #abiertos = new SvelteMap<string, true>();
  readonly #turno = new Map<string, number>(); // eslint-disable-line svelte/prefer-svelte-reactivity -- contabilidad interna

  constructor(private readonly listar: (documentoId: string) => Promise<VistaNombreDTO[]>) {}

  abierto(documentoId: string): boolean {
    return this.#abiertos.has(documentoId);
  }

  de(documentoId: string): ListaVistas {
    return this.#listas.get(documentoId) ?? VACIA;
  }

  /** Expande o colapsa; al expandir lee solo si no hay datos vigentes. */
  async alternar(documentoId: string): Promise<void> {
    if (this.#abiertos.has(documentoId)) {
      this.#abiertos.delete(documentoId);
      return;
    }
    this.#abiertos.set(documentoId, true);
    const estado = this.de(documentoId).estado;
    if (estado === "sin-cargar" || estado === "error") await this.#leer(documentoId);
  }

  /** Cambiaron las vistas del documento (crear, aceptar cambios…): relee si está expandido y, si no, invalida. */
  async cambio(documentoId: string): Promise<void> {
    if (this.#abiertos.has(documentoId)) await this.#leer(documentoId);
    else if (this.#listas.has(documentoId)) this.#listas.delete(documentoId);
  }

  olvidar(documentoId: string): void {
    this.#abiertos.delete(documentoId);
    this.#listas.delete(documentoId);
    this.#turno.delete(documentoId);
  }

  async #leer(documentoId: string): Promise<void> {
    const turno = (this.#turno.get(documentoId) ?? 0) + 1;
    this.#turno.set(documentoId, turno);
    const previas = this.de(documentoId).vistas;
    this.#listas.set(documentoId, { estado: "cargando", vistas: previas });
    try {
      const vistas = await this.listar(documentoId);
      if (this.#turno.get(documentoId) === turno) this.#listas.set(documentoId, { estado: "listo", vistas });
    } catch {
      if (this.#turno.get(documentoId) === turno) this.#listas.set(documentoId, { estado: "error", vistas: previas });
    }
  }
}
