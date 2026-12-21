// 005 · Selección del lienzo (elementos y relaciones por identificador).
// Es la fuente única para el lienzo, la vista estructurada y el inspector.
// 009 y 010 se suscriben para convertirla en operaciones de edición
// (`EdicionService.Proponer`) sin conocer el motor de dibujo.
import { SvelteSet } from "svelte/reactivity";

export type OyenteSeleccion = (ids: readonly string[]) => void;

export class Seleccion {
  readonly #ids = new SvelteSet<string>();
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- registro de oyentes, no estado que se pinte
  readonly #oyentes = new Set<OyenteSeleccion>();
  /** Último elemento que debe mostrarse en el lienzo aunque esté fuera de la vista. */
  revelar = $state<{ id: string; n: number } | null>(null);
  #n = 0;

  get ids(): readonly string[] {
    return [...this.#ids];
  }

  get tamano(): number {
    return this.#ids.size;
  }

  tiene(id: string): boolean {
    return this.#ids.has(id);
  }

  #avisar(): void {
    const ids = this.ids;
    for (const o of this.#oyentes) o(ids);
  }

  /** Sustituye la selección. */
  fijar(ids: readonly string[]): void {
    // eslint-disable-next-line svelte/prefer-svelte-reactivity -- conjunto local para comparar
    const nuevo = new Set(ids);
    if (nuevo.size === this.#ids.size && [...nuevo].every((i) => this.#ids.has(i))) return;
    this.#ids.clear();
    for (const i of nuevo) this.#ids.add(i);
    this.#avisar();
  }

  alternar(id: string): void {
    if (this.#ids.has(id)) this.#ids.delete(id);
    else this.#ids.add(id);
    this.#avisar();
  }

  limpiar(): void {
    this.fijar([]);
  }

  /** Pide al lienzo que muestre el elemento (la vista estructurada, RF-105). */
  pedirRevelar(id: string): void {
    this.revelar = { id, n: ++this.#n };
  }

  /** Se avisa en cada cambio. Devuelve la función que retira el oyente. */
  suscribir(o: OyenteSeleccion): () => void {
    this.#oyentes.add(o);
    return () => this.#oyentes.delete(o);
  }
}
