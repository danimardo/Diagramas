// 017 T009 · Modo de rendimiento en la interfaz: medida, estado y carga
// progresiva con relojes falsos. El dibujo real se prueba en
// tests/e2e/rendimiento.spec.ts.
import { describe, expect, it, vi } from "vitest";
import type { ModoRendimiento, MuestraFps } from "../../shared/contratos-rendimiento";
import { conEfectosReducidos } from "../../shared/apariencia";
import type { PuertosRendimiento } from "../../shared/puertos-rendimiento";
import { CargaProgresiva, LOTE_CARGA, UMBRAL_CARGA } from "./carga.svelte";
import { MedidorFps } from "./medidor";
import { GestorRendimiento } from "./rendimiento.svelte";

/** Reloj con requestAnimationFrame controlado. */
function reloj() {
  let ahora = 0;
  let pendiente: (() => void) | null = null;
  return {
    base: { ahora: () => ahora, pedir: (f: () => void) => ((pendiente = f), 1), cancelar: () => (pendiente = null) },
    pendiente: () => pendiente !== null,
    /** Avanza a `fps` cuadros por segundo durante `ms`. */
    avanzar(ms: number, fps: number) {
      const fin = ahora + ms;
      while (ahora < fin) {
        ahora += 1000 / fps;
        const f = pendiente;
        pendiente = null;
        f?.();
      }
    },
  };
}

describe("medidor de FPS", () => {
  it("solo mide mientras se navega y envía como máximo una muestra por segundo", () => {
    const r = reloj();
    const enviadas: MuestraFps[] = [];
    const m = new MedidorFps((x) => enviadas.push(x), r.base);
    r.avanzar(3000, 60);
    expect(enviadas).toHaveLength(0);
    for (let i = 0; i < 8; i++) {
      m.actividad();
      r.avanzar(500, 60);
    }
    expect(enviadas.length).toBeGreaterThanOrEqual(3);
    expect(enviadas.length).toBeLessThanOrEqual(4);
    for (const x of enviadas) expect(x.fps).toBeCloseTo(60, -1);
    const n = enviadas.length;
    r.avanzar(5000, 60);
    expect(enviadas.length).toBeLessThanOrEqual(n + 1);
    expect(r.pendiente()).toBe(false);
  });

  it("los instantes crecen y los FPS bajos se ven", () => {
    const r = reloj();
    const enviadas: MuestraFps[] = [];
    const m = new MedidorFps((x) => enviadas.push(x), r.base);
    for (let i = 0; i < 6; i++) {
      m.actividad();
      r.avanzar(500, 20);
    }
    expect(enviadas.length).toBeGreaterThan(1);
    for (const x of enviadas) expect(x.fps).toBeLessThan(30);
    expect(Date.parse(enviadas[1]!.instante)).toBeGreaterThan(Date.parse(enviadas[0]!.instante));
    m.parar();
    expect(r.pendiente()).toBe(false);
  });
});

function puertos(estado: ModoRendimiento = { activo: false }) {
  let oyente: ((d: { documentoId: string } & ModoRendimiento) => void) | undefined;
  const p: PuertosRendimiento = {
    estado: vi.fn(async () => estado),
    muestras: vi.fn(async () => estado),
    alCambiar: (cb) => {
      oyente = cb;
      return () => (oyente = undefined);
    },
  };
  return { p, emitir: (d: { documentoId: string } & ModoRendimiento) => oyente?.(d) };
}

describe("gestor del modo", () => {
  it("consulta el estado, sigue el evento y separa los documentos", async () => {
    const { p, emitir } = puertos({ activo: true, motivo: "tamaño" });
    const g = new GestorRendimiento(p);
    const soltar = g.conectar();
    await g.consultar("a");
    expect(g.de("a")).toEqual({ activo: true, motivo: "tamaño" });
    expect(g.de("b").activo).toBe(false);
    emitir({ documentoId: "b", activo: true, motivo: "fluidez" });
    expect(g.de("b").motivo).toBe("fluidez");
    emitir({ documentoId: "b", activo: false });
    expect(g.de("b").activo).toBe(false);
    soltar();
    emitir({ documentoId: "a", activo: false });
    expect(g.de("a").activo).toBe(true);
  });

  it("un fallo al enviar muestras no interrumpe el lienzo", async () => {
    const { p } = puertos();
    p.muestras = vi.fn(async () => Promise.reject(new Error("x")));
    const g = new GestorRendimiento(p);
    await expect(g.enviar("a", { instante: new Date().toISOString(), fps: 10 })).resolves.toBeUndefined();
  });
});

describe("efectos reducidos", () => {
  const a = { tema: "light" as const, efectos: null, movimiento: null };
  it("pasa el vidrio a opaco sin tocar tema ni movimiento y respeta «sin efectos»", () => {
    expect(conEfectosReducidos(a, true)).toEqual({ ...a, efectos: "lite" });
    expect(conEfectosReducidos(a, false)).toEqual(a);
    expect(conEfectosReducidos({ ...a, efectos: "off" }, true).efectos).toBe("off");
  });
});

describe("carga progresiva", () => {
  it("un modelo dentro del límite se carga de una vez", () => {
    const c = new CargaProgresiva();
    c.fijarTotal("a", UMBRAL_CARGA);
    expect(c.completa).toBe(true);
    expect(c.cargados).toBe(UMBRAL_CARGA);
  });

  it("uno mayor entra por lotes, se detiene y se reanuda sin perder lo cargado", () => {
    const c = new CargaProgresiva();
    c.fijarTotal("a", 5000);
    expect(c.cargados).toBe(LOTE_CARGA);
    c.avanzar();
    expect(c.cargados).toBe(2 * LOTE_CARGA);
    c.detener();
    c.avanzar();
    expect(c.cargados).toBe(2 * LOTE_CARGA);
    expect(c.completa).toBe(false);
    c.reanudar();
    while (!c.completa) c.avanzar();
    expect(c.cargados).toBe(5000);
  });

  it("editar un documento ya cargado no reinicia la carga; otro documento, sí", () => {
    const c = new CargaProgresiva();
    c.fijarTotal("a", 5000);
    while (!c.completa) c.avanzar();
    c.fijarTotal("a", 5001);
    expect(c.completa).toBe(true);
    c.fijarTotal("b", 5000);
    expect(c.cargados).toBe(LOTE_CARGA);
  });

  it("un elemento pedido se dibuja aunque su zona no esté cargada", () => {
    const c = new CargaProgresiva();
    c.fijarTotal("a", 5000);
    c.pedir("tabla:z");
    expect(c.pedidos.has("tabla:z")).toBe(true);
    c.fijarTotal("b", 5000);
    expect(c.pedidos.size).toBe(0);
  });
});
