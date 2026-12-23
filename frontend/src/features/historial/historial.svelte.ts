// 010 · Historial del documento (UI-SCR-020, UI-DEC-013): pasos de código y
// lienzo del historial compartido, previsualización sin cambiar el documento
// y restauración que conserva el estado abandonado como versión recuperable.
import type { EntradaHistorialDTO, PuntoDTO } from "../../shared/contratos-edicion";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosEdicion } from "../../shared/puertos-edicion";

/** Etiqueta del punto que Go crea antes de restaurar (history.EtiquetaPrevia). */
export const ETIQUETA_PREVIA = "previo-a-operacion";
/** Etiqueta de la versión de un guardado manual (history.EtiquetaGuardado). */
export const ETIQUETA_GUARDADO = "guardado";

export interface Previa {
  puntoId: string;
  texto: string;
  /** Instante y descripción de lo que se previsualiza, para la etiqueta. */
  titulo: string;
}

export class EstadoHistorial {
  entradas = $state<EntradaHistorialDTO[]>([]);
  recuperables = $state<PuntoDTO[]>([]);
  previa = $state<Previa | null>(null);
  /** Código de dominio del último fallo, o null. */
  fallo = $state<string | null>(null);
  /** Última restauración aplicada: anuncia que el estado abandonado se conservó. */
  restaurado = $state(false);
  /** Anuncia el punto manual recién creado. */
  creado = $state(false);
  cargando = $state(false);
  #seq = 0;

  constructor(private readonly puertos: PuertosEdicion) {}

  async cargar(documentoId: string): Promise<void> {
    const n = ++this.#seq;
    this.cargando = true;
    try {
      const [entradas, puntos] = await Promise.all([this.puertos.historial.entradas(documentoId), this.puertos.historial.puntos(documentoId)]);
      if (n !== this.#seq) return;
      this.entradas = entradas;
      // Los borradores y las copias de emergencia tienen su propia recuperación.
      this.recuperables = puntos.filter((p) => p.clase === "manual" || p.clase === "automatico").reverse();
      this.fallo = null;
    } catch (e) {
      if (n === this.#seq) this.fallo = e instanceof FalloDominio ? e.codigo : "APP-ERROR";
    } finally {
      if (n === this.#seq) this.cargando = false;
    }
  }

  /** Cambia de documento: no se arrastra la previsualización del anterior. */
  reiniciar(): void {
    this.#seq++;
    this.entradas = [];
    this.recuperables = [];
    this.previa = null;
    this.fallo = null;
    this.restaurado = false;
    this.creado = false;
  }

  /** Punto manual del texto vigente (002 RF-010). `antes` envía lo pendiente del editor. */
  async crearPunto(documentoId: string, antes?: () => Promise<unknown>): Promise<void> {
    this.creado = false;
    this.restaurado = false;
    try {
      await antes?.();
      await this.puertos.historial.crearPunto(documentoId);
      await this.cargar(documentoId);
      this.creado = true;
    } catch (e) {
      this.fallo = e instanceof FalloDominio ? e.codigo : "APP-ERROR";
    }
  }

  async previsualizar(puntoId: string, titulo: string): Promise<void> {
    this.restaurado = false;
    try {
      const r = await this.puertos.historial.previsualizar(puntoId);
      this.previa = { puntoId, texto: r.texto, titulo };
      this.fallo = null;
    } catch (e) {
      this.previa = null;
      this.fallo = e instanceof FalloDominio ? e.codigo : "APP-ERROR";
    }
  }

  /** Escape: vuelve al estado actual sin tocar el documento. */
  salirDePrevia(): void {
    this.previa = null;
  }

  /** Aplica la previsualización. Devuelve true si el documento cambió. */
  async restaurar(documentoId: string): Promise<boolean> {
    const previa = this.previa;
    if (!previa) return false;
    try {
      await this.puertos.historial.restaurar(previa.puntoId);
      this.previa = null;
      this.restaurado = true;
      this.fallo = null;
      await this.cargar(documentoId);
      return true;
    } catch (e) {
      this.fallo = e instanceof FalloDominio ? e.codigo : "APP-ERROR";
      return false;
    }
  }
}
