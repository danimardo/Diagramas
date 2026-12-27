// RF-151 · Colocación de menús y globos: siempre dentro de la ventana.
import { describe, expect, it } from "vitest";
import { colocar } from "./flotante";

const ventana = { ancho: 1000, alto: 600 };
const ancla = (x: number, y: number) => ({ x, y, ancho: 80, alto: 30 });

function dentro(p: ReturnType<typeof colocar>, t: { ancho: number; alto: number }, v = ventana) {
  expect(p.x).toBeGreaterThanOrEqual(0);
  expect(p.y).toBeGreaterThanOrEqual(0);
  expect(p.x + Math.min(t.ancho, p.anchoMaximo)).toBeLessThanOrEqual(v.ancho);
  expect(p.y + Math.min(t.alto, p.altoMaximo)).toBeLessThanOrEqual(v.alto);
}

describe("RF-151 · colocar", () => {
  it("se abre debajo, alineado con el control", () => {
    expect(colocar(ancla(100, 40), { ancho: 200, alto: 150 }, ventana, "abajo")).toMatchObject({ x: 100, y: 70 });
  });
  it("junto al borde derecho se corre hacia dentro", () => {
    const t = { ancho: 300, alto: 100 };
    const p = colocar(ancla(900, 40), t, ventana, "abajo");
    dentro(p, t);
    expect(p.x).toBeLessThan(700);
  });
  it("junto al borde inferior se abre hacia arriba", () => {
    const t = { ancho: 200, alto: 200 };
    const p = colocar(ancla(100, 560), t, ventana, "abajo");
    dentro(p, t);
    expect(p.y + t.alto).toBeLessThanOrEqual(560);
  });
  it("si no cabe entero se queda en el lado con más sitio y con desplazamiento propio, sin tapar el control", () => {
    const t = { ancho: 2000, alto: 900 };
    const p = colocar(ancla(100, 200), t, ventana, "abajo");
    dentro(p, t);
    expect(p.altoMaximo).toBeLessThan(900);
    expect(p.y).toBeGreaterThanOrEqual(230);
  });
  it("a la derecha del control, o a la izquierda si no hay sitio", () => {
    const t = { ancho: 200, alto: 60 };
    expect(colocar(ancla(4, 100), t, ventana, "derecha").x).toBe(84);
    const p = colocar(ancla(900, 580), t, ventana, "derecha");
    dentro(p, t);
    expect(p.x + t.ancho).toBeLessThanOrEqual(900);
  });
});
