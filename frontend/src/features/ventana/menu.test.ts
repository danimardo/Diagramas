// 001 T053 · barra de menú nativa: etiquetas traducidas en los cuatro idiomas
// y conexión de cada entrada con la misma acción que su atajo.
import { describe, expect, it, vi } from "vitest";
import { menuAccionEventoDTO } from "../../shared/contratos-menu";
import { CATALOGOS, crearTraductor } from "../../shared/i18n/index.svelte";
import { IDIOMAS } from "../../shared/contratos";
import { CLAVES_MENU, conectarMenu, ejecutarAccionMenu, etiquetasMenu } from "./menu";
import type { PuertosMenu } from "../../shared/puertos-menu";

// Debe coincidir con menu.Claves() de internal/menu (la prueba de Go fija la misma lista).
const CLAVES_GO = [
  "menu.archivo",
  "menu.archivo.nuevo",
  "menu.archivo.abrir",
  "menu.archivo.guardar",
  "menu.archivo.salir",
  "menu.ayuda",
  "menu.ayuda.preferencias",
  "menu.ayuda.acercaDe",
];

describe("etiquetas del menú", () => {
  it("piden exactamente las claves que valida Go", () => {
    expect([...CLAVES_MENU]).toEqual(CLAVES_GO);
  });

  it.each(IDIOMAS)("%s traduce todas las entradas, sin vacíos ni tabuladores, en 64 caracteres o menos", (idioma) => {
    const e = etiquetasMenu(crearTraductor(idioma).t);
    expect(Object.keys(e)).toEqual(CLAVES_GO);
    for (const [k, v] of Object.entries(e)) {
      expect(v.trim(), k).not.toBe("");
      expect(v, k).not.toMatch(/\p{Cc}/u);
      expect([...v].length, k).toBeLessThanOrEqual(64);
    }
  });

  it("los idiomas se distinguen: el inglés no repite el español", () => {
    expect(etiquetasMenu(crearTraductor("en").t)["menu.archivo.guardar"]).toBe("Save");
    expect(etiquetasMenu(crearTraductor("es").t)["menu.archivo.guardar"]).toBe("Guardar");
    expect(Object.keys(CATALOGOS)).toHaveLength(4);
  });
});

describe("acciones del menú", () => {
  const acciones = () => ({ nuevo: vi.fn(), abrir: vi.fn(), guardar: vi.fn(), preferencias: vi.fn(), acercaDe: vi.fn() });

  it("cada acción llama a la misma función que su atajo", () => {
    const a = acciones();
    for (const x of ["nuevo", "abrir", "guardar", "preferencias", "acerca-de"] as const) ejecutarAccionMenu(x, a);
    expect(a.nuevo).toHaveBeenCalledTimes(1);
    expect(a.abrir).toHaveBeenCalledTimes(1);
    expect(a.guardar).toHaveBeenCalledTimes(1);
    expect(a.preferencias).toHaveBeenCalledTimes(1);
    expect(a.acercaDe).toHaveBeenCalledTimes(1);
  });

  it("«salir» lo atiende Go y una acción desconocida se ignora", () => {
    const a = acciones();
    ejecutarAccionMenu("salir", a);
    ejecutarAccionMenu("inventada", a);
    expect(Object.values(a).every((f) => f.mock.calls.length === 0)).toBe(true);
  });

  it("el evento de Go solo admite acciones conocidas y sin campos extra", () => {
    expect(menuAccionEventoDTO.safeParse({ accion: "guardar" }).success).toBe(true);
    expect(menuAccionEventoDTO.safeParse({ accion: "formatear" }).success).toBe(false);
    expect(menuAccionEventoDTO.safeParse({ accion: "guardar", x: 1 }).success).toBe(false);
  });
});

describe("conectarMenu", () => {
  function puertos() {
    let oyente: ((a: string) => void) | undefined;
    const p: PuertosMenu = {
      fijarEtiquetas: vi.fn().mockResolvedValue(undefined),
      alAccion: (cb) => ((oyente = cb), () => (oyente = undefined)),
    };
    return { p, emitir: (a: string) => oyente?.(a), oyendo: () => oyente !== undefined };
  }

  it("envía las etiquetas al conectar y las reenvía al cambiar de idioma", async () => {
    const { p } = puertos();
    const t = crearTraductor("es");
    const c = conectarMenu(p, t, () => {});
    await c.sincronizar();
    expect(p.fijarEtiquetas).toHaveBeenLastCalledWith(expect.objectContaining({ "menu.archivo": "Archivo" }));
    t.fijar("en");
    await c.sincronizar();
    expect(p.fijarEtiquetas).toHaveBeenLastCalledWith(expect.objectContaining({ "menu.archivo": "File" }));
    expect(p.fijarEtiquetas).toHaveBeenCalledTimes(2);
  });

  it("recupera: si Go rechaza las etiquetas no rompe y el siguiente envío sigue funcionando", async () => {
    const { p } = puertos();
    vi.mocked(p.fijarEtiquetas).mockRejectedValueOnce(new Error("MEN-ETIQUETAS-INVALIDAS"));
    const c = conectarMenu(p, crearTraductor("es"), () => {});
    await expect(c.sincronizar()).resolves.toBeUndefined();
    await c.sincronizar();
    expect(p.fijarEtiquetas).toHaveBeenCalledTimes(2);
  });

  it("entrega a la interfaz las acciones que emite Go y deja de oír al liberar", () => {
    const { p, emitir, oyendo } = puertos();
    const recibidas: string[] = [];
    const c = conectarMenu(p, crearTraductor("es"), (a) => recibidas.push(a));
    emitir("preferencias");
    expect(recibidas).toEqual(["preferencias"]);
    c.liberar();
    expect(oyendo()).toBe(false);
  });
});
