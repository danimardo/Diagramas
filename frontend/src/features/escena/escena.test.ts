// 003 · Estado de la escena en la vista (RF-102, UI-EST-001, 004 y 009):
// progreso a partir de 500 ms, solo se aplica el resultado de la revisión
// propia, la obsoleta conserva la última escena válida y la cancelada no
// borra nada. Con dobles de los puertos.
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ResultadoEscenaDTO, SolicitudEscenaDTO } from "../../shared/contratos-escena";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosEscena } from "../../shared/puertos-escena";
import { EstadoEscena } from "./escena.svelte";

const DOC = "doc-1";

function escena(revision: number, estado: "vigente" | "obsoleta" = "vigente") {
  return {
    documentoId: DOC, revision, estado, motor: { nombre: "prueba", version: "1" },
    elementos: [{ id: "tabla:a", tipo: "tabla", geometria: { x: 0, y: 0, ancho: 10, alto: 10 } }],
    relaciones: [], limites: { x: 0, y: 0, ancho: 10, alto: 10 },
  };
}

function dobles() {
  const resultados = new Map<string, ResultadoEscenaDTO>();
  let n = 0;
  let aviso: ((d: { documentoId: string; revision: number; operacionId: string }) => void) | null = null;
  const solicitudes: SolicitudEscenaDTO[] = [];
  const canceladas: string[] = [];
  const puertos: PuertosEscena = {
    solicitar: vi.fn(async (s: SolicitudEscenaDTO) => {
      solicitudes.push(s);
      n += 1;
      return { operacionId: `op-${n}` };
    }),
    resultado: vi.fn(async (op: string) => resultados.get(op) ?? { operacionId: op, terminada: false, diagnosticos: [] }),
    cancelar: vi.fn(async (op: string) => {
      canceladas.push(op);
    }),
    alEscenaLista: (cb) => {
      aviso = cb;
      return () => (aviso = null);
    },
  };
  const terminar = (op: string, revision: number, r: Omit<ResultadoEscenaDTO, "operacionId" | "terminada">) => {
    resultados.set(op, { operacionId: op, terminada: true, ...r });
    aviso?.({ documentoId: DOC, revision, operacionId: op });
  };
  return { puertos, solicitudes, canceladas, terminar };
}

