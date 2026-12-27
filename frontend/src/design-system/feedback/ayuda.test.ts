// RF-153 y RF-154 · Tooltip y Toggletip del sistema de diseño.
import { fireEvent, render, screen } from "@testing-library/svelte";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import EscenarioAyuda from "../../aislado/EscenarioAyuda.svelte";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

const boton = (nombre: string) => screen.getByRole("button", { name: nombre });
const globoDe = (b: HTMLElement) => document.getElementById(b.getAttribute("aria-describedby")!)!;
const abierto = (g: HTMLElement) => g.dataset["abierto"] !== undefined;
const conTeclado = async (b: HTMLElement) => {
  await fireEvent.keyDown(window, { key: "Tab" });
  b.focus();
};

describe("RF-153 · Tooltip", () => {
  it("se asocia al control y dice nombre, atajo y frase", () => {
    render(EscenarioAyuda);
    const g = globoDe(boton("Ajustar"));
    expect(g).toHaveAttribute("role", "tooltip");
    expect(g).toHaveTextContent("Ajustar");
    expect(g).toHaveTextContent("Ctrl+0");
    expect(g).toHaveTextContent("Muestra todo el diagrama");
    expect(abierto(g)).toBe(false);
  });

  it("con el puntero aparece tras un retardo, se alcanza y se cierra al salir", async () => {
    render(EscenarioAyuda);
    const b = boton("Ajustar");
    const g = globoDe(b);
    await fireEvent.pointerOver(b);
    await vi.advanceTimersByTimeAsync(200);
    expect(abierto(g)).toBe(false);
    await vi.advanceTimersByTimeAsync(400);
    expect(abierto(g)).toBe(true);
    // Pasar al globo cancela el cierre.
    await fireEvent.pointerLeave(b.parentElement!);
    await fireEvent.pointerOver(g);
    await vi.advanceTimersByTimeAsync(500);
    expect(abierto(g)).toBe(true);
    await fireEvent.pointerLeave(b.parentElement!);
    await vi.advanceTimersByTimeAsync(500);
    expect(abierto(g)).toBe(false);
  });

  it("con el teclado aparece al momento, Escape lo cierra sin propagarse y un foco puesto por código no lo abre", async () => {
    render(EscenarioAyuda);
    const b = boton("Ajustar");
    const fuera = vi.fn();
    window.addEventListener("keydown", fuera);
    await conTeclado(b);
    await vi.advanceTimersByTimeAsync(0);
    expect(abierto(globoDe(b))).toBe(true);
    fuera.mockClear();
    await fireEvent.keyDown(b, { key: "Escape" });
    expect(abierto(globoDe(b))).toBe(false);
    expect(fuera).not.toHaveBeenCalled();
    window.removeEventListener("keydown", fuera);
    b.blur();
    await fireEvent.keyDown(window, { key: "e", ctrlKey: true });
    b.focus();
    await vi.advanceTimersByTimeAsync(600);
    expect(abierto(globoDe(b))).toBe(false);
  });

  it("un botón apagado se puede enfocar, dice el motivo y no actúa", async () => {
    render(EscenarioAyuda);
    const b = boton("Borrar");
    expect(b).toHaveAttribute("aria-disabled", "true");
    expect(b).not.toBeDisabled();
    expect(b).not.toHaveAttribute("title");
    expect(globoDe(b)).toHaveTextContent("Solo lectura");
    await fireEvent.click(b);
    expect(screen.getByTestId("pulsaciones")).toHaveTextContent("0");
    await fireEvent.click(boton("Ajustar"));
    expect(screen.getByTestId("pulsaciones")).toHaveTextContent("1");
  });
});

describe("RF-154 · Toggletip", () => {
  it("abre al pulsar, se anuncia, Escape cierra sin perder el foco y pulsar fuera cierra", async () => {
    render(EscenarioAyuda);
    const b = boton("Ayuda sobre las relaciones sugeridas");
    expect(b).toHaveAttribute("aria-expanded", "false");
    const region = document.getElementById(b.getAttribute("aria-controls")!)!;
    // Región viva sin rol: con uno por interrogación, las pantallas se llenaban de «status».
    expect(region).toHaveAttribute("aria-live", "polite");
    expect(region).toHaveTextContent("");
    b.focus();
    await fireEvent.click(b);
    expect(b).toHaveAttribute("aria-expanded", "true");
    expect(region).toHaveTextContent("se dibujan con puntos");
    await fireEvent.keyDown(b, { key: "Escape" });
    expect(b).toHaveAttribute("aria-expanded", "false");
    expect(document.activeElement).toBe(b);
    await fireEvent.click(b);
    await fireEvent.pointerDown(document.body);
    expect(b).toHaveAttribute("aria-expanded", "false");
  });
});

describe("RF-153 · el globo no tapa un menú abierto", () => {
  it("con un menú abierto en otro sitio no aparece", async () => {
    render(EscenarioAyuda);
    const menu = document.body.appendChild(document.createElement("div"));
    menu.setAttribute("role", "menu");
    menu.dataset["abierto"] = "";
    const b = boton("Ajustar");
    await fireEvent.pointerOver(b);
    await vi.advanceTimersByTimeAsync(1000);
    expect(abierto(globoDe(b))).toBe(false);
    menu.remove();
  });
});
