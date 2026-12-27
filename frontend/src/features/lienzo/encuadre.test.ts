import { describe, expect, it } from "vitest";
import { mismaVista, seVeBastante, vistaAjustada } from "./encuadre";

const tam = { ancho: 800, alto: 600 };
const caja = (x: number, y: number) => ({ id: "c", x, y, ancho: 100, alto: 50 });

describe("RF-135 · vista sin mover", () => {
  const v = { x: 530, y: 11, zoom: 0.02 };
  it("tolera el redondeo del motor", () => {
    expect(mismaVista({ x: 530.2, y: 10.8, zoom: 0.020001 }, v)).toBe(true);
  });
  it("distingue un desplazamiento o un zoom de la persona", () => {
    expect(mismaVista({ ...v, x: 531 }, v)).toBe(false);
    expect(mismaVista({ ...v, y: 10 }, v)).toBe(false);
    expect(mismaVista({ ...v, zoom: 0.022 }, v)).toBe(false);
  });
});

describe("RF-135 · vista repuesta", () => {
  it("ve un elemento aunque solo asome", () => {
    expect(seVeBastante([caja(0, 0)], { x: 799, y: 599, zoom: 1 }, tam)).toBe(true);
    expect(seVeBastante([caja(0, 0)], { x: -99, y: -49, zoom: 1 }, tam)).toBe(true);
  });
  it("no ve nada fuera por cualquier lado, sin elementos o con el zoom aplicado", () => {
    for (const [x, y] of [[800, 0], [0, 600], [-100, 0], [0, -50]]) expect(seVeBastante([caja(0, 0)], { x: x!, y: y!, zoom: 1 }, tam)).toBe(false);
    expect(seVeBastante([], { x: 0, y: 0, zoom: 1 }, tam)).toBe(false);
    expect(seVeBastante([caja(1000, 0)], { x: 0, y: 0, zoom: 1 }, tam)).toBe(false);
    expect(seVeBastante([caja(1000, 0)], { x: 0, y: 0, zoom: 0.5 }, tam)).toBe(true);
  });
});

describe("RF-135 · se ve menos del 10 %", () => {
  // n elementos, los primeros `dentro` en la vista y el resto muy lejos.
  const reparto = (n: number, dentro: number) => Array.from({ length: n }, (_, i) => caja(i < dentro ? 0 : 10_000, 0));
  const v = { x: 0, y: 0, zoom: 1 };
  it("no basta con menos de una décima parte", () => {
    expect(seVeBastante(reparto(54, 1), v, tam)).toBe(false);
    expect(seVeBastante(reparto(54, 5), v, tam)).toBe(false);
    expect(seVeBastante(reparto(11, 1), v, tam)).toBe(false);
  });
  it("basta con una décima parte o más", () => {
    expect(seVeBastante(reparto(54, 6), v, tam)).toBe(true);
    expect(seVeBastante(reparto(10, 1), v, tam)).toBe(true);
    expect(seVeBastante(reparto(1, 1), v, tam)).toBe(true);
  });
});

describe("RF-137 · ajustar", () => {
  it("centra el contenido entero sin ampliar por encima del máximo", () => {
    expect(vistaAjustada({ x: 100, y: 0, ancho: 100, alto: 50 }, tam)).toEqual({ x: 250, y: 275, zoom: 1 });
  });
  it("reduce lo que haga falta, sin zoom mínimo de legibilidad", () => {
    const v = vistaAjustada({ x: 0, y: 0, ancho: 7600, alto: 100_000 }, tam);
    expect(v.zoom).toBeCloseTo(0.0056);
    expect(v.y).toBeCloseTo(20);
    expect(v.x + (7600 * v.zoom) / 2).toBeCloseTo(400);
  });
  it("tolera un lienzo sin medidas o un contenido vacío", () => {
    expect(vistaAjustada({ x: 0, y: 0, ancho: 0, alto: 0 }, { ancho: 0, alto: 0 }).zoom).toBeGreaterThan(0);
  });
});
