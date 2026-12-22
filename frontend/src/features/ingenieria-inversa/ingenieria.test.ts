// 014 T016/T017 · UI-TEST-071 a UI-TEST-076 a nivel de componente con
// puertos simulados (la server build no lleva conexiones a bases de datos).
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import CentroAvisos from "../avisos/CentroAvisos.svelte";
import Comparacion from "./Comparacion.svelte";
import Importacion from "./Importacion.svelte";
import Programacion from "./Programacion.svelte";
import { aviso, crearDobles } from "./dobles";

const t = CATALOGOS.es;
afterEach(() => document.body.replaceChildren());
const montar = (componente: unknown, props: Record<string, unknown>) => render(Proveedor, { props: { componente, props } as never });

describe("Importación de catálogo (UI-SCR-028)", () => {
  it("UI-TEST-071: cambiar la profundidad actualiza el recuento y un esquema sin permiso no se marca y explica por qué", async () => {
    const d = crearDobles();
    montar(Importacion, { puertos: d.puertos, proyectoId: "p1", conexionId: "c1" });
    expect(await screen.findByText(t["ing.recuento"].replace("{objetos}", "2").replace("{dependencias}", "0"))).toBeTruthy();
    const sin = screen.getByRole("checkbox", { name: "auditoria" }) as HTMLInputElement;
    expect(sin.disabled).toBe(true);
    expect(screen.getByText(t["ing.sinPermiso"])).toBeTruthy();
    await fireEvent.change(screen.getByLabelText(t["ing.dep.sentido"]), { target: { value: "ambas" } });
    await fireEvent.input(screen.getByLabelText(t["ing.dep.profundidad"]), { target: { value: "2" } });
    expect(await screen.findByText(t["ing.recuento"].replace("{objetos}", "2").replace("{dependencias}", "2"))).toBeTruthy();
    // La pestaña sigue abierta: el árbol no se cerró.
    expect(screen.getByRole("checkbox", { name: "ventas" })).toBeTruthy();
  });

  it("UI-TEST-072: «Conservar definiciones completas» empieza desmarcada y muestra la advertencia", async () => {
    const d = crearDobles();
    montar(Importacion, { puertos: d.puertos, proyectoId: "p1", conexionId: "c1" });
    const caja = (await screen.findByRole("checkbox", { name: t["ing.definiciones"] })) as HTMLInputElement;
    expect(caja.checked).toBe(false);
    expect(screen.getByText(t["ing.definiciones.aviso"])).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: t["ing.importar"] }));
    await waitFor(() => expect(d.confirmaciones).toEqual([{ propuestaId: "prop-1", conservar: false }]));
  });
});

