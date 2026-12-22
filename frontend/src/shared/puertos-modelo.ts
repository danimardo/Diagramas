// Puertos de 006 (modelo DBML: sugerencias, exploración y vistas guardadas).
// Van aparte para que cada funcionalidad tenga sus dobles.
import { getContext, setContext } from "svelte";
import type {
  DiferenciasVistaDTO,
  ExploracionParametros,
  ExploracionPreviaDTO,
  RelacionLogicaDTO,
  SugerenciaDTO,
  TablaDetalleDTO,
  VistaAGuardar,
  VistaGuardadaDTO,
  VistaNombreDTO,
  VistaResumenDTO,
} from "./contratos-modelo";

export interface PuertosModelo {
  sugerencias(documentoId: string, revision: number): Promise<SugerenciaDTO[]>;
  decidir(documentoId: string, id: string, decision: "aceptar" | "rechazar" | "ocultar"): Promise<SugerenciaDTO>;
  detalle(documentoId: string, revision: number): Promise<TablaDetalleDTO[]>;
  logicas(documentoId: string, revision: number): Promise<RelacionLogicaDTO[]>;
  explorar(documentoId: string, revision: number, e: ExploracionParametros): Promise<ExploracionPreviaDTO>;
  vistas(documentoId: string, revision: number): Promise<VistaResumenDTO[]>;
  /** Vistas de un documento para el explorador: no analiza la fuente ni exige una revisión. */
  vistasGuardadas(documentoId: string): Promise<VistaNombreDTO[]>;
  guardarVista(v: VistaAGuardar): Promise<{ vistaId: string }>;
  /** 014 RF-061c: no exigen revisión ni el documento abierto. */
  renombrarVista(documentoId: string, vistaId: string, nombre: string): Promise<void>;
  borrarVista(documentoId: string, vistaId: string): Promise<void>;
  abrirVista(documentoId: string, revision: number, vistaId: string): Promise<VistaGuardadaDTO>;
  diferencias(documentoId: string, revision: number, vistaId: string): Promise<DiferenciasVistaDTO>;
  aceptarDiferencias(documentoId: string, revision: number, vistaId: string): Promise<VistaGuardadaDTO>;
}

const CLAVE = Symbol("puertos-modelo");

export function fijarPuertosModelo(p: PuertosModelo): void {
  setContext(CLAVE, p);
}

/** Puertos del modelo; undefined si la ventana no los fijó (arnés aislado). */
export function usarPuertosModelo(): PuertosModelo | undefined {
  return getContext<PuertosModelo | undefined>(CLAVE);
}
