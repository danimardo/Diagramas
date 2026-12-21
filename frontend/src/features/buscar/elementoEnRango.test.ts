// 004 · Resaltado cruzado de Buscar con el lienzo (CA-048): el elemento más
// pequeño de la escena que contiene la coincidencia.
import { describe, expect, it } from "vitest";
import type { EscenaDTO } from "../../shared/contratos-escena";
import { elementoEnRango } from "./elementoEnRango";

const g = { x: 0, y: 0, ancho: 1, alto: 1 };
const escena = {
  documentoId: "d", revision: 1, estado: "vigente", motor: { nombre: "m", version: "1" }, limites: g,
  elementos: [
    { id: "tabla:clientes", tipo: "tabla", geometria: g, rango: { desde: 0, hasta: 60 } },
    { id: "columna:clientes.id", tipo: "columna", geometria: g, rango: { desde: 20, hasta: 40 } },
    { id: "tabla:pedidos", tipo: "tabla", geometria: g, rango: { desde: 62, hasta: 120 } },
    { id: "sin-rango", tipo: "nota", geometria: g },
  ],
  relaciones: [{ id: "ref:1", tipo: "ref", origen: "a", destino: "b", puntos: [], rango: { desde: 90, hasta: 110 } }],
} as unknown as EscenaDTO;

describe("elementoEnRango", () => {
  it("devuelve el elemento más pequeño que contiene la coincidencia", () => {
    expect(elementoEnRango(escena, { desde: 25, hasta: 30 })).toBe("columna:clientes.id");
    expect(elementoEnRango(escena, { desde: 5, hasta: 10 })).toBe("tabla:clientes");
  });
  it("incluye las relaciones y no inventa nada si la coincidencia está fuera", () => {
    expect(elementoEnRango(escena, { desde: 95, hasta: 100 })).toBe("ref:1");
    expect(elementoEnRango(escena, { desde: 60, hasta: 61 })).toBeNull();
  });
  it("sin escena no hay elemento", () => {
    expect(elementoEnRango(null, { desde: 0, hasta: 1 })).toBeNull();
  });
});
