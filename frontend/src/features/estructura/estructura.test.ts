// 005 · T013: modelo y árbol de la vista estructurada (RF-105).
import { fireEvent, render, screen } from "@testing-library/svelte";
import { describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import type { EscenaDTO } from "../../shared/contratos-escena";
import { Seleccion } from "../lienzo/seleccion.svelte";
import Estructura from "./Estructura.svelte";
import { construirEstructura } from "./modelo";

const g = { x: 0, y: 0, ancho: 1, alto: 1 };
const escena: EscenaDTO = {
  documentoId: "d", revision: 1, estado: "vigente", motor: { nombre: "p", version: "1" },
  elementos: [
    { id: "tabla:pedidos", tipo: "tabla", geometria: g, etiqueta: "pedidos" },
    { id: "columna:pedidos.cliente_id", tipo: "columna", geometria: g, etiqueta: "cliente_id", padre: "tabla:pedidos" },
    { id: "tabla:clientes", tipo: "tabla", geometria: g, etiqueta: "clientes" },
    { id: "columna:clientes.id", tipo: "columna", geometria: g, etiqueta: "clientes.id", padre: "tabla:clientes" },
  ],
  relaciones: [
    { id: "rel:1", tipo: "fisica", origen: "columna:pedidos.cliente_id", destino: "columna:clientes.id", puntos: [], cardinalidad: "N:1" },
    { id: "rel:2", tipo: "fisica", origen: "tabla:clientes", destino: "tabla:pedidos", puntos: [] },
  ],
  limites: g,
};

describe("construirEstructura", () => {
  it("lista los elementos de primer nivel ordenados y cuelga cada relación de la raíz de su origen", () => {
    const e = construirEstructura(escena);
    expect(e.map((x) => x.etiqueta)).toEqual(["clientes", "pedidos"]);
    expect(e.find((x) => x.id === "tabla:pedidos")?.relaciones).toEqual([
      { id: "rel:1", origen: "cliente_id", destino: "clientes.id", cardinalidad: "N:1", tipo: "fisica" },
    ]);
    expect(e.find((x) => x.id === "tabla:clientes")?.relaciones.map((r) => r.id)).toEqual(["rel:2"]);
  });
});

describe("Estructura", () => {
  function pintar(sel = new Seleccion()) {
    render(Proveedor, { props: { componente: Estructura, props: { escena, seleccion: sel } } });
    return sel;
  }

  it("expone un árbol con nivel, posición y estado expandido", () => {
    pintar();
    const items = screen.getAllByRole("treeitem");
    expect(items).toHaveLength(2);
    expect(items[0]).toHaveAttribute("aria-level", "1");
    expect(items[0]).toHaveAttribute("aria-expanded", "false");
    expect(items[1]).toHaveAttribute("aria-posinset", "2");
  });

  it("con flechas se recorre, se expande y la relación se lee con extremos y cardinalidad", async () => {
    pintar();
    const pedidos = screen.getByRole("treeitem", { name: /pedidos/ });
    pedidos.focus();
    await fireEvent.keyDown(pedidos, { key: "ArrowRight" });
    const rel = await screen.findByRole("treeitem", { name: "cliente_id → clientes.id, muchos a uno" });
    expect(rel).toHaveAttribute("aria-level", "2");
    await fireEvent.keyDown(pedidos, { key: "ArrowRight" });
    expect(rel).toHaveFocus();
  });

  it("Intro selecciona y pide revelar en el lienzo; la selección se refleja en aria-selected", async () => {
    const sel = pintar();
    const pedidos = screen.getByRole("treeitem", { name: /pedidos/ });
    await fireEvent.keyDown(pedidos, { key: "ArrowRight" });
    const rel = await screen.findByRole("treeitem", { name: /cliente_id/ });
    await fireEvent.keyDown(rel, { key: "Enter" });
    expect(sel.ids).toEqual(["rel:1"]);
    expect(sel.revelar?.id).toBe("rel:1");
    expect(rel).toHaveAttribute("aria-selected", "true");
  });

  it("sin elementos muestra el estado vacío", () => {
    render(Proveedor, { props: { componente: Estructura, props: { escena: null, seleccion: new Seleccion() } } });
    expect(screen.getByText("No hay elementos que mostrar.")).toBeInTheDocument();
  });
});
