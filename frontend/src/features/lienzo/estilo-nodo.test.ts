// 017 · Regresión de rendimiento: el borde discontinuo de un contenedor enorme
// (un carril de BPMN de miles de píxeles) obligaba a la GPU a trazar miles de
// guiones en cada cuadro de zoom (BPMN bajaba de 60 a 9-12 FPS). El contorno
// discontinuo se dibuja con degradados, que cuestan lo mismo a cualquier tamaño.
import { describe, expect, it } from "vitest";
import fuente from "./NodoElemento.svelte?raw";

describe("estilo del nodo contenedor", () => {
  const regla = /\.nodo--contenedor\s*\{[^}]*\}/.exec(fuente)?.[0] ?? "";
  it("no usa border-style discontinuo", () => {
    expect(regla).not.toBe("");
    expect(regla).not.toMatch(/border-style:\s*(dashed|dotted)/);
  });
  it("dibuja el contorno discontinuo con degradados repetidos en los cuatro lados", () => {
    expect(regla).toMatch(/repeating-linear-gradient/);
    expect(regla.match(/var\(--guion(-v)?\)/g)).toHaveLength(4);
  });
});
