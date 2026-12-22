// Puertos falsos de 003 programables desde la página (TESTING.md: interfaz
// aislada con dobles enumerados). Solo existen en la entrada de pruebas.
import type { EscenaListaEvento, ResultadoEscenaDTO, SolicitudEscenaDTO } from "../shared/contratos-escena";
import { FalloDominio } from "../shared/puertos";
import type { PuertosEscena } from "../shared/puertos-escena";

export interface DoblesEscena {
  puertos: PuertosEscena;
  /** Solicitudes recibidas y operaciones canceladas, en orden. */
  solicitudes: SolicitudEscenaDTO[];
  canceladas: string[];
  /** Termina la operación con un resultado y avisa a la vista. */
  terminar(operacionId: string, r: Omit<ResultadoEscenaDTO, "operacionId" | "terminada">): void;
  /** La próxima solicitud falla con un código de dominio. */
  fallarSolicitud(codigo: string): void;
  /** Al cancelar, la operación termina como cancelada (por defecto, sí). */
  cancelacionAutomatica: boolean;
}

export function crearDoblesEscena(documentoId: string): DoblesEscena {
  const resultados = new Map<string, ResultadoEscenaDTO>();
  const revisiones = new Map<string, number>();
  let n = 0;
  let aviso: ((e: EscenaListaEvento) => void) | null = null;
  let fallo: string | null = null;

  const publicar = (operacionId: string, r: Omit<ResultadoEscenaDTO, "operacionId" | "terminada">) => {
    resultados.set(operacionId, { operacionId, terminada: true, ...r });
    aviso?.({ documentoId, revision: revisiones.get(operacionId) ?? 0, operacionId });
  };

  const d: DoblesEscena = {
    solicitudes: [],
    canceladas: [],
    cancelacionAutomatica: true,
    terminar: publicar,
    fallarSolicitud: (codigo) => {
      fallo = codigo;
    },
    puertos: {
      solicitar: async (s) => {
        if (fallo) {
          const codigo = fallo;
          fallo = null;
          throw new FalloDominio({ codigo });
        }
        d.solicitudes.push(s);
        n += 1;
        const id = `op-${n}`;
        revisiones.set(id, s.revision);
        return { operacionId: id };
      },
      resultado: async (op) => resultados.get(op) ?? { operacionId: op, terminada: false, diagnosticos: [] },
      cancelar: async (op) => {
        d.canceladas.push(op);
        if (d.cancelacionAutomatica) publicar(op, { estado: "cancelada", diagnosticos: [] });
      },
      alEscenaLista: (cb) => {
        aviso = cb;
        return () => {
          aviso = null;
        };
      },
    },
  };
  return d;
}
