// 007 · Estado de la conversión de secuencias (UI-SCR-019, UI-DEC-012). Sin
// avisos se crea el documento nuevo al momento; con avisos se abre la
// revisión y solo «Crear documento convertido» lo crea, con la huella del
// informe aceptado. La fuente nunca se modifica (RF-108).
import type { InformeConversionDTO } from "../../shared/contratos-conversion";
import type { DocumentoDTO } from "../../shared/contratos-espacio";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosConversion } from "../../shared/puertos-conversion";

export interface OrigenConversion {
  id: string;
  nombre: string;
  revision: number;
  texto: string;
}

export interface Revision {
  origen: OrigenConversion;
  destino: string;
  informe: InformeConversionDTO;
}

export type ResultadoConversion = { tipo: "creado"; documento: DocumentoDTO } | { tipo: "revision" } | { tipo: "fallo"; codigo: string };

export class EstadoConversion {
  revision = $state<Revision | null>(null);
  error = $state<{ codigo: string; parametros?: Record<string, string> | undefined } | null>(null);
  ocupado = $state(false);

  constructor(private readonly puertos: PuertosConversion) {}

  #fallar(e: unknown): ResultadoConversion {
    const codigo = e instanceof FalloDominio ? e.codigo : "APP-ERROR";
    this.error = { codigo, parametros: e instanceof FalloDominio ? e.parametros : undefined };
    return { tipo: "fallo", codigo };
  }

  async iniciar(origen: OrigenConversion, destino: string): Promise<ResultadoConversion> {
    this.error = null;
    this.ocupado = true;
    try {
      const informe = await this.puertos.previsualizar(origen.id, origen.revision, destino);
      if (informe.avisos.length === 0) {
        const documento = await this.puertos.crear(origen.id, origen.revision, destino);
        return { tipo: "creado", documento };
      }
      this.revision = { origen, destino, informe };
      return { tipo: "revision" };
    } catch (e) {
      return this.#fallar(e);
    } finally {
      this.ocupado = false;
    }
  }

  /** Crea el documento con la huella del informe que se está revisando. */
  async crear(): Promise<ResultadoConversion> {
    const r = this.revision;
    if (!r) return { tipo: "fallo", codigo: "CNV-PERDIDAS-SIN-CONFIRMAR" };
    this.error = null;
    this.ocupado = true;
    try {
      const documento = await this.puertos.crear(r.origen.id, r.origen.revision, r.destino, r.informe.huella);
      this.revision = null;
      return { tipo: "creado", documento };
    } catch (e) {
      return this.#fallar(e);
    } finally {
      this.ocupado = false;
    }
  }

  /** Cancelar no crea nada ni toca la fuente. */
  cancelar(): void {
    this.revision = null;
    this.error = null;
  }
}
