// 003 · Estado de la escena por documento (RF-102; UI-EST-001, 004 y 009).
// Solo aplica el resultado de la operación vigente de cada documento; la
// escena anterior sigue visible mientras llega la nueva o si se cancela.
import { SvelteMap } from "svelte/reactivity";
import { resultadoEscenaDTO, type DiagnosticoDTO, type EscenaDTO, type OpcionesEscenaDTO, type SolicitudEscenaDTO } from "../../shared/contratos-escena";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosEscena } from "../../shared/puertos-escena";

/** Retardo antes de mostrar el progreso (UI-EST-001). */
export const RETARDO_PROGRESO_MS = 500;

export interface VistaEscena {
  escena: EscenaDTO | null;
  obsoleta: boolean;
  progreso: boolean;
  actividad: "inactiva" | "en-curso" | "terminada" | "cancelado" | "fallida";
  diagnosticos: DiagnosticoDTO[];
  primerError: { desde: number; hasta: number } | null;
  demasiadoGrande: boolean;
  fallo: string | null;
}

const VACIA: VistaEscena = {
  escena: null, obsoleta: false, progreso: false, actividad: "inactiva",
  diagnosticos: [], primerError: null, demasiadoGrande: false, fallo: null,
};

interface EnCurso {
  revision: number;
  operacionId: string | null;
  temporizador: ReturnType<typeof setTimeout>;
}

export class EstadoEscena {
  #vistas = new SvelteMap<string, VistaEscena>();
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- contabilidad interna, la vista lee #vistas
  #curso = new Map<string, EnCurso>();
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- avisos de operaciones aún sin identificador conocido
  #listas = new Set<string>();
  #liberar: () => void;

  constructor(private readonly puertos: PuertosEscena) {
    this.#liberar = puertos.alEscenaLista((e) => {
      const c = this.#curso.get(e.documentoId);
      if (c && c.operacionId === e.operacionId) void this.#recoger(e.documentoId, c);
      else if (!c || c.operacionId === null) this.#listas.add(e.operacionId);
    });
  }

  de(documentoId: string): VistaEscena {
    return this.#vistas.get(documentoId) ?? VACIA;
  }

  #fijar(documentoId: string, cambios: Partial<VistaEscena>): void {
    this.#vistas.set(documentoId, { ...this.de(documentoId), ...cambios });
  }

  async solicitar(s: { documentoId: string; revision: number; lenguaje: SolicitudEscenaDTO["lenguaje"]; opciones?: OpcionesEscenaDTO }): Promise<void> {
    const previa = this.#curso.get(s.documentoId);
    if (previa) this.#soltar(s.documentoId, previa, true);
    const c: EnCurso = {
      revision: s.revision, operacionId: null,
      temporizador: setTimeout(() => {
        if (this.#curso.get(s.documentoId) === c) this.#fijar(s.documentoId, { progreso: true });
      }, RETARDO_PROGRESO_MS),
    };
    this.#curso.set(s.documentoId, c);
    this.#fijar(s.documentoId, { actividad: "en-curso", fallo: null });
    let op: string;
    try {
      ({ operacionId: op } = await this.puertos.solicitar({ documentoId: s.documentoId, revision: s.revision, lenguaje: s.lenguaje, opciones: s.opciones ?? {} }));
    } catch (e) {
      if (this.#curso.get(s.documentoId) !== c) return;
      this.#soltar(s.documentoId, c, false);
      this.#fijar(s.documentoId, { actividad: "fallida", progreso: false, fallo: e instanceof FalloDominio ? e.codigo : "APP-RESPUESTA-INVALIDA" });
      return;
    }
    if (this.#curso.get(s.documentoId) !== c) {
      void this.puertos.cancelar(op).catch(() => {});
      return;
    }
    c.operacionId = op;
    if (this.#listas.delete(op)) await this.#recoger(s.documentoId, c);
  }

  /** Cancela la operación en curso del documento; la escena se conserva. */
  async cancelar(documentoId: string): Promise<void> {
    const c = this.#curso.get(documentoId);
    if (c?.operacionId) await this.puertos.cancelar(c.operacionId).catch(() => {});
  }

  #soltar(documentoId: string, c: EnCurso, cancelar: boolean): void {
    clearTimeout(c.temporizador);
    if (this.#curso.get(documentoId) === c) this.#curso.delete(documentoId);
    if (cancelar && c.operacionId) void this.puertos.cancelar(c.operacionId).catch(() => {});
  }

  async #recoger(documentoId: string, c: EnCurso): Promise<void> {
    if (!c.operacionId) return;
    let bruto;
    try {
      bruto = await this.puertos.resultado(c.operacionId);
    } catch (e) {
      if (this.#curso.get(documentoId) !== c) return;
      this.#soltar(documentoId, c, false);
      this.#fijar(documentoId, { actividad: "fallida", progreso: false, fallo: e instanceof FalloDominio ? e.codigo : "APP-RESPUESTA-INVALIDA" });
      return;
    }
    const r = resultadoEscenaDTO.parse(bruto);
    if (!r.terminada || this.#curso.get(documentoId) !== c) return;
    this.#soltar(documentoId, c, false);
    const previa = this.de(documentoId);
    if (r.estado === "cancelada") {
      this.#fijar(documentoId, { actividad: "cancelado", progreso: false });
      return;
    }
    const error = r.diagnosticos.find((d) => d.gravedad === "error" && d.rango);
    const escena = r.escena ?? previa.escena;
    this.#fijar(documentoId, {
      escena,
      obsoleta: escena !== null && (r.escena ? r.escena.estado === "obsoleta" : true),
      progreso: false,
      actividad: r.estado === "fallida" ? "fallida" : "terminada",
      diagnosticos: r.diagnosticos,
      primerError: error?.rango ?? null,
      demasiadoGrande: r.diagnosticos.some((d) => d.codigo === "REN-TOPE-SUPERADO"),
      fallo: null,
    });
  }

  cerrar(): void {
    this.#liberar();
    for (const [doc, c] of this.#curso) this.#soltar(doc, c, false);
  }
}
