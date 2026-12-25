// 002 T048 · Paleta de órdenes (Ctrl+Mayús+P): RF-013 y RF-094.
import { fireEvent, render, screen } from "@testing-library/svelte";
import { tick } from "svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import ArnesPaleta from "./ArnesPaleta.svelte";
import { CLAVES_MENU } from "./menu";
import { ORDENES, filtrarOrdenes, recordarOrden, recientes } from "./paleta";

const t = CATALOGOS.es;
afterEach(() => {
  document.body.replaceChildren();
  localStorage.clear();
});

const nombres = () => screen.getAllByRole("option").map((o) => o.querySelector(".orden__nombre")?.textContent);

function montar(motivos: Partial<Record<string, string>> = {}) {
  const onElegir = vi.fn();
  render(Proveedor, { props: { componente: ArnesPaleta, props: { motivos, onElegir } } });
  return onElegir;
}

describe("órdenes de la paleta", () => {
  it("son todas las entradas del menú, incluida «Guardar como»", () => {
    const entradas = CLAVES_MENU.filter((k) => k.split(".").length === 3);
    expect(ORDENES.map((o) => o.clave)).toEqual(entradas);
  });

  it("busca sin distinguir acentos ni mayúsculas y por varias palabras", () => {
    const de = (q: string) => filtrarOrdenes(ORDENES, q, [], (o) => t[o.clave]).map((o) => o.accion);
    expect(de("DIAGNOSTICO")).toEqual(["diagnostico"]);
    expect(de("guardar todó")).toEqual(["guardar-todo"]);
    expect(de("zzz")).toEqual([]);
  });

  it("pone las recientes arriba, la última primero, sin repetir", () => {
    recordarOrden("acerca-de");
    recordarOrden("guardar");
    recordarOrden("acerca-de");
    expect(recientes()).toEqual(["acerca-de", "guardar"]);
    expect(filtrarOrdenes(ORDENES, "", recientes(), (o) => t[o.clave]).slice(0, 3).map((o) => o.accion)).toEqual(["acerca-de", "guardar", "nuevo"]);
  });
});

describe("PaletaOrdenes", () => {
  const campo = () => screen.getByRole("combobox", { name: t["paleta.buscar"] });

  it("muestra cada orden con su atajo y se maneja con el teclado", async () => {
    const onElegir = montar();
    expect(screen.getAllByRole("option")).toHaveLength(ORDENES.length);
    expect(screen.getByRole("option", { name: new RegExp(t["menu.archivo.guardarTodo"]) }).textContent).toContain("Ctrl+Shift+S");
    const primera = screen.getAllByRole("option")[0]!;
    expect(campo().getAttribute("aria-activedescendant")).toBe(primera.id);
    await fireEvent.keyDown(campo(), { key: "ArrowDown" });
    expect(campo().getAttribute("aria-activedescendant")).toBe(screen.getAllByRole("option")[1]!.id);
    await fireEvent.keyDown(campo(), { key: "End" });
    await fireEvent.keyDown(campo(), { key: "ArrowDown" });
    expect(campo().getAttribute("aria-activedescendant")).toBe(primera.id);
    await fireEvent.input(campo(), { target: { value: "acerca" } });
    await fireEvent.keyDown(campo(), { key: "Enter" });
    await tick();
    expect(onElegir).toHaveBeenCalledWith("acerca-de");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("atenúa lo no disponible, explica el motivo y no lo ejecuta", async () => {
    const onElegir = montar({ historial: "Abre un documento." });
    await fireEvent.input(campo(), { target: { value: "historial" } });
    const o = screen.getByRole("option");
    expect(o.getAttribute("aria-disabled")).toBe("true");
    expect(o.textContent).toContain("Abre un documento.");
    await fireEvent.keyDown(campo(), { key: "Enter" });
    await fireEvent.click(o);
    expect(onElegir).not.toHaveBeenCalled();
    expect(screen.getByRole("dialog")).toBeTruthy();
  });

  it("recuerda la orden usada y avisa cuando no hay coincidencias", async () => {
    montar();
    await fireEvent.click(screen.getByRole("option", { name: new RegExp(t["menu.ayuda.acercaDe"]) }));
    expect(recientes()).toEqual(["acerca-de"]);
    document.body.replaceChildren();
    montar();
    expect(nombres()[0]).toBe(t["menu.ayuda.acercaDe"]);
    await fireEvent.input(campo(), { target: { value: "zzz" } });
    expect(screen.queryAllByRole("option")).toHaveLength(0);
    expect(screen.getByRole("status").textContent).toContain(t["paleta.sinResultados"]);
  });
});
