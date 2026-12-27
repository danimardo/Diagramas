// 005 RF-154b y 008 RF-113e: relaciones paralelas y recorridos con puntos.
import { describe, expect, it } from "vitest";
import { puntosApartados, rutaDePuntos, separaciones } from "./recorridos";

const caja = (id: string, x: number, y: number, ancho = 120, alto = 60) => ({ id, x, y, ancho, alto });

describe("relaciones paralelas", () => {
  const cajas = new Map([["a", caja("a", 0, 0)], ["b", caja("b", 400, 0)], ["c", caja("c", 0, 300)]]);
  const rels = [{ id: "ida", origen: "a", destino: "b" }, { id: "vuelta", origen: "b", destino: "a" }, { id: "sola", origen: "a", destino: "c" }];

  it("separa la ida y la vuelta y deja quieta la que va sola", () => {
    const s = separaciones(rels, cajas, () => undefined);
    expect(s.get("ida")?.desvio).toBe(-12);
    expect(s.get("vuelta")?.desvio).toBe(12);
    expect(s.has("sola")).toBe(false);
    expect(separaciones(rels, cajas, () => undefined)).toEqual(s);
  });

  it("aparta los dos extremos y el tramo central", () => {
    const s = { desvio: 12, rotulo: 0, entraOrigen: 0, entraDestino: 0, maximo: 12 };
    expect(puntosApartados({ sx: 123, sy: 30, tx: 397, ty: 330 }, "derecha", "izquierda", s)).toEqual({ sx: 123, sy: 42, tx: 397, ty: 342, centroX: 248 });
  });

  it("mete el extremo apartado hasta el contorno de un rombo", () => {
    const s = separaciones([{ id: "1", origen: "a", destino: "b" }, { id: "2", origen: "b", destino: "a" }], cajas, (id) => (id === "a" ? "rombo" : undefined));
    expect(s.get("1")?.entraOrigen).toBeCloseTo(24);
    expect(s.get("1")?.entraDestino).toBe(0);
  });
});

it("traza los puntos del archivo y centra el rótulo en el tramo medio", () => {
  expect(rutaDePuntos([{ x: 0, y: 0 }, { x: 0, y: 40 }, { x: 100, y: 40 }, { x: 100, y: 0 }])).toEqual({ d: "M0,0L0,40L100,40L100,0", x: 50, y: 40 });
});

it("con poco hueco el tramo central no se sale de él", () => {
  const s = { desvio: 24, rotulo: 0, entraOrigen: 0, entraDestino: 0, maximo: 24 };
  expect(puntosApartados({ sx: 100, sy: 0, tx: 160, ty: 40 }, "derecha", "izquierda", s).centroX).toBe(121);
});
