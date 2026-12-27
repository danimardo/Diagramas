import { describe, expect, it } from "vitest";
import type { EscenaDTO } from "../../shared/contratos-escena";
import { CAPA_MENSAJES, capaDe, disponerSecuencia, ensancharParticipantes, estiloMensaje, formaDe, lenguajeDeDibujo, partesDeFragmento, rotuloDe, seCruzan, separarParticipante } from "./secuencia";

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

// Escena como la que calcula Go (internal/languages/sequence/escena.go): tres participantes cada 170.
function escenaDeTres(): EscenaDTO {
  const g = (x: number, y: number, ancho: number, alto: number) => ({ x, y, ancho, alto });
  const nombres = ["a", "b", "c"];
  const centro = (i: number) => 115 + i * 170;
  return {
    documentoId: "d",
    revision: 1,
    estado: "vigente",
    motor: { nombre: "secuencias", version: "1" },
    limites: g(0, 0, 570, 300),
    elementos: [
      ...nombres.map((n, i) => ({ id: `participante:${n}`, tipo: "participante-participante", geometria: g(centro(i) - 65, 16, 130, 36) })),
      ...nombres.map((n, i) => ({ id: `linea-de-vida:${n}`, tipo: "linea-de-vida", padre: `participante:${n}`, geometria: g(centro(i), 52, 0, 200) })),
      { id: "activacion:b:1", tipo: "activacion", padre: "linea-de-vida:b", geometria: g(280, 90, 10, 40) },
      { id: "etiqueta-mensaje:1", tipo: "etiqueta-mensaje", geometria: g(180, 70, 40, 16) },
      { id: "nota:1", tipo: "nota-derecha", geometria: g(200, 140, 76, 32) },
      { id: "fragmento:1", tipo: "fragmento-alt", geometria: g(30, 180, 480, 50) },
    ],
    relaciones: [{ id: "mensaje:1", tipo: "mensaje-sincrono", origen: "linea-de-vida:a", destino: "linea-de-vida:b", puntos: [{ x: 115, y: 90 }, { x: 285, y: 90 }] }],
  } as EscenaDTO;
}

describe("separación y anchura de participantes (010 T022)", () => {
  const base = () => new Map(escenaDeTres().elementos.map((e) => [e.id, { id: e.id, ...e.geometria }]));
  const caja = (d: ReturnType<typeof disponerSecuencia>, id: string) => d.cajas.get(id)!;

  it("sin ajustes guardados no cambia nada", () => {
    const e = escenaDeTres();
    const cajas = base();
    const d = disponerSecuencia(e, cajas, new Map());
    expect(d.escena).toBe(e);
    expect(d.cajas).toBe(cajas);
  });

  it("separar un participante arrastra a los de su derecha, sus líneas, mensajes y contenedores", () => {
    const e = escenaDeTres();
    const movs = separarParticipante(e, base(), "participante:b", 40, new Set());
    expect(movs).toEqual([
      { id: "participante:b", x: 260, y: 16 },
      { id: "participante:c", x: 430, y: 16 },
    ]);
    const d = disponerSecuencia(e, base(), new Map(movs.map((m) => [m.id, { x: m.x }])));
    expect(caja(d, "participante:a").x).toBe(50);
    expect(caja(d, "participante:b").x).toBe(260);
    expect(caja(d, "linea-de-vida:b").x).toBe(325);
    expect(caja(d, "activacion:b:1").x).toBe(320);
    expect(caja(d, "etiqueta-mensaje:1").x).toBe(200);
    expect(caja(d, "nota:1").x).toBe(200);
    expect(caja(d, "fragmento:1")).toMatchObject({ x: 30, ancho: 520 });
    expect(d.escena.relaciones[0]!.puntos.map((p) => p.x)).toEqual([115, 325]);
    expect(d.escena.limites.ancho).toBe(610);
  });

  it("no reordena ni solapa: acercar se detiene en la separación mínima", () => {
    const e = escenaDeTres();
    const movs = separarParticipante(e, base(), "participante:b", -500, new Set());
    expect(movs[0]).toEqual({ id: "participante:b", x: 188, y: 16 });
  });

  it("un participante fijado no se mueve ni se ensancha", () => {
    const e = escenaDeTres();
    expect(separarParticipante(e, base(), "participante:b", 40, new Set(["participante:b"]))).toEqual([]);
    expect(separarParticipante(e, base(), "participante:b", 40, new Set(["participante:c"])).map((m) => m.id)).toEqual(["participante:b"]);
    expect(ensancharParticipantes(base(), ["participante:b"], 20, new Set(["participante:b"]))).toEqual([]);
  });

  it("la anchura cambia sin mover el centro, con un mínimo de 24", () => {
    expect(ensancharParticipantes(base(), ["participante:b"], 20, new Set())).toEqual([{ id: "participante:b", x: 210, y: 16, ancho: 150, alto: 36 }]);
    expect(ensancharParticipantes(base(), ["participante:b"], -500, new Set())).toEqual([{ id: "participante:b", x: 273, y: 16, ancho: 24, alto: 36 }]);
    expect(ensancharParticipantes(base(), ["activacion:b:1"], 20, new Set())).toEqual([]);
  });
});

// 007 RF-112b · La palabra del bloque va en su pestaña y la condición, aparte.
describe("pestaña de un bloque", () => {
  it("separa el operador de la condición", () => {
    expect(partesDeFragmento("fragmento-alt", "hay stock")).toEqual({ operador: "alt", condicion: "[hay stock]" });
    expect(partesDeFragmento("fragmento-par", undefined)).toEqual({ operador: "par", condicion: "" });
  });
  it("no pone pestaña a lo que no es un bloque con palabra", () => {
    expect(partesDeFragmento("fragmento-resaltado", undefined)).toBeUndefined();
    expect(partesDeFragmento("caja", "Grupo")).toBeUndefined();
  });
});
