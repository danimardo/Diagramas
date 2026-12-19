// 004 · Reglas de calidad desactivadas por lenguaje (RF-050). Los diagnósticos
// de una regla desactivada no se muestran en el editor. La activación vive en
// memoria de Go durante la sesión; el interruptor en Preferencias › Editor
// llamará a `activar` cuando esa pantalla lo incorpore (fuera de la reserva de 004).
import type { ReglaCalidad } from "../../shared/contratos-editor";
import type { PuertosEditor } from "../../shared/puertos-editor";

export class EstadoReglas {
  #porLenguaje = $state.raw<Record<string, ReglaCalidad[]>>({});

  constructor(private readonly puertos: PuertosEditor) {}

  async cargar(lenguaje: string): Promise<void> {
    try {
      const lista = await this.puertos.reglas.listar(lenguaje);
      this.#porLenguaje = { ...this.#porLenguaje, [lenguaje]: lista };
    } catch {
      // Sin la lista no se oculta nada: se muestran todos los diagnósticos.
    }
  }

  async activar(lenguaje: string, codigo: string, activa: boolean): Promise<void> {
    const r = await this.puertos.reglas.activar(lenguaje, codigo, activa);
    const previa = this.#porLenguaje[lenguaje] ?? [];
    const lista = previa.some((x) => x.codigo === codigo) ? previa.map((x) => (x.codigo === codigo ? r : x)) : [...previa, r];
    this.#porLenguaje = { ...this.#porLenguaje, [lenguaje]: lista };
  }

  reglas(lenguaje: string): ReglaCalidad[] {
    return this.#porLenguaje[lenguaje] ?? [];
  }

  inactivas(lenguaje: string): ReadonlySet<string> {
    // eslint-disable-next-line svelte/prefer-svelte-reactivity -- valor derivado e inmutable, no estado
    return new Set(this.reglas(lenguaje).filter((r) => !r.activa).map((r) => r.codigo));
  }
}
