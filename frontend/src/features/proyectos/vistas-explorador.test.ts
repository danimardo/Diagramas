// 002 T044 · Vistas guardadas bajo cada modelo DBML del explorador: carga diferida,
// actualización al crear/cambiar y recuperación ante un fallo.
import { describe, expect, it, vi } from "vitest";
import type { VistaNombreDTO } from "../../shared/contratos-modelo";
import { EstadoVistasExplorador } from "./vistas-explorador.svelte";

const v = (id: string, nombre = id): VistaNombreDTO => ({ id, nombre, modalidad: "estatica" });

function crear(respuestas: VistaNombreDTO[][] = [[v("a")]]) {
  let n = 0;
  const listar = vi.fn(async (_doc: string) => respuestas[Math.min(n++, respuestas.length - 1)] ?? []);
  return { e: new EstadoVistasExplorador(listar), listar };
}

describe("EstadoVistasExplorador", () => {
  it("no lee nada hasta expandir (carga diferida)", async () => {
    const { e, listar } = crear();
    expect(e.abierto("d1")).toBe(false);
    expect(e.de("d1").estado).toBe("sin-cargar");
    expect(listar).not.toHaveBeenCalled();
    await e.alternar("d1");
    expect(listar).toHaveBeenCalledTimes(1);
    expect(e.abierto("d1")).toBe(true);
    expect(e.de("d1")).toEqual({ estado: "listo", vistas: [v("a")] });
  });

  it("volver a expandir no relee si no hubo cambios", async () => {
    const { e, listar } = crear();
    await e.alternar("d1");
    await e.alternar("d1");
    expect(e.abierto("d1")).toBe(false);
    await e.alternar("d1");
    expect(listar).toHaveBeenCalledTimes(1);
  });

  it("un cambio en un documento expandido lo relee; en uno colapsado solo lo invalida", async () => {
    const { e, listar } = crear([[v("a")], [v("a"), v("b")], [v("c")]]);
    await e.alternar("d1");
    await e.cambio("d1");
    expect(e.de("d1").vistas.map((x) => x.id)).toEqual(["a", "b"]);
    await e.alternar("d1"); // colapsa
    await e.cambio("d1");
    expect(listar).toHaveBeenCalledTimes(2); // colapsado: no lee
    await e.alternar("d1"); // al expandir, relee lo invalidado
    expect(listar).toHaveBeenCalledTimes(3);
    expect(e.de("d1").vistas.map((x) => x.id)).toEqual(["c"]);
  });

  it("un cambio en un documento nunca expandido no lee nada", async () => {
    const { e, listar } = crear();
    await e.cambio("d9");
    expect(listar).not.toHaveBeenCalled();
  });

  it("si la lectura falla, queda en error y expandir de nuevo reintenta", async () => {
    const listar = vi.fn().mockRejectedValueOnce(new Error("x")).mockResolvedValue([v("a")]);
    const e = new EstadoVistasExplorador(listar);
    await e.alternar("d1");
    expect(e.de("d1").estado).toBe("error");
    await e.alternar("d1"); // colapsa
    await e.alternar("d1"); // reintenta
    expect(e.de("d1")).toEqual({ estado: "listo", vistas: [v("a")] });
  });

  it("olvidar descarta lo cargado de un documento cerrado", async () => {
    const { e } = crear();
    await e.alternar("d1");
    e.olvidar("d1");
    expect(e.abierto("d1")).toBe(false);
    expect(e.de("d1").estado).toBe("sin-cargar");
  });

  it("una respuesta antigua no pisa a otra más reciente", async () => {
    let soltar: (x: VistaNombreDTO[]) => void = () => {};
    const listar = vi
      .fn()
      .mockImplementationOnce(() => new Promise<VistaNombreDTO[]>((r) => (soltar = r)))
      .mockResolvedValueOnce([v("nueva")]);
    const e = new EstadoVistasExplorador(listar);
    const primera = e.alternar("d1");
    await e.cambio("d1");
    soltar([v("vieja")]);
    await primera;
    expect(e.de("d1").vistas.map((x) => x.id)).toEqual(["nueva"]);
  });
});
