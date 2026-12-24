// 004 T019 (R1-03) · Sincronización de la vista del editor con la fuente de
// Go (002). Una cola por documento con una sola petición AplicarCambios en
// vuelo; los cambios locales se componen mientras tanto. Ante
// DOC-REVISION-OBSOLETA se lee el texto vigente, se calcula lo recibido y se
// rebasan los cambios pendientes con ChangeSet.map: ninguna pulsación se pierde.
// No conoce la vista: el editor le pasa los ChangeSet y recibe los remotos.
import { ChangeSet, Text } from "@codemirror/state";
import type { Cambio } from "../../shared/contratos-espacio";
import { FalloDominio } from "../../shared/puertos";
import { cambioMinimo } from "../proyectos/espacio.svelte";

export interface PuertoSincronizacion {
  aplicar(s: { revisionBase: number; cambios: Cambio[]; grupo: string }): Promise<{ revision: number }>;
  /** Texto y revisión vigentes en Go. */
  leer(): Promise<{ texto: string; revision: number }>;
}

export interface OpcionesSincronizacion {
  texto: string;
  revision: number;
  puerto: PuertoSincronizacion;
  /** Cambios que llegan de fuera, en coordenadas del documento que ve la vista. */
  alRemoto: (c: ChangeSet) => void;
  /** Texto y revisión confirmados por Go; `propio` indica que son cambios de esta vista. */
  alConfirmar?: (texto: string, revision: number, propio: boolean) => void;
  /** Código del último fallo que no es de revisión; null al recuperarse. */
  alError?: (codigo: string | null) => void;
  /** Texto y revisión que el espacio conoce, para ponerse al día tras una petición. */
  externo?: () => { texto: string; revision: number } | null;
  ahora?: () => number;
}

interface Transicion {
  de: number;
  a: number;
  cambios: ChangeSet;
}

/** Revisiones conservadas para trasladar diagnósticos tardíos. */
const MAX_REGISTRO = 256;
/** Pausa que abre un paso nuevo de deshacer. */
const PAUSA_GRUPO_MS = 1000;

/** Cambios de un ChangeSet de atrás hacia delante: Go los aplica en orden sobre la misma base. */
export function aCambios(c: ChangeSet): Cambio[] {
  const lista: Cambio[] = [];
  c.iterChanges((desde, hasta, _d, _h, texto) => {
    lista.push({ desde, hasta, texto: texto.toString() });
  });
  return lista.reverse();
}

function codigoDe(e: unknown): string {
  return e instanceof FalloDominio ? e.codigo : "APP-ERROR";
}

export class Sincronizador {
  #doc: Text;
  #revision: number;
  #vuelo: ChangeSet | null = null;
  #pendiente: ChangeSet | null = null;
  #registro: Transicion[] = [];
  #activo = false;
  #detenido = false;
  #grupo = 0;
  #ultima = Number.NEGATIVE_INFINITY;
  #esperas: (() => void)[] = [];
  #cerrado = false;
  #error: string | null = null;
  readonly #o: OpcionesSincronizacion;
  readonly #ahora: () => number;

  constructor(o: OpcionesSincronizacion) {
    this.#o = o;
    this.#doc = Text.of(o.texto.split("\n"));
    this.#revision = o.revision;
    this.#ahora = o.ahora ?? Date.now;
  }

  /** Revisión confirmada por Go. */
  get revision(): number {
    return this.#revision;
  }
  get textoConfirmado(): string {
    return this.#doc.toString();
  }
  /** Hay cambios sin confirmar. */
  get pendiente(): boolean {
    return this.#vuelo !== null || (this.#pendiente !== null && !this.#pendiente.empty);
  }
  get error(): string | null {
    return this.#error;
  }