describe("EstadoEscena", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("muestra el progreso solo a partir de 500 ms y aplica la escena (UI-TEST-020)", async () => {
    const d = dobles();
    const e = new EstadoEscena(d.puertos);
    await e.solicitar({ documentoId: DOC, revision: 1, lenguaje: "dbml" });
    expect(d.solicitudes[0]).toEqual({ documentoId: DOC, revision: 1, lenguaje: "dbml", opciones: {} });
    expect(e.de(DOC).progreso).toBe(false);
    await vi.advanceTimersByTimeAsync(499);
    expect(e.de(DOC).progreso).toBe(false);
    await vi.advanceTimersByTimeAsync(1);
    expect(e.de(DOC).progreso).toBe(true);
    d.terminar("op-1", 1, { estado: "terminada", escena: escena(1), diagnosticos: [] });
    await vi.runAllTimersAsync();
    const s = e.de(DOC);
    expect(s.progreso).toBe(false);
    expect(s.escena?.revision).toBe(1);
    expect(s.obsoleta).toBe(false);
    e.cerrar();
  });

  it("una revisión nueva cancela la anterior y descarta su resultado tardío", async () => {
    const d = dobles();
    const e = new EstadoEscena(d.puertos);
    await e.solicitar({ documentoId: DOC, revision: 1, lenguaje: "dbml" });
    await e.solicitar({ documentoId: DOC, revision: 2, lenguaje: "dbml" });
    expect(d.canceladas).toEqual(["op-1"]);
    d.terminar("op-1", 1, { estado: "terminada", escena: escena(1), diagnosticos: [] });
    await vi.runAllTimersAsync();
    expect(e.de(DOC).escena).toBeNull();
    d.terminar("op-2", 2, { estado: "terminada", escena: escena(2), diagnosticos: [] });
    await vi.runAllTimersAsync();
    expect(e.de(DOC).escena?.revision).toBe(2);
    e.cerrar();
  });

  it("la obsoleta conserva la última escena válida con sus diagnósticos (UI-TEST-021)", async () => {
    const d = dobles();
    const e = new EstadoEscena(d.puertos);
    await e.solicitar({ documentoId: DOC, revision: 3, lenguaje: "dbml" });
    const diag = { codigo: "DBML-SINTAXIS", gravedad: "error", clase: "sintaxis", rango: { desde: 0, hasta: 4 }, documentoId: DOC } as const;
    d.terminar("op-1", 3, { estado: "terminada", escena: escena(2, "obsoleta"), diagnosticos: [diag] });
    await vi.runAllTimersAsync();
    const s = e.de(DOC);
    expect(s.obsoleta).toBe(true);
    expect(s.escena?.revision).toBe(2);
    expect(s.diagnosticos).toEqual([diag]);
    expect(s.primerError).toEqual({ desde: 0, hasta: 4 });
    e.cerrar();
  });

  it("cancelar no borra la escena y deja «cancelado» sin error (UI-TEST-022)", async () => {
    const d = dobles();
    const e = new EstadoEscena(d.puertos);
    await e.solicitar({ documentoId: DOC, revision: 1, lenguaje: "dbml" });
    d.terminar("op-1", 1, { estado: "terminada", escena: escena(1), diagnosticos: [] });
    await vi.runAllTimersAsync();
    await e.solicitar({ documentoId: DOC, revision: 2, lenguaje: "dbml" });
    await e.cancelar(DOC);
    expect(d.canceladas).toEqual(["op-2"]);
    d.terminar("op-2", 2, { estado: "cancelada", escena: escena(1, "obsoleta"), diagnosticos: [{ codigo: "REN-CANCELADA", gravedad: "informacion", clase: "semantica", documentoId: DOC }] });
    await vi.runAllTimersAsync();
    const s = e.de(DOC);
    expect(s.actividad).toBe("cancelado");
    expect(s.escena?.revision).toBe(1);
    expect(s.progreso).toBe(false);
    e.cerrar();
  });

  it("el tope superado y los rechazos quedan como estado, no como excepción (UI-TEST-023)", async () => {
    const d = dobles();
    const e = new EstadoEscena(d.puertos);
    await e.solicitar({ documentoId: DOC, revision: 1, lenguaje: "dbml" });
    d.terminar("op-1", 1, { estado: "fallida", diagnosticos: [{ codigo: "REN-TOPE-SUPERADO", gravedad: "error", clase: "semantica", parametros: { tope: "25000" }, documentoId: DOC }] });
    await vi.runAllTimersAsync();
    expect(e.de(DOC).demasiadoGrande).toBe(true);

    d.puertos.solicitar = vi.fn(async () => {
      throw new FalloDominio({ codigo: "REN-LENGUAJE-NO-ADMITIDO" });
    });
    await e.solicitar({ documentoId: DOC, revision: 2, lenguaje: "bpmn" });
    expect(e.de(DOC).fallo).toBe("REN-LENGUAJE-NO-ADMITIDO");
    expect(e.de(DOC).progreso).toBe(false);
    e.cerrar();
  });

  it("un aviso que llega antes de conocer la operación no se pierde", async () => {
    const d = dobles();
    const e = new EstadoEscena(d.puertos);
    const original = d.puertos.solicitar;
    d.puertos.solicitar = vi.fn(async (s: SolicitudEscenaDTO) => {
      const r = await original(s);
      d.terminar(r.operacionId, 1, { estado: "terminada", escena: escena(1), diagnosticos: [] });
      return r;
    });
    await e.solicitar({ documentoId: DOC, revision: 1, lenguaje: "dbml" });
    await vi.runAllTimersAsync();
    expect(e.de(DOC).escena?.revision).toBe(1);
    e.cerrar();
  });
});

describe("contratos de escena", () => {
  it("acepta listas nulas de Go y rechaza estados desconocidos", async () => {
    const { resultadoEscenaDTO } = await import("../../shared/contratos-escena");
    expect(resultadoEscenaDTO.parse({ operacionId: "op", terminada: false, diagnosticos: null }).diagnosticos).toEqual([]);
    expect(resultadoEscenaDTO.safeParse({ operacionId: "op", terminada: true, estado: "rara", diagnosticos: [] }).success).toBe(false);
  });
});
