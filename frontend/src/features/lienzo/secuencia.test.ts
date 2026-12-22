import { describe, expect, it } from "vitest";
import { CAPA_MENSAJES, capaDe, estiloMensaje, formaDe, lenguajeDeDibujo, rotuloDe, seCruzan, zoomInicial } from "./secuencia";

const el = (tipo: string) => ({ id: tipo, tipo, geometria: { x: 0, y: 0, ancho: 1, alto: 1 } });

describe("dibujo de secuencias", () => {
  it("una secuencia Mermaid usa el motor de secuencias y el resto de familias no", () => {
    expect(lenguajeDeDibujo("mermaid", { elementos: [el("participante"), el("linea-de-vida")] })).toBe("secuencias");
    expect(lenguajeDeDibujo("mermaid", { elementos: [el("nodo")] })).toBe("mermaid");
    expect(lenguajeDeDibujo("bpmn", { elementos: [el("participante")] })).toBe("bpmn");
  });

  it("los contenedores no se rellenan y quedan detrás de los mensajes; los textos, delante", () => {
    expect(["caja", "fragmento-alt", "fragmento-ref", "rama", "etiqueta-mensaje", "nota-sobre", "participante"].map(formaDe)).toEqual(["contenedor", "contenedor", "bloque", "linea", "texto", "bloque", "bloque"]);
    for (const t of ["caja", "fragmento-alt", "linea-de-vida", "activacion"]) expect(capaDe(t)).toBeLessThan(CAPA_MENSAJES);
    for (const t of ["etiqueta-mensaje", "participante", "nota-sobre", "fragmento-ref"]) expect(capaDe(t)).toBeGreaterThan(CAPA_MENSAJES);
  });

  it("rotula el operador del fragmento y no inventa texto para lo que no lo tiene", () => {
    expect(rotuloDe("fragmento-alt", "x > 0")).toBe("alt [x > 0]");
    expect(rotuloDe("fragmento-opt", undefined)).toBe("opt");
    expect(rotuloDe("fragmento-resaltado", undefined)).toBe("");
    expect(rotuloDe("rama", "si no")).toBe("[si no]");
    expect(rotuloDe("linea-de-vida", undefined)).toBe("");
  });

  it("una secuencia larga empieza con un zoom legible y una pequeña no se amplía", () => {
    const vista = { ancho: 1000, alto: 200 };
    expect(zoomInicial({ ancho: 12_000, alto: 90_000 }, vista)).toBe(0.5);
    expect(zoomInicial({ ancho: 100, alto: 50 }, vista)).toBe(1);
    expect(zoomInicial({ ancho: 400, alto: 200 }, vista)).toBe(0.8);
  });

  it("solo se dibuja lo que toca la vista", () => {
    const vista = { x0: 0, y0: 0, x1: 100, y1: 100 };
    expect(seCruzan({ x0: 50, y0: -500, x1: 50, y1: 5000 }, vista)).toBe(true); // línea de vida
    expect(seCruzan({ x0: 101, y0: 0, x1: 200, y1: 10 }, vista)).toBe(false);
    expect(seCruzan({ x0: 0, y0: -20, x1: 10, y1: -1 }, vista)).toBe(false);
  });

  it("traza la punta en el destino según el estilo", () => {
    const ida = [{ x: 0, y: 10 }, { x: 100, y: 10 }];
    const llena = estiloMensaje("continuo-llena", ida);
    expect(llena.discontinuo).toBe(false);
    expect(llena.puntas).toEqual([{ rellena: true, puntos: [91, 14.5, 100, 10, 91, 5.5] }]);
    expect(estiloMensaje("discontinuo-abierta", ida)).toMatchObject({ discontinuo: true, puntas: [{ rellena: false }] });
    expect(estiloMensaje("continuo-cruz", ida).puntas).toHaveLength(2);
    expect(estiloMensaje("continuo-ninguna", ida).puntas).toEqual([]);
    const doble = estiloMensaje("continuo-doble", ida).puntas;
    expect(doble.map((p) => p.puntos.slice(2, 4))).toEqual([[100, 10], [0, 10]]);
    expect(estiloMensaje("continuo-llena", [ida[0]!, ida[0]!]).puntas).toEqual([]);
  });
});
