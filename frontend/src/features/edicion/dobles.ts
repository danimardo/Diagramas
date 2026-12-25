// Dobles de PuertosEdicion para las pruebas de componente de 010.
import { vi } from "vitest";
import type { AplicacionDTO, CapacidadDTO, PropuestaEdicionDTO } from "../../shared/contratos-edicion";
import type { PuertosEdicion } from "../../shared/puertos-edicion";

export const propuestaVacia = (extra: Partial<PropuestaEdicionDTO> = {}): PropuestaEdicionDTO => ({
  id: "p1", operacion: "renombrar", documentos: [], ocurrencias: [], grupos: [], noLeidos: [], tablasAfectadas: [], expresionesAfectadas: [], sinForma: [], soloComplemento: false, requiereRevision: false, ...extra,
});
export const aplicacion = (extra: Partial<AplicacionDTO> = {}): AplicacionDTO => ({ revisiones: { d1: 2 }, operacionId: "op1", grupos: [{ grupoId: "g", estado: "aplicado" }], ...extra });

export const CAPACIDADES_DBML: CapacidadDTO[] = [
  { lenguaje: "dbml", operacion: "mover", estado: "admitida" },
  { lenguaje: "dbml", operacion: "renombrar-tabla", estado: "admitida" },
  { lenguaje: "dbml", operacion: "borrar-tabla", estado: "con-diferencias" },
  { lenguaje: "dbml", operacion: "mover-columna", estado: "no-admitida", motivo: "ambigua" },
];

export function puertosEdicion(extra: Partial<PuertosEdicion> = {}): PuertosEdicion {
  return {
    capacidades: vi.fn(() => Promise.resolve(CAPACIDADES_DBML)),
    proponer: vi.fn(() => Promise.resolve(propuestaVacia())),
    renombrar: vi.fn(() => Promise.resolve(propuestaVacia())),
    aplicar: vi.fn(() => Promise.resolve(aplicacion())),
    descartar: vi.fn(() => Promise.resolve()),
    deshacerOperacion: vi.fn(() => Promise.resolve(aplicacion())),
    historial: {
      entradas: vi.fn(() => Promise.resolve([])),
      puntos: vi.fn(() => Promise.resolve([])),
      crearPunto: vi.fn(() => Promise.resolve({ id: "pt9", documentoId: "d1", clase: "manual" as const, creado: "2026-12-21T11:00:00Z", tamano: 3 })),
      previsualizar: vi.fn(() => Promise.resolve({ punto: { id: "paso:1:d1", documentoId: "d1", clase: "", creado: "", tamano: 3 }, texto: "abc" })),
      restaurar: vi.fn(() => Promise.resolve({ revision: 5 })),
    },
    ...extra,
  };
}
