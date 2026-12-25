// 015 T028 · Gráfico en paralelo (RF-062i, CA-062a): mismas diferencias que la
// lista, marcas con símbolo y texto, filtro, teclado y escala compartida.
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import { crearDobles } from "../migraciones/dobles";
import Comparador from "./Comparador.svelte";

afterEach(() => document.body.replaceChildren());

async function montar() {
  render(Proveedor, { props: { componente: Comparador, props: { puertos: crearDobles().puertos, proyectoId: "p1", origen: { tipo: "documento" }, destino: { tipo: "documento" } } } });
  const grafico = await screen.findByRole("group", { name: "Gráfico en paralelo" });
  return {
    grafico,
    lista: screen.getByRole("list", { name: "Lista de diferencias" }),
    actual: within(grafico).getByRole("group", { name: "Gráfico: Estado actual" }),
    modelo: within(grafico).getByRole("group", { name: "Gráfico: Modelo" }),
  };
}
const nodos = (e: HTMLElement) => [...e.querySelectorAll("[data-nodo]")].map((n) => n.getAttribute("data-nodo")).sort();

describe("gráfico en paralelo", () => {
  it("marca cada diferencia en su lado con símbolo y texto", async () => {
    const { actual, modelo } = await montar();
    expect(nodos(actual)).toEqual(["d2", "d3", "d4"]);
    expect(nodos(modelo)).toEqual(["d1", "d3", "d5"]);
    expect(actual.querySelector('[data-nodo="d2"]')?.textContent).toContain("−");
    expect(actual.querySelector('[data-nodo="d2"]')?.textContent).toContain("Baja");
    expect(modelo.querySelector('[data-nodo="d1"]')?.textContent).toContain("Alta");
  });

  it("elegir en la lista resalta en el gráfico y elegir en el gráfico marca la lista", async () => {
    const { lista, actual, modelo } = await montar();
    await fireEvent.click(within(lista).getByRole("button", { name: /viejo/ }));
    expect(actual.querySelector('[data-nodo="d2"]')?.textContent).toContain("Resaltada");
    await fireEvent.click(modelo.querySelector('[data-nodo="d1"]')!);
    expect(within(lista).getByRole("button", { name: /nueva/ }).getAttribute("aria-pressed")).toBe("true");
  });

  it("filtra por tipo de cambio", async () => {
    const { actual, modelo } = await montar();
    await fireEvent.change(screen.getByLabelText("Mostrar"), { target: { value: "cambio" } });
    await waitFor(() => expect(nodos(modelo)).toEqual(["d3"]));
    expect(nodos(actual)).toEqual(["d3"]);
    expect(modelo.textContent).not.toContain("nueva");
  });

  it("los dos lados comparten escala y desplazamiento, con botones y con teclado", async () => {
    const { grafico, actual, modelo } = await montar();
    const estado = (e: HTMLElement) => [e.dataset.escala, e.dataset.x, e.dataset.y];
    await fireEvent.click(within(grafico).getByRole("button", { name: "Acercar" }));
    expect(actual.dataset.escala).toBe("1.25");
    expect(estado(modelo)).toEqual(estado(actual));
    await fireEvent.keyDown(modelo, { key: "ArrowRight" });
    await fireEvent.keyDown(modelo, { key: "-" });
    expect(actual.dataset.escala).toBe("1");
    expect(Number(actual.dataset.x)).toBeLessThan(0);
    expect(estado(modelo)).toEqual(estado(actual));
    await fireEvent.keyDown(actual, { key: "0" });
    expect(estado(modelo)).toEqual(["1", "0", "0"]);
  });
});
