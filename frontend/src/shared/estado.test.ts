// Estado de preferencias en la interfaz (contracts/servicios.md): el cambio se
// aplica al momento, un error conserva el valor anterior y solo cuenta la
// respuesta de la última petición.
import { describe, expect, it, vi } from "vitest";
import { crearEstado } from "./estado.svelte";
import { FalloDominio, type Puertos } from "./puertos";
import type { Preferencias } from "./contratos";

const iniciales: Preferencias = { idioma: "sistema", apariencia: "sistema", efectos: "automatico", autoguardado: "desactivado", intervaloGuardado: "30", recalculoModo: "predeterminado", recalculoUmbral: "10", inicio: "restaurar", cierre: "preguntar", notificarAlta: "activado", notificarMedia: "activado", notificarBaja: "activado", notificarInformativa: "desactivado", complementoVisual: "local", };
const estadoApp = {
  version: "0.1.0",
  depuracion: true,
  idiomaSistema: "pt" as const,
  temaSistema: "claro" as const,
  transparencia: true,
  movimientoReducido: false,
  preferenciasIlegibles: false,
};

function puertos(over: Partial<Puertos["preferencias"]> = {}, app = estadoApp): Puertos {
  return {
    aplicacion: { estado: vi.fn(async () => app) },
    preferencias: {
      obtener: vi.fn(async () => iniciales),
      actualizar: vi.fn(async (c) => ({ ...iniciales, [c.clave]: c.valor }) as Preferencias),
      restablecer: vi.fn(async () => iniciales),
      ...over,
    },
    registro: { registrar: vi.fn(async () => {}) },
    sistema: { alCambiarApariencia: () => () => {}, alCambiarRegistro: () => () => {} },
  };
}

describe("estado de preferencias", () => {
  it("carga el estado y resuelve el idioma del sistema", async () => {
    const e = crearEstado(puertos());
    await e.cargar();
    expect(e.idioma).toBe("pt");
    expect(e.depuracion).toBe(true);
  });

  it("aplica un cambio válido", async () => {
    const e = crearEstado(puertos());
    await e.cargar();
    await e.cambiar("idioma", "fr");
    expect(e.preferencias.idioma).toBe("fr");
    expect(e.idioma).toBe("fr");
    expect(e.errores.idioma).toBeUndefined();
  });

  it("un valor no admitido no llega a Go y conserva el anterior", async () => {
    const p = puertos();
    const e = crearEstado(p);
    await e.cargar();
    await e.cambiar("apariencia", "azul");
    expect(p.preferencias.actualizar).not.toHaveBeenCalled();
    expect(e.preferencias.apariencia).toBe("sistema");
    expect(e.errores.apariencia).toBe("PRF-VALOR-NO-ADMITIDO");
  });

  it("un rechazo de Go conserva el valor anterior y guarda el código", async () => {
    const e = crearEstado(
      puertos({
        actualizar: vi.fn(async () => {
          throw new FalloDominio({ codigo: "PRF-ALMACEN-NO-DISPONIBLE" });
        }),
      }),
    );
    await e.cargar();
    await e.cambiar("efectos", "reducidos");
    expect(e.preferencias.efectos).toBe("automatico");
    expect(e.errores.efectos).toBe("PRF-ALMACEN-NO-DISPONIBLE");
  });

  it("descarta la respuesta de una petición anterior que llega tarde", async () => {
    let soltarPrimera: (p: Preferencias) => void = () => {};
    const actualizar = vi
      .fn()
      .mockImplementationOnce(() => new Promise<Preferencias>((r) => (soltarPrimera = r)))
      .mockImplementationOnce(async () => ({ ...iniciales, apariencia: "oscuro" }));
    const e = crearEstado(puertos({ actualizar }));
    await e.cargar();
    const primera = e.cambiar("apariencia", "claro");
    await e.cambiar("apariencia", "oscuro");
    soltarPrimera({ ...iniciales, apariencia: "claro" });
    await primera;
    expect(e.preferencias.apariencia).toBe("oscuro");
  });

  it("con preferencias ilegibles queda en solo lectura hasta restablecer", async () => {
    const p = puertos({}, { ...estadoApp, preferenciasIlegibles: true });
    const e = crearEstado(p);
    await e.cargar();
    expect(e.ilegibles).toBe(true);
    (p.aplicacion.estado as ReturnType<typeof vi.fn>).mockResolvedValue(estadoApp);
    await e.restablecer();
    expect(p.preferencias.restablecer).toHaveBeenCalled();
    expect(e.ilegibles).toBe(false);
  });

  it("al cambiar el tema de Windows vuelve a pedir el estado", async () => {
    const p = puertos();
    const e = crearEstado(p);
    await e.cargar();
    (p.aplicacion.estado as ReturnType<typeof vi.fn>).mockResolvedValue({ ...estadoApp, temaSistema: "oscuro" });
    await e.refrescarSistema();
    expect(e.atributos.tema).toBe("dark");
  });
});
