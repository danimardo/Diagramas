import { describe, expect, it } from "vitest";
import { claveDeSecuencia, destacar } from "./destacado";

const rs = [
  { id: "r1", origen: "a", destino: "b" },
  { id: "r2", origen: "c", destino: "a" },
  { id: "r3", origen: "b", destino: "d" },
];

describe("RF-138 · destacado bajo el puntero", () => {
  it("un elemento destaca sus relaciones y los extremos", () => {
    const d = destacar("a", rs)!;
    expect([...d.relaciones]).toEqual(["r1", "r2"]);
    expect([...d.elementos].sort()).toEqual(["a", "b", "c"]);
  });
  it("una relación se destaca con sus extremos", () => {
    const d = destacar("r3", rs)!;
    expect([...d.relaciones]).toEqual(["r3"]);
    expect([...d.elementos].sort()).toEqual(["b", "d"]);
  });
  it("sin relaciones no se destaca nada", () => {
    expect(destacar("suelto", rs)).toBeUndefined();
  });
  it("en una secuencia, cabecera, activación y línea de vida son el mismo extremo", () => {
    for (const id of ["participante:A", "activacion:A:2", "linea-de-vida:A"]) expect(claveDeSecuencia(id)).toBe("linea-de-vida:A");
    expect(claveDeSecuencia("etiqueta-mensaje:3")).toBe("mensaje:3");
    expect(claveDeSecuencia("nota:1")).toBe("nota:1");
  });
});
