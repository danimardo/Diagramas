// RF-092 y RF-093: atributos de la raíz según preferencias y sistema.
import { describe, expect, it } from "vitest";
import { calcularAtributos } from "./apariencia";

const sistema = { tema: "claro", transparencia: true, movimientoReducido: false } as const;

describe("calcularAtributos", () => {
  it("Sistema sigue el tema de Windows", () => {
    expect(calcularAtributos({ apariencia: "sistema", efectos: "automatico" }, { ...sistema, tema: "oscuro" }).tema).toBe("dark");
    expect(calcularAtributos({ apariencia: "sistema", efectos: "automatico" }, sistema).tema).toBe("light");
  });
  it("Claro y Oscuro fijan el tema aunque Windows cambie", () => {
    expect(calcularAtributos({ apariencia: "claro", efectos: "automatico" }, { ...sistema, tema: "oscuro" }).tema).toBe("light");
    expect(calcularAtributos({ apariencia: "oscuro", efectos: "automatico" }, sistema).tema).toBe("dark");
  });
  it("Automático con transparencia deja el vidrio", () => {
    expect(calcularAtributos({ apariencia: "sistema", efectos: "automatico" }, sistema)).toMatchObject({ efectos: null, movimiento: null });
  });
  it("Automático sin transparencia de Windows pasa a opaco (UI-TEST-002)", () => {
    expect(calcularAtributos({ apariencia: "sistema", efectos: "automatico" }, { ...sistema, transparencia: false }).efectos).toBe("lite");
  });
  it("Automático con animaciones desactivadas en Windows quita el movimiento", () => {
    expect(calcularAtributos({ apariencia: "sistema", efectos: "automatico" }, { ...sistema, movimientoReducido: true }).movimiento).toBe("off");
  });
  it("Reducidos y Sin efectos ignoran a Windows", () => {
    expect(calcularAtributos({ apariencia: "sistema", efectos: "reducidos" }, sistema)).toMatchObject({ efectos: "lite", movimiento: "off" });
    expect(calcularAtributos({ apariencia: "sistema", efectos: "sin-efectos" }, sistema)).toMatchObject({ efectos: "off", movimiento: "off" });
  });
});
