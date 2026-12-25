// 014 T030 (CA-059h): la pulsación de una notificación del sistema llega a la
// ventana como «abrir la comparación»; un evento mal formado se descarta.
import { describe, expect, it, vi } from "vitest";

const escuchas = vi.hoisted(() => new Map<string, (e: { data: unknown }) => void>());
vi.mock("@wailsio/runtime", async (original) => {
  const real = await original<typeof import("@wailsio/runtime")>();
  return {
    ...real,
    Events: {
      ...real.Events,
      On: (nombre: string, cb: (e: { data: unknown }) => void) => {
        escuchas.set(nombre, cb);
        return () => escuchas.delete(nombre);
      },
    },
  };
});

import { crearPuertosIngenieriaWails } from "../../adapters/wails-ingenieria";

describe("pulsación de la notificación del sistema", () => {
  it("entrega el aviso pulsado, descarta lo mal formado y deja de escuchar", () => {
    const vistos: unknown[] = [];
    const dejar = crearPuertosIngenieriaWails().avisos.alAbrirComparacion((e) => vistos.push(e));
    const emitir = escuchas.get("aviso:abrir-comparacion")!;
    emitir({ data: { proyectoId: "p1" } });
    emitir({ data: { proyectoId: "p1", avisoId: "a1" } });
    expect(vistos).toEqual([{ proyectoId: "p1", avisoId: "a1" }]);
    dejar();
    expect(escuchas.size).toBe(0);
  });
});
