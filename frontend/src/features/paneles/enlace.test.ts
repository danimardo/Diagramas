// 005 T012 · Dos ventanas con el mismo estado en Go: selección, complemento y cierre.
import { describe, expect, it, vi } from "vitest";
import type { ComplementoCambio, VentanaLienzo } from "../../shared/contratos-ventana-lienzo";
import type { PuertosVentanaLienzo } from "../../shared/puertos-ventana-lienzo";
import type { EstadoLienzo } from "../lienzo/estado.svelte";
import { Seleccion } from "../lienzo/seleccion.svelte";
import { EnlaceLienzo } from "./enlace.svelte";

/** Doble de Go: un estado y avisos a todas las ventanas. */
function go(inicial: Partial<VentanaLienzo> = {}) {
  let estado: VentanaLienzo = { disponible: true, abierta: true, documentoId: "d", lenguaje: "dbml", soloLectura: false, seleccion: [], origen: "", ...inicial };
  const oyentes: ((e: VentanaLienzo) => void)[] = [];
  const complemento: ((c: ComplementoCambio) => void)[] = [];
  const cambiar = (c: Partial<VentanaLienzo>) => {
    estado = { ...estado, ...c };
    oyentes.forEach((o) => o(estado));
  };
  const puertos: PuertosVentanaLienzo = {
    estado: () => Promise.resolve(estado),
    abrir: vi.fn(() => Promise.resolve(cambiar({ abierta: true }))),
    cerrar: vi.fn(() => Promise.resolve(cambiar({ abierta: false }))),
    fijarDocumento: vi.fn((documentoId: string) => Promise.resolve(cambiar({ documentoId, seleccion: [] }))),
    fijarSeleccion: vi.fn((_d: string, seleccion: string[], origen: string) => Promise.resolve(cambiar({ seleccion, origen }))),
    escena: () => Promise.reject(new Error("no se usa")),
    alCambiar: (cb) => (oyentes.push(cb), () => {}),
    alCambiarComplemento: (cb) => (complemento.push(cb), () => {}),
  };
  return { puertos, cambiar, complemento };
}
const lienzo = (documentoId = "d") => ({ documentoId, seleccion: new Seleccion(), sincronizar: vi.fn(() => Promise.resolve()) });
const como = (l: ReturnType<typeof lienzo>) => l as unknown as EstadoLienzo;

describe("EnlaceLienzo", () => {
  it("comparte la selección sin devolver el eco y lleva el lienzo al elemento", async () => {
    const g = go();
    const [a, b] = [new EnlaceLienzo(g.puertos, "principal"), new EnlaceLienzo(g.puertos, "lienzo")];
    const [la, lb] = [lienzo(), lienzo()];
    a.conectar();
    b.conectar();
    a.vincular(como(la));
    b.vincular(como(lb));
    await Promise.resolve();
    la.seleccion.fijar(["tabla:x"]);
    expect(lb.seleccion.ids).toEqual(["tabla:x"]);
    expect(lb.seleccion.revelar?.id).toBe("tabla:x");
    lb.seleccion.fijar(["tabla:y"]);
    expect(la.seleccion.ids).toEqual(["tabla:y"]);
    expect(la.seleccion.revelar).toBeNull();
    expect(g.puertos.fijarSeleccion).toHaveBeenCalledTimes(2);
  });

  it("no comparte nada con la ventana cerrada ni aplica la selección de otro documento", async () => {
    const g = go({ abierta: false });
    const a = new EnlaceLienzo(g.puertos, "principal");
    const la = lienzo();
    a.conectar();
    a.vincular(como(la));
    await Promise.resolve();
    la.seleccion.fijar(["tabla:x"]);
    expect(g.puertos.fijarSeleccion).not.toHaveBeenCalled();
    g.cambiar({ abierta: true, documentoId: "otro", seleccion: ["tabla:z"], origen: "lienzo" });
    expect(la.seleccion.ids).toEqual(["tabla:x"]);
  });

  it("recarga el complemento solo del documento a la vista", () => {
    const g = go();
    const a = new EnlaceLienzo(g.puertos, "principal");
    const la = lienzo();
    a.conectar();
    a.vincular(como(la));
    g.complemento.forEach((f) => f({ documentoId: "otro", revisionVisual: 2 }));
    expect(la.sincronizar).not.toHaveBeenCalled();
    g.complemento.forEach((f) => f({ documentoId: "d", revisionVisual: 2 }));
    expect(la.sincronizar).toHaveBeenCalledWith(2);
  });

  it("informa de que la ventana no se pudo abrir", async () => {
    const g = go({ abierta: false });
    g.puertos.abrir = () => Promise.reject(new Error("VEN-NO-DISPONIBLE"));
    const a = new EnlaceLienzo(g.puertos, "principal");
    expect(await a.abrir("Lienzo")).toBe(false);
    expect(a.fallo).toBe(true);
  });
});