  /** Cambio hecho por la persona sobre el documento que ve la vista. */
  local(c: ChangeSet): void {
    if (c.empty || this.#cerrado) return;
    const ahora = this.#ahora();
    let abre = ahora - this.#ultima > PAUSA_GRUPO_MS;
    c.iterChanges((_d, _h, _a, _b, texto) => {
      const t = texto.toString();
      if (t === "" || /\s/.test(t)) abre = true;
    });
    if (abre) this.#grupo++;
    this.#ultima = ahora;
    this.#pendiente = this.#pendiente ? this.#pendiente.compose(c) : c;
    this.#detenido = false;
    void this.#bombear();
  }

  /** Resuelve cuando no queda nada en vuelo ni pendiente (o tras un fallo que detiene el envío). */
  vaciar(): Promise<void> {
    if (!this.#activo && (this.#detenido || !this.#pendiente || this.#pendiente.empty)) return Promise.resolve();
    return new Promise((resolver) => this.#esperas.push(resolver));
  }

  /** Deja de enviar y de avisar a la vista. Lo ya enviado sigue su curso. */
  cerrar(): void {
    this.#cerrado = true;
  }

  /** Ponerse al día con el texto que Go dice tener, si es más nuevo y no hay petición en vuelo. */
  async externo(x: { texto: string; revision: number }): Promise<void> {
    if (this.#vuelo || this.#activo || x.revision <= this.#revision) return;
    this.#rebasar(x.texto, x.revision, this.#pendiente);
    void this.#bombear();
  }

  /** Igual que externo, con lo que el espacio conoce. */
  async reconciliar(): Promise<void> {
    const x = this.#o.externo?.();
    if (x) await this.externo(x);
  }

  /** Cambios que llevan un texto de la revisión dada al que ve la vista; null si ya no se conservan. */
  cambiosDesde(revision: number): ChangeSet | null {
    let c: ChangeSet | null = null;
    if (revision !== this.#revision) {
      const i = this.#registro.findIndex((t) => t.de === revision);
      if (i < 0) return null;
      for (const t of this.#registro.slice(i)) c = c ? c.compose(t.cambios) : t.cambios;
    }
    for (const p of [this.#vuelo, this.#pendiente]) {
      if (p && !p.empty) c = c ? c.compose(p) : p;
    }
    return c ?? ChangeSet.empty(this.#doc.length);
  }

  #avisarError(codigo: string | null): void {
    if (codigo === this.#error) return;
    this.#error = codigo;
    this.#o.alError?.(codigo);
  }

  #confirmar(revision: number): void {
    const v = this.#vuelo!;
    this.#registrar(this.#revision, revision, v);
    this.#doc = v.apply(this.#doc);
    this.#revision = revision;
    this.#vuelo = null;
    this.#o.alConfirmar?.(this.#doc.toString(), revision, true);
  }

  #registrar(de: number, a: number, cambios: ChangeSet): void {
    this.#registro.push({ de, a, cambios });
    if (this.#registro.length > MAX_REGISTRO) this.#registro.shift();
  }

  /** Lo recibido (X, sobre el confirmado) se aplica a la vista y lo local (P) se rebasa sobre ello. */
  #rebasar(texto: string, revision: number, local: ChangeSet | null): void {
    const antes = this.#doc.toString();
    const c = cambioMinimo(antes, texto);
    const x = c ? ChangeSet.of({ from: c.desde, to: c.hasta, insert: c.texto }, this.#doc.length) : ChangeSet.empty(this.#doc.length);
    const p = local && !local.empty ? local : null;
    if (!x.empty && !this.#cerrado) this.#o.alRemoto(p ? x.map(p, false) : x);
    this.#pendiente = p ? p.map(x, true) : null;
    if (this.#pendiente?.empty) this.#pendiente = null;
    this.#registrar(this.#revision, revision, x);
    this.#doc = Text.of(texto.split("\n"));
    this.#revision = revision;
    this.#o.alConfirmar?.(texto, revision, false);
  }

  async #bombear(): Promise<void> {
    if (this.#activo) return;
    this.#activo = true;
    try {
      while (!this.#detenido && this.#pendiente) {
        if (this.#pendiente.empty) {
          this.#pendiente = null;
          break;
        }
        this.#vuelo = this.#pendiente;
        this.#pendiente = null;
        try {
          const r = await this.#o.puerto.aplicar({ revisionBase: this.#revision, cambios: aCambios(this.#vuelo), grupo: `g${this.#grupo}` });
          this.#confirmar(r.revision);
          this.#avisarError(null);
        } catch (e) {
          await this.#fallo(e);
        }
        await this.reconciliar();
      }
    } finally {
      this.#activo = false;
      const esperas = this.#esperas;
      this.#esperas = [];
      for (const f of esperas) f();
    }
  }

  async #fallo(e: unknown): Promise<void> {
    const v = this.#vuelo!;
    const todo = this.#pendiente ? v.compose(this.#pendiente) : v;
    this.#vuelo = null;
    this.#pendiente = todo;
    if (codigoDe(e) === "DOC-REVISION-OBSOLETA") {
      try {
        const r = await this.#o.puerto.leer();
        // Lo tecleado durante la lectura ya está compuesto en #pendiente: se rebasa eso,
        // no la copia anterior a la petición.
        this.#rebasar(r.texto, r.revision, this.#pendiente);
        return;
      } catch (e2) {
        this.#detenido = true;
        this.#avisarError(codigoDe(e2));
        return;
      }
    }
    // Otro fallo: el texto local se conserva y no se reintenta hasta la siguiente edición.
    this.#detenido = true;
    this.#avisarError(codigoDe(e));
  }
}
