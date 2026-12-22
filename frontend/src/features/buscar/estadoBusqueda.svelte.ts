// 004 T015 · Estado de la actividad Buscar (RF-048, UI-DEC-007). Una búsqueda
// nueva cancela la anterior; la respuesta de una búsqueda cancelada no pisa a
// la vigente. La consulta, el ámbito y las opciones se conservan al cambiar de
// actividad (UX-NAV-005) porque el estado vive fuera del componente.
import { FalloDominio } from "../../shared/puertos";
import {
  validarConsulta,
  type AmbitoBusqueda,
  type CodigoConsulta,
  type ConsultaBusquedaDTO,
  type GrupoBusqueda,
  type ModoBusqueda,
} from "../../shared/contratos-editor";
import type { PuertosEditor } from "../../shared/puertos-editor";

/** Tope de coincidencias que muestra la interfaz (spec 004: 10 000). */
export const MAX_COINCIDENCIAS = 10_000;
export const INTERVALO_SONDEO_MS = 100;

export type EstadoBusqueda = "inactiva" | "buscando" | "completa" | "parcial" | "cancelada" | "fallida";

export class Busqueda {
  texto = $state("");
  modo = $state<ModoBusqueda>("texto");
  ambito = $state<AmbitoBusqueda>("proyecto");
  exacta = $state(false);
  mayusculas = $state(false);
  regex = $state(false);
  soloTablas = $state(false);

  estado = $state<EstadoBusqueda>("inactiva");
  encontrados = $state(0);
  grupos = $state.raw<GrupoBusqueda[]>([]);
  /** Mensaje inmediato bajo el campo (VAL-001); no lanza ninguna búsqueda. */
  validacion = $state<CodigoConsulta | null>(null);
  fallo = $state<string | null>(null);
  truncado = $state(false);

  #operacion: string | null = null;
  #vuelo = 0;
  #liberar: () => void;

  constructor(private readonly puertos: PuertosEditor) {
    this.#liberar = puertos.busqueda.alProgreso((e) => {
      if (e.operacionId === this.#operacion) this.encontrados = e.encontrados;
    });
  }

  get total(): number {
    return this.grupos.reduce((n, g) => n + g.coincidencias.length, 0);
  }

  consulta(documentoId: string | undefined): ConsultaBusquedaDTO {
    return {
      texto: this.texto,
      modo: this.modo,
      ambito: this.ambito,
      ...(documentoId ? { documentoId } : {}),
      exacta: this.exacta,
      mayusculas: this.mayusculas,
      regex: this.regex,
      ...(this.soloTablas ? { tipos: ["tabla"] } : {}),
    };
  }

  /** Valida sin buscar: la expresión no válida se muestra bajo el campo (UI-TEST-018). */
  validar(documentoId: string | undefined): CodigoConsulta | null {
    this.validacion = this.texto === "" ? null : validarConsulta(this.consulta(documentoId));
    return this.validacion;
  }

  async buscar(documentoId: string | undefined): Promise<void> {
    const codigo = this.validar(documentoId);
    if (this.texto === "" || codigo) return;
    await this.#cancelarVigente();
    const yo = ++this.#vuelo;
    this.estado = "buscando";
    this.encontrados = 0;
    this.fallo = null;
    this.truncado = false;
    let operacion: string;
    try {
      ({ operacionId: operacion } = await this.puertos.busqueda.buscar(this.consulta(documentoId)));
    } catch (e) {
      if (yo !== this.#vuelo) return;
      this.#fallar(e);
      return;
    }
    if (yo !== this.#vuelo) {
      void this.puertos.busqueda.cancelar(operacion).catch(() => {});
      return;
    }
    this.#operacion = operacion;
    for (;;) {
      let r;
      try {
        r = await this.puertos.busqueda.resultado(operacion);
      } catch (e) {
        if (yo === this.#vuelo) this.#fallar(e);
        return;
      }
      if (yo !== this.#vuelo) return;
      if (r.terminada) {
        this.#operacion = null;
        this.#recibir(r.grupos, r.estado ?? "completo");
        return;
      }
      await new Promise((ok) => setTimeout(ok, INTERVALO_SONDEO_MS));
      if (yo !== this.#vuelo) return;
    }
  }

  async cancelar(): Promise<void> {
    if (this.estado !== "buscando") return;
    this.#vuelo++;
    await this.#cancelarVigente();
    this.estado = "cancelada";
  }

  limpiar(): void {
    this.#vuelo++;
    void this.#cancelarVigente();
    this.estado = "inactiva";
    this.grupos = [];
    this.encontrados = 0;
    this.fallo = null;
    this.truncado = false;
  }

  cerrar(): void {
    this.#liberar();
    this.#vuelo++;
    void this.#cancelarVigente();
  }

  async #cancelarVigente(): Promise<void> {
    const op = this.#operacion;
    this.#operacion = null;
    if (op) await this.puertos.busqueda.cancelar(op).catch(() => {});
  }

  #recibir(grupos: GrupoBusqueda[], estado: "completo" | "parcial" | "cancelado"): void {
    let resto = MAX_COINCIDENCIAS;
    const visibles: GrupoBusqueda[] = [];
    let total = 0;
    for (const g of grupos) {
      total += g.coincidencias.length;
      if (resto <= 0) continue;
      const cortes = g.coincidencias.slice(0, resto);
      resto -= cortes.length;
      if (cortes.length) visibles.push({ ...g, coincidencias: cortes });
    }
    this.grupos = visibles;
    this.encontrados = total;
    this.truncado = total > MAX_COINCIDENCIAS;
    this.estado = estado === "parcial" ? "parcial" : estado === "cancelado" ? "cancelada" : "completa";
  }

  #fallar(e: unknown): void {
    this.estado = "fallida";
    this.fallo = e instanceof FalloDominio ? e.codigo : "APP-ERROR";
  }
}
