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
    idioma: "sistema", apariencia: "sistema", efectos: "automatico", autoguardado: "desactivado", intervaloGuardado: "30",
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
