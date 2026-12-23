// 010 · UI-SCR-020: pasos del historial, previsualización sin cambiar el
// documento, Escape, restaurar y estado no restaurable (UI-TEST-040).
import { fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { describe, expect, it, vi } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import type { EntradaHistorialDTO } from "../../shared/contratos-edicion";
import { FalloDominio } from "../../shared/puertos";
import { puertosEdicion } from "../edicion/dobles";
import { EstadoHistorial } from "./historial.svelte";
import PanelHistorial from "./PanelHistorial.svelte";

const entradas: EntradaHistorialDTO[] = [
  { puntoId: "paso:3:d1", grupo: "g3", origen: "lienzo", ambito: "documento", descripcion: "Mover 3 tablas", instante: "2026-12-21T10:52:00Z", actual: true, deshecha: false, disponible: true },
  { puntoId: "paso:2:d1", grupo: "g2", origen: "codigo", ambito: "documento", descripcion: "Editar pedidos", instante: "2026-12-21T10:51:00Z", actual: false, deshecha: false, disponible: true },
  { grupo: "g0", origen: "codigo", ambito: "documento", instante: "2026-12-21T09:12:00Z", actual: false, deshecha: false, disponible: false },
  { grupo: "gv", origen: "lienzo", ambito: "complemento", descripcion: "Estilo", actual: false, deshecha: false, disponible: true },
];

function montar(extra = {}) {
  const p = puertosEdicion({ historial: { ...puertosEdicion().historial, entradas: vi.fn(() => Promise.resolve(entradas)), ...extra } });
  const estado = new EstadoHistorial(p);
  render(Proveedor, { props: { componente: PanelHistorial, props: { estado, documentoId: "d1", revision: 1 } } });
  return { p, estado };
}

describe("PanelHistorial", () => {
  it("lista los pasos con origen, marca del estado actual con texto y los no restaurables atenuados con su motivo", async () => {
    montar();
    await screen.findByText("Mover 3 tablas");
    const items = screen.getAllByRole("listitem");
    expect(items[0]!).toHaveAttribute("data-actual", "true");
    expect(items[0]!).toHaveTextContent("Lienzo");
    expect(items[0]!).toHaveTextContent("Estado actual");
    expect(items[2]!).toHaveAttribute("data-disponible", "false");
    expect(items[2]!).toHaveTextContent("Ya no disponible (retención)");
    expect(items[2]!.querySelector("button")).toBeNull();
    // Un paso del complemento visual no se restaura desde aquí.
    expect(items[3]!).toHaveTextContent("se deshace con Ctrl+Z");
  });

  it("previsualizar muestra el estado con su etiqueta sin restaurar; Escape vuelve; Restaurar lo aplica", async () => {
    const { p } = montar();
    await screen.findByText("Editar pedidos");
    await fireEvent.click(screen.getByRole("button", { name: /Previsualizar el estado de las .*Editar pedidos/ }));
    const previa = await screen.findByRole("region", { name: "Previsualización del historial" });
    expect(previa).toHaveTextContent("Escape vuelve al estado actual");
    expect(p.historial.previsualizar).toHaveBeenCalledWith("paso:2:d1");
    expect(p.historial.restaurar).not.toHaveBeenCalled();
    await fireEvent.keyDown(previa, { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("region", { name: "Previsualización del historial" })).toBeNull());
    expect(p.historial.restaurar).not.toHaveBeenCalled();

    await fireEvent.click(screen.getByRole("button", { name: /Previsualizar el estado de las .*Editar pedidos/ }));
    await screen.findByRole("region", { name: "Previsualización del historial" });
    await fireEvent.click(screen.getByRole("button", { name: "Restaurar" }));
    await waitFor(() => expect(p.historial.restaurar).toHaveBeenCalledWith("paso:2:d1"));
    expect(await screen.findByText(/estado abandonado se conservó como versión recuperable/)).toBeInTheDocument();
  });

  it("un paso retirado por retención al previsualizar muestra el motivo", async () => {
    const { estado } = montar({ previsualizar: () => Promise.reject(new FalloDominio({ codigo: "DOC-SIN-HISTORIAL" })) });
    await screen.findByText("Editar pedidos");
    await fireEvent.click(screen.getByRole("button", { name: /Previsualizar el estado de las .*Editar pedidos/ }));
    expect(await screen.findByRole("alert")).toHaveTextContent("ya no está disponible por la retención");
    expect(estado.previa).toBeNull();
  });

  it("muestra las versiones recuperables que dejó una restauración", async () => {
    const p = puertosEdicion({ historial: { ...puertosEdicion().historial, entradas: () => Promise.resolve(entradas), puntos: () => Promise.resolve([{ id: "pt1", documentoId: "d1", clase: "manual" as const, creado: "2026-12-21T10:55:00Z", etiqueta: "previo-a-operacion", tamano: 4 }]) } });
    render(Proveedor, { props: { componente: PanelHistorial, props: { estado: new EstadoHistorial(p), documentoId: "d1", revision: 1 } } });
    const lista = await screen.findByTestId("historial-recuperables");
    expect(lista).toHaveTextContent("Estado previo a una operación o restauración");
  });

  it("lista los puntos manuales y las versiones de guardado y automáticas, no los borradores (RF-010)", async () => {
    const punto = (id: string, clase: "manual" | "automatico" | "borrador", etiqueta?: string) => ({ id, documentoId: "d1", clase, creado: "2026-12-21T10:55:00Z", tamano: 4, ...(etiqueta ? { etiqueta } : {}) });
    montar({ puntos: () => Promise.resolve([punto("a", "manual"), punto("b", "automatico", "guardado"), punto("c", "automatico"), punto("d", "borrador")]) });
    const lista = await screen.findByTestId("historial-recuperables");
    expect(lista.querySelectorAll("li")).toHaveLength(3);
    expect(lista).toHaveTextContent("Punto manual");
    expect(lista).toHaveTextContent("Versión guardada");
    expect(lista).toHaveTextContent("Versión automática");
  });

  it("«Crear punto manual» pide el punto y recarga la lista; un fallo se muestra", async () => {
    const puntos = vi.fn(() => Promise.resolve([] as never[]));
    const { p } = montar({ puntos });
    const boton = await screen.findByRole("button", { name: "Crear punto manual" });
    await waitFor(() => expect(puntos).toHaveBeenCalledTimes(1));
    await fireEvent.click(boton);
    await waitFor(() => expect(p.historial.crearPunto).toHaveBeenCalledWith("d1"));
    await waitFor(() => expect(puntos).toHaveBeenCalledTimes(2));
    expect(await screen.findByText("Punto manual creado")).toBeInTheDocument();
    vi.mocked(p.historial.crearPunto).mockRejectedValueOnce(new FalloDominio({ codigo: "HIS-NO-DISPONIBLE" }));
    await fireEvent.click(boton);
    expect(await screen.findByRole("alert")).toHaveAttribute("data-codigo", "HIS-NO-DISPONIBLE");
  });
});
