// Dobles en memoria de los puertos de 011 para las pruebas de componente.
import { vi } from "vitest";
import { FalloDominio } from "../../shared/puertos";
import type { PlanExportacionDTO, PropuestaImportacionDTO, ProgresoExportacionDTO } from "../../shared/contratos-intercambio";
import type { PuertosIntercambio } from "../../shared/puertos-intercambio";

export function plan(parcial: Partial<PlanExportacionDTO> = {}): PlanExportacionDTO {
  return { planId: "plan-1", entradas: [{ documento: "d1", nombre: "ventas", formato: "png", destino: "ventas.png", paginas: 0, existe: false, anchoPx: 800, altoPx: 600 }], avisos: [], incompletos: [], caduca: "2026-12-21T12:00:00Z", ...parcial };
}

export function propuesta(parcial: Partial<PropuestaImportacionDTO> = {}): PropuestaImportacionDTO {
  return {
    propuestaId: "prop-1",
    origen: "sql",
    dialecto: "postgresql",
    objetos: [
      { id: "t:clientes", tipo: "tabla", etiqueta: "clientes", seleccionado: true, perdidas: [] },
      { id: "t:pedidos", tipo: "tabla", etiqueta: "pedidos", seleccionado: true, perdidas: ["trigger"] },
    ],
    sentenciasNoInterpretadas: [{ linea: 9, texto: "CREATE FUNCTION f()" }],
    errores: [{ codigo: "SQL-SENTENCIA-NO-VALIDA", linea: 4, parametros: undefined }],
    avisos: [],
    ...parcial,
  };
}

export interface DoblesIntercambio {
  puertos: PuertosIntercambio;
  planificar: ReturnType<typeof vi.fn>;
  exportar: ReturnType<typeof vi.fn>;
  dimensiones: ReturnType<typeof vi.fn>;
  analizar: ReturnType<typeof vi.fn>;
  confirmar: ReturnType<typeof vi.fn>;
  emitir(p: ProgresoExportacionDTO): void;
}

export function crearDoblesIntercambio(): DoblesIntercambio {
  let oyente: ((p: ProgresoExportacionDTO) => void) | null = null;
  const planificar = vi.fn(async () => plan());
  const exportar = vi.fn(async () => ({ tareaId: "t1" }));
  const dimensiones = vi.fn(async () => ({ ancho: 800, alto: 600, memoriaMb: 4, avisos: [] as { codigo: string; parametros: Record<string, string> | undefined }[] }));
  const analizar = vi.fn(async (_ruta: string, dialecto?: string) => {
    if (!dialecto) throw new FalloDominio({ codigo: "IMP-DIALECTO-AMBIGUO", parametros: { candidatos: "postgresql,mysql" } });
    return propuesta({ dialecto });
  });
  const confirmar = vi.fn(async () => ({ id: "doc-nuevo", nombre: "importado.dbml", tipo: "dbml", revision: 1, texto: "", estado: "limpio", soloLectura: false }) as never);
  const puertos: PuertosIntercambio = {
    exportacion: {
      planificar,
      exportar,
      dimensiones,
      previsualizar: async () => ({ png: "iVBORw0KGgo=", paginas: 2 }),
      perfiles: async () => [{ nombre: "publico", manual: ["modelos/a.dbml", "modelos/b.dbml"], excluidos: ["modelos/b.dbml"], formatos: ["pdf"], fuente: true }],
      plantillas: async () => [{ id: "sobria", nombre: "Sobria", primario: "#334155", acento: "#64748b" }],
      alProgreso: (cb) => {
        oyente = cb;
        return () => (oyente = null);
      },
    },
    importacion: { analizar, confirmar, exportarDDL: async () => [], exportarDrawio: async () => [] },
  };
  return { puertos, planificar, exportar, dimensiones, analizar, confirmar, emitir: (p) => oyente?.(p) };
}
