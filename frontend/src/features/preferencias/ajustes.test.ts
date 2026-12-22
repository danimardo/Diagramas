// 002 T041 (RF-002, RF-004, PAR-026, UI-DEC-004): la sección «Guardado y
// recuperación» de Preferencias y su control del guardado automático.
import { describe, expect, it } from "vitest";
import { fireEvent, render, screen } from "@testing-library/svelte";
import { vi } from "vitest";
import { AJUSTES, CATEGORIAS, buscar } from "./ajustes";
import { CATALOGOS, crearTraductor } from "../../shared/i18n/index.svelte";
import PreferenciasPrueba from "./PreferenciasPrueba.svelte";
import type { Preferencias } from "../../shared/contratos";

const t = crearTraductor("es").t;

describe("ajustes de guardado", () => {
  it("la categoría Guardado y recuperación existe y contiene el interruptor y el intervalo", () => {
    expect(CATEGORIAS.map((c) => c.id)).toContain("guardado");
    expect(t(CATEGORIAS.find((c) => c.id === "guardado")!.texto)).toBe("Guardado y recuperación");
    expect(AJUSTES.filter((a) => a.categoria === "guardado").map((a) => a.clave)).toEqual(["autoguardado", "intervaloGuardado"]);
  });

  it("ofrece 5, 10, 30, 60 y 120 s de intervalo", () => {
    const a = AJUSTES.find((x) => x.clave === "intervaloGuardado")!;
    expect(a.opciones.map((o) => o.valor)).toEqual(["5", "10", "30", "60", "120"]);
  });

  it("buscar «intervalo» encuentra el ajuste (UI-TEST-005)", () => {
    expect(buscar("intervalo", t).map((a) => a.clave)).toEqual(["intervaloGuardado"]);
  });

  it("los cuatro catálogos traducen cada texto del ajuste", () => {
    const claves = AJUSTES.filter((a) => a.categoria === "guardado").flatMap((a) => [a.etiqueta, a.ayuda, ...a.opciones.map((o) => o.texto)]);
    for (const catalogo of Object.values(CATALOGOS)) for (const c of claves) expect(catalogo[c]).toBeTruthy();
  });
});

describe("sección Guardado y recuperación", () => {
  const iniciales: Preferencias = {
    idioma: "sistema", apariencia: "sistema", efectos: "automatico", autoguardado: "desactivado", intervaloGuardado: "30", recalculoModo: "predeterminado", recalculoUmbral: "10",
  };

  function montar(cambiar = vi.fn(async () => {}), preferencias = iniciales, errores = {}) {
    const estado = { preferencias, errores, ilegibles: false, cambiar } as never;
    render(PreferenciasPrueba, { estado });
    return cambiar;
  }

  it("el interruptor está desactivado por omisión y el intervalo muestra 30 s", async () => {
    montar();
    await fireEvent.click(screen.getByRole("button", { name: "Guardado y recuperación" }));
    expect((screen.getByRole("switch", { name: "Guardado automático" }) as HTMLInputElement).checked).toBe(false);
    expect((screen.getByLabelText("Intervalo de guardado") as HTMLSelectElement).value).toBe("30");
  });

  it("activar el interruptor y elegir un intervalo piden el cambio con los valores de Go", async () => {
    const cambiar = montar();
    await fireEvent.click(screen.getByRole("button", { name: "Guardado y recuperación" }));
    await fireEvent.click(screen.getByRole("switch", { name: "Guardado automático" }));
    expect(cambiar).toHaveBeenCalledWith("autoguardado", "activado");
    await fireEvent.change(screen.getByLabelText("Intervalo de guardado"), { target: { value: "10" } });
    expect(cambiar).toHaveBeenCalledWith("intervaloGuardado", "10");
  });

  it("un valor rechazado se explica junto al control", async () => {
    montar(vi.fn(async () => {}), iniciales, { intervaloGuardado: "PRF-VALOR-NO-ADMITIDO" });
    await fireEvent.click(screen.getByRole("button", { name: "Guardado y recuperación" }));
    expect(screen.getByRole("alert").textContent).toContain("no está admitido");
  });
});

// RF-018a: ajuste general de recálculo de las migraciones.
describe("sección Rendimiento", () => {
  const iniciales: Preferencias = {
    idioma: "sistema", apariencia: "sistema", efectos: "automatico", autoguardado: "desactivado", intervaloGuardado: "30",
    recalculoModo: "predeterminado", recalculoUmbral: "10",
  };

  it("la categoría Rendimiento contiene el modo y el umbral de aviso", () => {
    expect(CATEGORIAS.map((c) => c.id)).toContain("rendimiento");
    expect(t(CATEGORIAS.find((c) => c.id === "rendimiento")!.texto)).toBe("Rendimiento");
    expect(AJUSTES.filter((a) => a.categoria === "rendimiento").map((a) => a.clave)).toEqual(["recalculoModo", "recalculoUmbral"]);
  });

  it("ofrece los modos predeterminado, automático y manual y los umbrales 3, 5, 10, 15, 30 y 60 s", () => {
    expect(AJUSTES.find((x) => x.clave === "recalculoModo")!.opciones.map((o) => o.valor)).toEqual(["predeterminado", "automatico", "manual"]);
    expect(AJUSTES.find((x) => x.clave === "recalculoUmbral")!.opciones.map((o) => o.valor)).toEqual(["3", "5", "10", "15", "30", "60"]);
  });

  it("buscar «recálculo» encuentra los dos ajustes", () => {
    expect(buscar("recalculo", t).map((a) => a.clave)).toEqual(["recalculoModo", "recalculoUmbral"]);
  });

  it("los cuatro catálogos traducen cada texto del ajuste", () => {
    const claves = AJUSTES.filter((a) => a.categoria === "rendimiento").flatMap((a) => [a.etiqueta, a.ayuda, ...a.opciones.map((o) => o.texto)]);
    claves.push(CATEGORIAS.find((c) => c.id === "rendimiento")!.texto);
    for (const catalogo of Object.values(CATALOGOS)) for (const c of claves) expect(catalogo[c]).toBeTruthy();
  });

  it("elegir el modo y el umbral piden el cambio con los valores de Go", async () => {
    const cambiar = vi.fn(async () => {});
    render(PreferenciasPrueba, { estado: { preferencias: iniciales, errores: {}, ilegibles: false, cambiar } as never });
    await fireEvent.click(screen.getByRole("button", { name: "Rendimiento" }));
    await fireEvent.click(screen.getByRole("radio", { name: "Manual" }));
    expect(cambiar).toHaveBeenCalledWith("recalculoModo", "manual");
    await fireEvent.change(screen.getByLabelText("Avisar si el recálculo tarda más de"), { target: { value: "30" } });
    expect(cambiar).toHaveBeenCalledWith("recalculoUmbral", "30");
  });
});
