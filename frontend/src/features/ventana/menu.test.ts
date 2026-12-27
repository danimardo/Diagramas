// 001 T053 · barra de menú nativa: etiquetas traducidas en los cuatro idiomas
// y conexión de cada entrada con la misma acción que su atajo.
import { describe, expect, it, vi } from "vitest";
import { menuAccionEventoDTO } from "../../shared/contratos-menu";
import { CATALOGOS, crearTraductor } from "../../shared/i18n/index.svelte";
import { IDIOMAS } from "../../shared/contratos";
import { CLAVES_MENU, accionesHabilitadas, conectarMenu, ejecutarAccionMenu, esCampoDeTexto, etiquetasMenu } from "./menu";
import type { PuertosMenu } from "../../shared/puertos-menu";

// Debe coincidir con menu.Claves() de internal/menu (la prueba de Go fija la misma lista).
const CLAVES_GO = [
  "menu.archivo",
  "menu.archivo.nuevo",
  "menu.archivo.nuevoProyecto",
  "menu.archivo.abrir",
  "menu.archivo.anadirAProyecto",
  "menu.archivo.guardar",
  "menu.archivo.guardarComo",
  "menu.archivo.guardarProyecto",
  "menu.archivo.guardarVentana",
  "menu.archivo.guardarTodo",
  "menu.archivo.cerrar",
  "menu.archivo.cerrarTodo",
  "menu.archivo.salir",
  "menu.editar",
  "menu.editar.renombrar",
  "menu.ver",
  "menu.ver.inicio",
  "menu.ver.historial",
  "menu.ver.comparar",
  "menu.ayuda",
  "menu.ayuda.preferencias",
  "menu.ayuda.diagnostico",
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
  const acciones = () => ({ nuevo: vi.fn(), nuevoProyecto: vi.fn(), abrir: vi.fn(), anadirAProyecto: vi.fn(), guardar: vi.fn(), guardarComo: vi.fn(), guardarProyecto: vi.fn(), guardarVentana: vi.fn(), guardarTodo: vi.fn(), cerrar: vi.fn(), cerrarTodo: vi.fn(), inicio: vi.fn(), renombrar: vi.fn(), historial: vi.fn(), comparar: vi.fn(), preferencias: vi.fn(), diagnostico: vi.fn(), acercaDe: vi.fn() });

  it("cada acción llama a la misma función que su atajo", () => {
    const a = acciones();
    for (const x of ["nuevo", "nuevo-proyecto", "anadir-a-proyecto", "abrir", "guardar", "guardar-como", "guardar-proyecto", "guardar-ventana", "guardar-todo", "cerrar", "cerrar-todo", "inicio", "renombrar", "historial", "comparar", "preferencias", "diagnostico", "acerca-de"] as const) ejecutarAccionMenu(x, a);
    expect(a.nuevo).toHaveBeenCalledTimes(1);
    expect(a.abrir).toHaveBeenCalledTimes(1);
    expect(a.guardar).toHaveBeenCalledTimes(1);
    expect(a.preferencias).toHaveBeenCalledTimes(1);
    expect(a.acercaDe).toHaveBeenCalledTimes(1);
    for (const f of [a.nuevoProyecto, a.anadirAProyecto, a.guardarComo, a.guardarProyecto, a.guardarVentana, a.guardarTodo, a.cerrar, a.cerrarTodo, a.inicio, a.renombrar, a.historial, a.comparar, a.diagnostico]) expect(f).toHaveBeenCalledTimes(1);
  });

  it("«salir» lo atiende Go y una acción desconocida se ignora", () => {
    const a = acciones();
    ejecutarAccionMenu("salir", a);
    ejecutarAccionMenu("inventada", a);
    expect(Object.values(a).every((f) => f.mock.calls.length === 0)).toBe(true);
  });

  it("el evento de Go solo admite acciones conocidas y sin campos extra", () => {
    expect(menuAccionEventoDTO.safeParse({ accion: "guardar" }).success).toBe(true);
    for (const x of ["nuevo-proyecto", "anadir-a-proyecto", "guardar-como", "guardar-proyecto", "guardar-ventana", "guardar-todo", "cerrar", "cerrar-todo", "inicio", "renombrar", "historial", "comparar", "diagnostico"]) expect(menuAccionEventoDTO.safeParse({ accion: x }).success).toBe(true);
    expect(menuAccionEventoDTO.safeParse({ accion: "formatear" }).success).toBe(false);
    expect(menuAccionEventoDTO.safeParse({ accion: "guardar", x: 1 }).success).toBe(false);
  });
});

describe("conectarMenu", () => {
  function puertos() {
    let oyente: ((a: string) => void) | undefined;
    const p: PuertosMenu = {
      fijarEtiquetas: vi.fn().mockResolvedValue(undefined),
      fijarHabilitadas: vi.fn().mockResolvedValue(undefined),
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

describe("entradas condicionales (001 T054)", () => {
  it("accionesHabilitadas devuelve solo lo que procede, en orden estable", () => {
    const nada = { renombrar: false, historial: false, comparar: false, guardarComo: false, guardarProyecto: false, guardarVentana: false, anadirAProyecto: false, cerrar: false, cerrarTodo: false };
    expect(accionesHabilitadas(nada)).toEqual([]);
    expect(accionesHabilitadas({ ...nada, renombrar: true, historial: true, comparar: true })).toEqual(["renombrar", "historial", "comparar"]);
    expect(accionesHabilitadas({ ...nada, historial: true, guardarVentana: true, guardarComo: true, guardarProyecto: true })).toEqual(["historial", "guardar-como", "guardar-proyecto", "guardar-ventana"]);
    expect(accionesHabilitadas({ ...nada, anadirAProyecto: true })).toEqual(["anadir-a-proyecto"]);
    expect(accionesHabilitadas({ ...nada, cerrar: true, cerrarTodo: true })).toEqual(["cerrar", "cerrar-todo"]);
  });

  it("envía el estado a Go y un rechazo no rompe", async () => {
    const p: PuertosMenu = { fijarEtiquetas: vi.fn(), fijarHabilitadas: vi.fn().mockRejectedValueOnce(new Error("MEN-ACCION-INVALIDA")).mockResolvedValue(undefined), alAccion: () => () => {} };
    const c = conectarMenu(p, crearTraductor("es"), () => {});
    await expect(c.fijarHabilitadas(["renombrar"])).resolves.toBeUndefined();
    await c.fijarHabilitadas([]);
    expect(p.fijarHabilitadas).toHaveBeenNthCalledWith(1, ["renombrar"]);
    expect(p.fijarHabilitadas).toHaveBeenNthCalledWith(2, []);
  });

  it("F2 no se atiende dentro de un campo de texto", () => {
    const campo = (html: string) => {
      const d = document.createElement("div");
      d.innerHTML = html;
      document.body.append(d);
      return d.firstElementChild as HTMLElement;
    };
    expect(esCampoDeTexto(campo("<input type='text'>"))).toBe(true);
    expect(esCampoDeTexto(campo("<textarea></textarea>"))).toBe(true);
    expect(esCampoDeTexto(campo("<select></select>"))).toBe(true);
    expect(esCampoDeTexto(campo("<div contenteditable='true'></div>"))).toBe(true);
    expect(esCampoDeTexto(campo("<input type='checkbox'>"))).toBe(false);
    expect(esCampoDeTexto(campo("<button>x</button>"))).toBe(false);
    expect(esCampoDeTexto(null)).toBe(false);
  });
});