describe("Programación (UI-TEST-075)", () => {
  it("programar cada 15 minutos en otra zona muestra la próxima ejecución en hora local con fecha y zona", async () => {
    const d = crearDobles();
    montar(Programacion, { puertos: d.puertos, proyectoId: "p1", conexionId: "c1" });
    await fireEvent.input(screen.getByLabelText(t["ing.prog.intervalo"]), { target: { value: "15" } });
    await fireEvent.input(screen.getByLabelText(t["ing.prog.zona"]), { target: { value: "America/New_York" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ing.prog.guardar"] }));
    const texto = t["ing.prog.proxima"].replace("{local}", "2026-12-21 10:00").replace("{zonaLocal}", "Europe/Madrid").replace("{zonaConexion}", "America/New_York");
    expect(await screen.findByText(texto)).toBeTruthy();
    expect(d.programaciones).toEqual([{ intervaloMinutos: 15, zona: "America/New_York", alAbrir: false, produccion: false }]);
  });
});

describe("Comparación (UI-TEST-076)", () => {
  it("un esquema no leído se marca y sus tablas no aparecen como bajas; la baja se confirma a mano", async () => {
    const d = crearDobles();
    d.comparacion = {
      diferencias: [{ id: "d1", tipo: "alta", objeto: "tabla:ventas.devoluciones", elementoTipo: "tabla" }],
      noLeidas: ["esquema:maestros"],
      pendientes: ["tabla:maestros.paises"],
    };
    montar(Comparacion, { puertos: d.puertos, documentoId: "doc-1", revision: 1 });
    expect(await screen.findByText(t["cmp.noLeidas"].replace("{partes}", "esquema:maestros"))).toBeTruthy();
    expect(screen.queryByText(t["cmp.tipo.baja"])).toBeNull();
    const lista = screen.getByRole("list", { name: t["cmp.pendientes"] });
    const baja = within(lista).getByRole("checkbox", { name: t["cmp.confirmarBaja"].replace("{objeto}", "tabla:maestros.paises") }) as HTMLInputElement;
    expect(baja.checked).toBe(false);
    // Revisar antes de aplicar: se simula y no se aplica nada.
    await fireEvent.click(baja);
    await fireEvent.click(screen.getByRole("checkbox", { name: t["cmp.seleccionar"].replace("{id}", "d1") }));
    await fireEvent.click(screen.getByRole("button", { name: t["cmp.revisar"] }));
    await waitFor(() => expect(d.aplicaciones).toEqual([{ simular: true, seleccion: ["d1"], renombrados: [], bajasConfirmadas: ["tabla:maestros.paises"] }]));
    await fireEvent.click(screen.getByRole("button", { name: t["cmp.aplicar"] }));
    await waitFor(() => expect(d.aplicaciones[1]?.simular).toBe(false));
    expect(await screen.findByText(t["cmp.aplicada"])).toBeTruthy();
  });

  it("un renombrado solo se aplica si se confirma", async () => {
    const d = crearDobles();
    d.comparacion = { diferencias: [{ id: "r1", tipo: "renombrado", objeto: "tabla:a.x", destino: "tabla:a.y", elementoTipo: "tabla", confianza: 0.9 }], noLeidas: [], pendientes: [] };
    montar(Comparacion, { puertos: d.puertos, documentoId: "doc-1", revision: 1 });
    await fireEvent.click(await screen.findByRole("checkbox", { name: t["cmp.seleccionar"].replace("{id}", "r1") }));
    await fireEvent.click(screen.getByRole("button", { name: t["cmp.aplicar"] }));
    await waitFor(() => expect(d.aplicaciones[0]).toEqual({ simular: false, seleccion: ["r1"], renombrados: [], bajasConfirmadas: [] }));
  });
});

describe("Centro de avisos (UI-SCR-029)", () => {
  it("UI-TEST-073: la importancia se distingue sin color y «Ver comparación» no aplica nada", async () => {
    const d = crearDobles();
    d.avisos = [aviso(), aviso({ id: "a2", importancia: "baja", objeto: "tabla:ventas.nueva", elementoTipo: "tabla", tipo: "alta" })];
    const abiertos: string[] = [];
    montar(CentroAvisos, { puertos: d.puertos, proyectoId: "p1", onVerComparacion: (a: { id: string }) => abiertos.push(a.id) });
    const alta = await screen.findByText(t["av.importancia.alta"]);
    expect(alta.textContent).toContain("▲");
    expect(screen.getByText(t["av.importancia.baja"]).textContent).toContain("▽");
    expect(screen.getAllByText(t["av.detectado"].replace("{n}", "3"))).toHaveLength(2);
    await fireEvent.click(screen.getAllByRole("button", { name: t["av.verComparacion"] })[0]!);
    expect(abiertos).toEqual(["a1"]);
    expect(d.aplicaciones).toEqual([]);
  });

  it("UI-TEST-074: «Mientras no cambie» descarta con ese alcance; las exclusiones se ven y se quitan en Reglas y exclusiones", async () => {
    const d = crearDobles();
    d.avisos = [aviso()];
    montar(CentroAvisos, { puertos: d.puertos, proyectoId: "p1", onVerComparacion: () => {} });
    await fireEvent.click(await screen.findByRole("button", { name: t["av.descartar"] }));
    await fireEvent.click(screen.getByRole("menuitem", { name: t["av.descartar.identica"] }));
    await fireEvent.input(screen.getByLabelText(t["av.descartar.motivo"]), { target: { value: "lo acepta el equipo" } });
    await fireEvent.click(screen.getByRole("button", { name: t["av.descartar.confirmar"] }));
    await waitFor(() => expect(d.descartes).toEqual([{ id: "a1", modo: "identica", hasta: undefined, motivo: "lo acepta el equipo" }]));
    await fireEvent.click(screen.getByRole("tab", { name: t["av.pestana.reglas"] }));
    expect(await screen.findByText(t["av.exclusiones.nota"])).toBeTruthy();
    await fireEvent.click(await screen.findByRole("button", { name: t["av.exclusion.borrar"].replace("{objeto}", "columna:ventas.pedidos.importe") }));
    await waitFor(() => expect(d.exclusiones).toEqual([]));
  });

  it("muestra las reglas que clasifican el aviso y permite crear y borrar reglas", async () => {
    const d = crearDobles();
    d.avisos = [aviso({ reglas: ["r1"], predeterminada: false })];
    d.reglas = [{ id: "r1", proyectoId: "p1", ambito: "esquema", objetivo: "ventas", importancia: "alta" }];
    montar(CentroAvisos, { puertos: d.puertos, proyectoId: "p1", onVerComparacion: () => {} });
    expect(await screen.findByText(t["av.reglasQueAplican"].replace("{reglas}", "r1"))).toBeTruthy();
    await fireEvent.click(screen.getByRole("tab", { name: t["av.pestana.reglas"] }));
    await fireEvent.change(await screen.findByLabelText(t["av.regla.ambito"]), { target: { value: "tabla" } });
    await fireEvent.input(screen.getByLabelText(t["av.regla.objetivo"]), { target: { value: "tabla:ventas.pedidos" } });
    await fireEvent.change(screen.getByLabelText(t["av.regla.importancia"]), { target: { value: "baja" } });
    await fireEvent.click(screen.getByRole("button", { name: t["av.regla.guardar"] }));
    await waitFor(() => expect(d.reglas).toHaveLength(2));
    await fireEvent.click(screen.getByRole("button", { name: t["av.regla.borrar"].replace("{id}", "r1") }));
    await waitFor(() => expect(d.reglas).toHaveLength(1));
  });
});
