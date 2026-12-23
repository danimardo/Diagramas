// 017 · Memoria (RNF-071): reconstruir los nodos no puede perder la medida que
// @xyflow ya tomó; sin ella vuelve a montar en el DOM los que no se ven.
import { describe, expect, it } from "vitest";
import { conservarMedidas } from "./medidas";

const nodo = (id: string, ancho = 100, alto = 50, x = 0) => ({ id, position: { x, y: 0 }, width: ancho, height: alto });
const medido = (id: string, ancho = 100, alto = 50) => ({ ...nodo(id, ancho, alto), measured: { width: ancho, height: alto } });

describe("conservar la medida de los nodos reconstruidos", () => {
  it("la conserva si el nodo no cambia de tamaño, aunque cambie de sitio", () => {
    expect(conservarMedidas([nodo("a", 100, 50, 40)], [medido("a")])).toEqual([{ ...nodo("a", 100, 50, 40), measured: { width: 100, height: 50 } }]);
  });
  it("la descarta si cambia el ancho o el alto: hay que volver a medir", () => {
    const nuevos = [nodo("a", 120, 50), nodo("b", 100, 60)];
    expect(conservarMedidas(nuevos, [medido("a"), medido("b")])).toEqual(nuevos);
  });
  it("no inventa medida para nodos nuevos o aún sin medir", () => {
    const nuevos = [nodo("nuevo"), nodo("sinMedir")];
    expect(conservarMedidas(nuevos, [nodo("sinMedir")])).toEqual(nuevos);
  });
});
