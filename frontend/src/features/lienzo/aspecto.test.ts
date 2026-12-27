// 005 RF-154a y 009 RF-115a a c · Lo que el lienzo hace con el aspecto que decide Go.
import { describe, expect, it } from "vitest";
import { describirCampo } from "./campo";
import { estiloDe } from "./estilo";
import { describir, seDibujaDentro } from "./extensiones";
import { trazosDeIcono } from "./icono-trazos";
import type { ElementoEscena } from "./motor";
import { puntasDe } from "./puntas";

const el = (x: Partial<ElementoEscena>): ElementoEscena => ({ id: "n:A", tipo: "n", geometria: { x: 0, y: 0, ancho: 10, alto: 10 }, ...x }) as ElementoEscena;

describe("aspecto de los diagramas", () => {
  it("usa la tinta que da Go, también si cambia con el tema", () => {
    expect(estiloDe([{ propiedad: "tinta", valor: "#000000", origen: "tema" }]).tinta).toBe("#000000");
    expect(estiloDe([{ propiedad: "tinta", valor: "#FFFFFF|#000000", origen: "tema" }]).tinta).toBe("light-dark(#FFFFFF, #000000)");
  });

  it("dibuja una clase como tarjeta con sus miembros", () => {
    const fila = el({ id: "m:A#1", tipo: "m", padre: "n:A", forma: "fila", etiqueta: "abrir()", campo: { familia: "metodo", tipo: "bool", visibilidad: "+" } });
    const d = describir("mermaid", el({ forma: "tarjeta", etiqueta: "A", estereotipo: "«interface»" }), [fila], { nivel: "completo" });
    expect(d.tarjeta).toBe(true);
    expect(d.subtitulo).toBe("«interface»");
    const t = ((k: string) => k) as Parameters<typeof describirCampo>[1];
    expect(describirCampo(d.campos![0]!, t)).toBe("abrir(), campo.visibilidad.publico, bool, campo.familia.metodo");
  });

  it("una zona no dibuja dentro a sus nodos y una tarjeta sí", () => {
    expect(seDibujaDentro("mermaid", el({ forma: "zona" }))).toBe(false);
    expect(seDibujaDentro("mermaid", el({ forma: "tarjeta" }))).toBe(true);
  });

  it("define un marcador por punta y color", () => {
    const p = puntasDe([{ puntaDestino: "flecha" }, { puntaDestino: "flecha" }, { puntaOrigen: "rombo", color: "#FF0000" }]);
    expect(p.map((x) => x.id)).toEqual(["dg-punta-flecha", "dg-punta-rombo-FF0000"]);
  });

  it("convierte un icono en trazados de canvas", () => {
    expect(trazosDeIcono('<circle cx="12" cy="8" r="5"/><path d="M1 1h2"/>')).toHaveLength(2);
  });
});
