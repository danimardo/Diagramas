// 010 · Estado de la edición desde la interfaz: matriz de capacidades del
// documento activo, propuestas (Proponer y Renombrar), revisión previa
// (UI-SCR-008), aplicación y deshacer conjunto. Las reglas viven en Go; aquí
// solo se encadenan las llamadas y se conserva lo que la interfaz muestra.
import type { AplicacionDTO, CapacidadDTO, GrupoCambiosDTO, OperacionGraficaEntrada, PropuestaEdicionDTO } from "../../shared/contratos-edicion";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosEdicion } from "../../shared/puertos-edicion";

export interface Fallo {
  codigo: string;
  parametros?: Record<string, string> | undefined;
}

export type Resultado = { tipo: "aplicado"; aplicacion: AplicacionDTO } | { tipo: "revision" } | { tipo: "complemento" } | { tipo: "fallo"; fallo: Fallo };

export interface Revision {
  propuesta: PropuestaEdicionDTO;
  /** Texto de cabecera: «Renombrar clientes → cuentas». */
  titulo: string;
  documentoId: string;
}

export interface Informe {
  aplicados: number;
  omitidos: { grupoId: string; documentos: string[]; motivo?: string | undefined; codigo?: string | undefined }[];
  operacionId?: string | undefined;
  /** Documentos que cambiaron, para el aviso. */
  documentos: string[];
}

function aFallo(e: unknown): Fallo {
  if (e instanceof FalloDominio) return { codigo: e.codigo, parametros: e.parametros };
  return { codigo: "APP-ERROR" };
}

export class EstadoEdicion {
  capacidades = $state<CapacidadDTO[]>([]);
  revision = $state<Revision | null>(null);
  /** Resultado de la última aplicación, para el informe y «Deshacer». */
  informe = $state<Informe | null>(null);
  /** Aviso de la última operación fallida o del último deshacer. */
  aviso = $state<{ tipo: "error" | "info"; fallo?: Fallo; texto?: string } | null>(null);
  /** Cada pulsación de F2 (o de «Renombrar») incrementa el contador; el inspector abre el campo. */
  renombrarSolicitado = $state(0);
  #seq = 0;

  constructor(private readonly puertos: PuertosEdicion) {}

  async cargarCapacidades(documentoId: string): Promise<void> {
    const n = ++this.#seq;
    try {
      const cs = await this.puertos.capacidades(documentoId);
      if (n === this.#seq) this.capacidades = cs;
    } catch {
      if (n === this.#seq) this.capacidades = [];
    }
  }

  pedirRenombrar(): void {
    this.renombrarSolicitado++;
  }

  limpiarAviso(): void {
    this.aviso = null;
    this.informe = null;
  }

  /** Renombra con referencias en el proyecto: aplica al momento o abre la revisión. */
  async renombrar(documentoId: string, elementoId: string, nombre: string, titulo: string): Promise<Resultado> {
    this.limpiarAviso();
    try {
      const p = await this.puertos.renombrar({ documentoId, elementoId, nombre, ambito: "proyecto" });
      return await this.#resolver(p, titulo, documentoId);
    } catch (e) {
      return { tipo: "fallo", fallo: aFallo(e) };
    }
  }

  /** Propone una operación gráfica con efectos en la fuente. */
  async proponer(op: OperacionGraficaEntrada, titulo: string): Promise<Resultado> {
    this.limpiarAviso();
    try {
      const p = await this.puertos.proponer(op);
      return await this.#resolver(p, titulo, op.documentoId);
    } catch (e) {
      const fallo = aFallo(e);
      this.aviso = { tipo: "error", fallo };
      return { tipo: "fallo", fallo };
    }
  }

  async #resolver(p: PropuestaEdicionDTO, titulo: string, documentoId: string): Promise<Resultado> {
    if (p.soloComplemento) {
      await this.puertos.descartar(p.id).catch(() => {});
      return { tipo: "complemento" };
    }
    if (p.requiereRevision) {
      this.revision = { propuesta: p, titulo, documentoId };
      return { tipo: "revision" };
    }
    // Aplicación inmediata: un documento, sin regeneración ni ambigüedad.
    const aplicacion = await this.puertos.aplicar(p.id);
    this.#informar(aplicacion, p.grupos);
    return { tipo: "aplicado", aplicacion };
  }

  #informar(a: AplicacionDTO, grupos: GrupoCambiosDTO[] = []): void {
    const omitidos = a.grupos
      .filter((g) => g.estado !== "aplicado")
      .map((g) => ({ grupoId: g.grupoId, documentos: grupos.find((x) => x.id === g.grupoId)?.documentos ?? [], motivo: g.motivo, codigo: g.codigo }));
    this.informe = { aplicados: a.grupos.filter((g) => g.estado === "aplicado").length, omitidos, operacionId: a.operacionId, documentos: Object.keys(a.revisiones) };
  }

  /** Aplica la revisión con la selección elegida. */
  async aplicar(ocurrencias: number[] | undefined, grupos: string[] | undefined): Promise<Resultado> {
    const rev = this.revision;
    if (!rev) return { tipo: "fallo", fallo: { codigo: "EDI-PROPUESTA-DESCONOCIDA" } };
    try {
      // El diálogo ya mostró las tablas y expresiones afectadas: aplicar es la confirmación.
      const aplicacion = await this.puertos.aplicar(rev.propuesta.id, {
        ...(ocurrencias ? { ocurrencias } : {}),
        ...(grupos ? { grupos } : {}),
        ...(rev.propuesta.tablasAfectadas.length + rev.propuesta.expresionesAfectadas.length > 0 ? { confirmarAfectadas: true } : {}),
      });
      this.revision = null;
      this.#informar(aplicacion, rev.propuesta.grupos);
      return { tipo: "aplicado", aplicacion };
    } catch (e) {
      const fallo = aFallo(e);
      // Una propuesta caducada o ya aplicada no se puede reintentar: se cierra la revisión.
      if (fallo.codigo === "EDI-PROPUESTA-CADUCADA" || fallo.codigo === "EDI-PROPUESTA-DESCONOCIDA") this.revision = null;
      this.aviso = { tipo: "error", fallo };
      return { tipo: "fallo", fallo };
    }
  }

  /** Cancela la revisión: la fuente conserva sus bytes. */
  async cancelar(): Promise<void> {
    const rev = this.revision;
    this.revision = null;
    if (rev) await this.puertos.descartar(rev.propuesta.id).catch(() => {});
  }

  /** Deshace en conjunto la última operación; si un documento cambió después, no toca nada. */
  async deshacer(): Promise<boolean> {
    const op = this.informe?.operacionId;
    if (!op) return false;
    try {
      await this.puertos.deshacerOperacion(op);
      this.informe = null;
      this.aviso = { tipo: "info", texto: "deshecho" };
      return true;
    } catch (e) {
      this.aviso = { tipo: "error", fallo: aFallo(e) };
      return false;
    }
  }
}
