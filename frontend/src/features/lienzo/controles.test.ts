// RF-136 (27-12-2026) y RF-152 · Controles de la vista que comparten la cinta y el lienzo.
import { beforeEach, describe, expect, it } from "vitest";
import { ControlesLienzo } from "./controles.svelte";
import { enteros } from "./recuadro";

beforeEach(() => localStorage.clear());

describe("RF-136 · mano inteligente", () => {
  it("está activada por omisión y Espacio la convierte en mano pura temporal", () => {
    const c = new ControlesLienzo();
    expect(c.mano).toBe(true);
    expect(c.arrastre).toBe("inteligente");
    c.espacio = true;
    expect(c.arrastre).toBe("mano");
    c.espacio = false;
    c.alternarMano();
    expect(c.arrastre).toBe("recuadro");
  });

  it("recuerda el estado que deja la persona", () => {
    new ControlesLienzo().alternarMano();
    expect(new ControlesLienzo().mano).toBe(false);
  });

  it("un almacén ilegible o que falla deja el valor por omisión", () => {
    localStorage.setItem("diagramas.lienzo.mano", "??");
    expect(new ControlesLienzo().mano).toBe(true);
    const roto = { getItem: () => { throw new Error("no"); }, setItem: () => { throw new Error("no"); } };
    const c = new ControlesLienzo(roto);
    c.alternarMano();
    expect(c.mano).toBe(false);
  });
});

describe("RF-152 · plegado de la cinta", () => {
  it("empieza desplegada y recuerda si se pliega", () => {
    const c = new ControlesLienzo();
    expect(c.plegada).toBe(false);
    c.alternarPlegado();
    expect(new ControlesLienzo().plegada).toBe(true);
  });
});

describe("RF-136 · recuadro en las secuencias", () => {
  const cajas = [
    { id: "a", x: 0, y: 0, ancho: 10, alto: 10 },
    { id: "b", x: 100, y: 0, ancho: 10, alto: 10 },
  ];
  it("elige solo lo que queda entero dentro, en cualquier sentido del arrastre", () => {
    expect(enteros(cajas, { x: -5, y: -5 }, { x: 50, y: 50 })).toEqual(["a"]);
    expect(enteros(cajas, { x: 200, y: 50 }, { x: 95, y: -5 })).toEqual(["b"]);
    expect(enteros(cajas, { x: 5, y: -5 }, { x: 50, y: 50 })).toEqual([]);
  });
});
