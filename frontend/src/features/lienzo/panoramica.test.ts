// 017 · Vista panorámica de los grafos grandes (RNF-072): lógica pura sin Svelte
// ni @xyflow. Con el modelo entero a la vista, cada tabla y cada relación serían
// miles de elementos del DOM; la panorámica los dibuja en un solo lienzo.
import { describe, expect, it } from "vitest";
import { dibujarPanoramica, elementoEn, HISTERESIS_ZOOM, MIN_ELEMENTOS_PANORAMICA, segmentosDe, usarPanoramica, ZOOM_PANORAMICO, type ContextoPanoramica, type NodoPanoramico } from "./panoramica";

const nodo = (id: string, x: number, y: number, ancho = 100, alto = 50, contenedor = false): NodoPanoramico => ({ id, x, y, ancho, alto, contenedor });

describe("cuándo se usa la panorámica", () => {
  it("nunca en un modelo pequeño, aunque el zoom sea mínimo", () => {
    expect(usarPanoramica(0.05, MIN_ELEMENTOS_PANORAMICA, false)).toBe(false);
  });
  it("en un modelo grande, por debajo del zoom umbral", () => {
    expect(usarPanoramica(ZOOM_PANORAMICO - 0.01, MIN_ELEMENTOS_PANORAMICA + 1, false)).toBe(true);
    expect(usarPanoramica(ZOOM_PANORAMICO, MIN_ELEMENTOS_PANORAMICA + 1, false)).toBe(false);
    expect(usarPanoramica(1, 5000, false)).toBe(false);
  });
  it("con histéresis: una vez activa no se desactiva hasta pasar el margen", () => {
    expect(usarPanoramica(ZOOM_PANORAMICO + HISTERESIS_ZOOM / 2, 1000, true)).toBe(true);
    expect(usarPanoramica(ZOOM_PANORAMICO + HISTERESIS_ZOOM, 1000, true)).toBe(false);
    expect(usarPanoramica(ZOOM_PANORAMICO + HISTERESIS_ZOOM / 2, 1000, false)).toBe(false);
  });
});

describe("segmentos de las relaciones", () => {
  it("une los puntos medios de los lados que se miran", () => {
    const a = nodo("a", 0, 0, 100, 50);
    const b = nodo("b", 300, 0, 100, 50);
    expect(segmentosDe([{ origen: a, destino: b }])).toEqual([100, 25, 300, 25]);
    expect(segmentosDe([{ origen: b, destino: a }])).toEqual([300, 25, 100, 25]);
    const c = nodo("c", 0, 200, 100, 50);
    expect(segmentosDe([{ origen: a, destino: c }])).toEqual([50, 50, 50, 200]);
  });
});

describe("elemento bajo el puntero", () => {
  const vista = { x: 10, y: 20, zoom: 0.1 };
  const nodos = [nodo("carril", 0, 0, 5000, 2000, true), nodo("a", 0, 0, 100, 50), nodo("b", 300, 0, 100, 50)];
  it("traduce de pantalla a escena y prefiere lo que no es contenedor", () => {
    expect(elementoEn(nodos, vista, 10 + 5, 20 + 2)).toBe("a");
    expect(elementoEn(nodos, vista, 10 + 35, 20 + 2)).toBe("b");
  });
  it("devuelve el contenedor si no hay nada encima y undefined fuera de todo", () => {
    expect(elementoEn(nodos, vista, 10 + 200, 20 + 100)).toBe("carril");
    expect(elementoEn(nodos, vista, 5, 5)).toBeUndefined();
  });
});

describe("dibujo", () => {
  function falso() {
    const llamadas: string[] = [];
    const ctx: ContextoPanoramica = {
      fillStyle: "",
      strokeStyle: "",
      lineWidth: 0,
      setTransform: (...a: number[]) => llamadas.push(`setTransform ${a.join(",")}`),
      clearRect: () => llamadas.push("clearRect"),
      beginPath: () => llamadas.push("beginPath"),
      moveTo: () => llamadas.push("moveTo"),
      lineTo: () => llamadas.push("lineTo"),
      stroke: () => llamadas.push("stroke"),
      fillRect: (x: number, y: number, w: number, h: number) => llamadas.push(`fillRect ${x},${y},${w},${h}`),
      strokeRect: () => llamadas.push("strokeRect"),
    };
    return { ctx, llamadas };
  }
  const colores = { relleno: "r", borde: "b", relacion: "l", seleccion: "s" };
  const tam = { ancho: 800, alto: 600, dpr: 2 };

  it("dibuja solo lo visible y las relaciones con un único trazo", () => {
    const { ctx, llamadas } = falso();
    const nodos = [nodo("a", 0, 0), nodo("lejos", 100000, 100000)];
    dibujarPanoramica(ctx, tam, { x: 0, y: 0, zoom: 0.1 }, nodos, [0, 0, 5000, 5000, 90000, 90000, 99000, 99000], new Set(), colores);
    expect(llamadas[0]).toBe("setTransform 2,0,0,2,0,0");
    expect(llamadas.filter((l) => l.startsWith("fillRect")).length).toBe(1);
    expect(llamadas.filter((l) => l === "stroke").length).toBeGreaterThanOrEqual(1);
    expect(llamadas.filter((l) => l === "moveTo").length).toBe(1);
  });

  it("marca la selección con su color", () => {
    const { ctx } = falso();
    const trazos: string[] = [];
    const original = ctx.strokeRect;
    ctx.strokeRect = (...a) => {
      trazos.push(String(ctx.strokeStyle));
      original(...a);
    };
    dibujarPanoramica(ctx, tam, { x: 0, y: 0, zoom: 0.1 }, [nodo("a", 0, 0), nodo("b", 200, 0)], [], new Set(["b"]), colores);
    expect(trazos).toContain("s");
  });
});

// 006 RF-054f: la panorámica conserva la franja de color de cada tabla.
describe("franja de color", () => {
  it("pinta una franja del alto de la cabecera, solo en los nodos con color", () => {
    const rects: string[] = [];
    let relleno = "";
    const ctx: ContextoPanoramica = {
      set fillStyle(v: string) {
        relleno = v;
      },
      get fillStyle() {
        return relleno;
      },
      strokeStyle: "",
      lineWidth: 1,
      setTransform: () => {},
      clearRect: () => {},
      beginPath: () => {},
      moveTo: () => {},
      lineTo: () => {},
      stroke: () => {},
      strokeRect: () => {},
      fillRect: (x, y, w, h) => void rects.push(`${relleno} ${x},${y},${w},${h}`),
    };
    const colores = { relleno: "f", borde: "b", relacion: "r", seleccion: "s" };
    dibujarPanoramica(ctx, { ancho: 800, alto: 600, dpr: 1 }, { x: 0, y: 0, zoom: 0.25 }, [{ ...nodo("a", 0, 0, 240, 200), color: "rojo" }, nodo("b", 400, 0, 240, 200)], [], new Set(), colores);
    expect(rects).toEqual(["f 0,0,60,50", "f 100,0,60,50", "rojo 0,0,60,8"]);
  });
});
