// T033 · VAL-001: Zod aplica los mismos casos que Go (tests/validation/casos-001.json).
import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { aErrorDominio, estadoAplicacionDTO, preferenciasDTO, validarCambio } from "./contratos";

interface Caso {
  nombre: string;
  clave?: string;
  valor?: string;
  repetirClave?: number;
  repetirValor?: number;
  codigo: string;
}

const archivo = JSON.parse(
  readFileSync(join(import.meta.dirname, "..", "..", "..", "tests", "validation", "casos-001.json"), "utf8"),
) as { cambioPreferencia: Caso[] };

describe("casos compartidos de CambioPreferencia", () => {
  it.each(archivo.cambioPreferencia.map((c) => [c.nombre, c] as const))("%s", (_n, c) => {
    const clave = c.repetirClave ? "a".repeat(c.repetirClave) : (c.clave ?? "");
    const valor = c.repetirValor ? "a".repeat(c.repetirValor) : (c.valor ?? "");
    expect(validarCambio({ clave, valor })).toBe(c.codigo === "" ? null : c.codigo);
  });
});

describe("respuestas de Go", () => {
  it("acepta unas preferencias completas y rechaza campos de más", () => {
    expect(preferenciasDTO.safeParse({ idioma: "es", apariencia: "sistema", efectos: "automatico", autoguardado: "desactivado", intervaloGuardado: "30", recalculoModo: "predeterminado", recalculoUmbral: "10", inicio: "restaurar", cierre: "preguntar", notificarAlta: "activado", notificarMedia: "activado", notificarBaja: "activado", notificarInformativa: "desactivado", complementoVisual: "local", }).success).toBe(true);
    expect(preferenciasDTO.safeParse({ idioma: "es", apariencia: "sistema", efectos: "automatico", autoguardado: "desactivado", intervaloGuardado: "30", x: 1 }).success).toBe(false);
  });

  it("T041: acepta el guardado automático y su intervalo y rechaza lo que Go no admite", () => {
    const base = { idioma: "es", apariencia: "sistema", efectos: "automatico", autoguardado: "activado", intervaloGuardado: "120", recalculoModo: "manual", recalculoUmbral: "60", inicio: "bienvenida", cierre: "silencioso", notificarAlta: "activado", notificarMedia: "activado", notificarBaja: "activado", notificarInformativa: "desactivado", complementoVisual: "local" };
    expect(preferenciasDTO.safeParse(base).success).toBe(true);
    expect(preferenciasDTO.safeParse({ ...base, intervaloGuardado: "15" }).success).toBe(false);
    expect(preferenciasDTO.safeParse({ ...base, autoguardado: "si" }).success).toBe(false);
    const { autoguardado: _a, ...sin } = base;
    expect(preferenciasDTO.safeParse(sin).success).toBe(false);
  });

  it("T041: validarCambio aplica el rango de RF-004 como Go", () => {
    for (const v of ["5", "10", "30", "60", "120"]) expect(validarCambio({ clave: "intervaloGuardado", valor: v })).toBeNull();
    for (const v of ["0", "4", "15", "121", "-30", "30s", ""]) {
      expect(validarCambio({ clave: "intervaloGuardado", valor: v })).toBe("PRF-VALOR-NO-ADMITIDO");
    }
    expect(validarCambio({ clave: "autoguardado", valor: "activado" })).toBeNull();
    expect(validarCambio({ clave: "autoguardado", valor: "si" })).toBe("PRF-VALOR-NO-ADMITIDO");
  });

  it("rechaza un estado con un tema desconocido", () => {
    const base = {
      version: "0.1.0",
      depuracion: true,
      idiomaSistema: "es",
      temaSistema: "claro",
      transparencia: true,
      movimientoReducido: false,
      preferenciasIlegibles: false,
    };
    expect(estadoAplicacionDTO.safeParse(base).success).toBe(true);
    expect(estadoAplicacionDTO.safeParse({ ...base, temaSistema: "rosa" }).success).toBe(false);
  });

  it("traduce el error de una llamada a un código estable", () => {
    expect(aErrorDominio({ cause: { codigo: "PRF-SOLO-LECTURA" } }).codigo).toBe("PRF-SOLO-LECTURA");
    expect(aErrorDominio({ cause: { codigo: "PRF-VALOR-NO-ADMITIDO", parametros: { clave: "idioma" } } }).parametros).toEqual({
      clave: "idioma",
    });
    expect(aErrorDominio(new Error("red caída")).codigo).toBe("APP-ERROR-DESCONOCIDO");
  });
});
