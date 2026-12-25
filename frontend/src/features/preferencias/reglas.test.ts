// 004 T062 · RF-050 y UI-DEC-004: activar y desactivar reglas en Preferencias › Editor.
import { fireEvent, render, screen } from "@testing-library/svelte";
import { describe, expect, it, vi } from "vitest";
import PreferenciasPrueba from "./PreferenciasPrueba.svelte";
import { EstadoReglas } from "../editor/reglas.svelte";
import { CATALOGOS, type ClaveTexto } from "../../shared/i18n/index.svelte";
import type { PuertosEditor } from "../../shared/puertos-editor";
import { FalloDominio } from "../../shared/puertos";

// El ajuste del motor PlantUML (007) comparte la categoría y tiene sus propios puertos.
vi.mock("../conversion/SeccionPlantUML.svelte", () => ({ default: () => {} }));

const estado = {
  preferencias: {
    idioma: "sistema", apariencia: "sistema", efectos: "automatico", autoguardado: "desactivado", intervaloGuardado: "30",
    recalculoModo: "predeterminado", recalculoUmbral: "10", inicio: "restaurar", cierre: "preguntar", notificarAlta: "activado", notificarMedia: "activado", notificarBaja: "activado", notificarInformativa: "desactivado", complementoVisual: "local",
  },
  errores: {},
  ilegibles: false,
  cambiar: vi.fn(),
} as never;

const REGLAS: Record<string, string[]> = {
  dbml: ["DBML-RELACION-TIPOS", "DBML-TABLA-SIN-PK"],
  secuencias: ["SEQ-DESACTIVACION-SIN-ACTIVACION", "SEQ-FLECHA-NO-ADMITIDA", "SEQ-RETORNO-SIN-ACTIVACION"],
};

function puertos(activar = vi.fn(async (lenguaje: string, codigo: string, activa: boolean) => ({ lenguaje, codigo, activa, desactivable: true, gravedadPorDefecto: "advertencia" }))) {
  return {
    activar,
    p: {
      reglas: {
        listar: async (lenguaje: string) => (REGLAS[lenguaje] ?? []).map((codigo) => ({ lenguaje, codigo, activa: true, desactivable: true, gravedadPorDefecto: "advertencia" })),
        activar,
      },
    } as unknown as PuertosEditor,
  };
}

async function montar(p: PuertosEditor) {
  const reglas = new EstadoReglas(p);
  render(PreferenciasPrueba, { estado, reglas });
  await fireEvent.click(screen.getByRole("button", { name: "Editor" }));
  return reglas;
}

const SIN_PK = "DBML: tabla sin clave primaria";

describe("Preferencias › Editor, reglas de calidad", () => {
  it("lista las reglas de cada lenguaje y desactivar una se aplica", async () => {
    const { p, activar } = puertos();
    const reglas = await montar(p);
    const s = await screen.findByRole("switch", { name: SIN_PK });
    expect((s as HTMLInputElement).checked).toBe(true);
    expect(screen.getAllByRole("switch")).toHaveLength(5);
    await fireEvent.click(s);
    expect(activar).toHaveBeenCalledWith("dbml", "DBML-TABLA-SIN-PK", false);
    await vi.waitFor(() => expect(reglas.inactivas("dbml").has("DBML-TABLA-SIN-PK")).toBe(true));
  });

  it("un rechazo se explica y la regla sigue como estaba", async () => {
    const { p } = puertos(vi.fn(async () => {
      throw new FalloDominio({ codigo: "PRF-SOLO-LECTURA", parametros: {} });
    }));
    await montar(p);
    const s = (await screen.findByRole("switch", { name: SIN_PK })) as HTMLInputElement;
    await fireEvent.click(s);
    expect(await screen.findByRole("alert")).toBeTruthy();
    expect(s.checked).toBe(true);
  });

  it("la búsqueda encuentra una regla desde cualquier categoría", async () => {
    const { p } = puertos();
    render(PreferenciasPrueba, { estado, reglas: new EstadoReglas(p) });
    await fireEvent.input(screen.getByRole("searchbox"), { target: { value: "clave primaria" } });
    expect(await screen.findByRole("switch", { name: SIN_PK })).toBeTruthy();
    expect(screen.getAllByRole("switch")).toHaveLength(1);
  });

  it("los cuatro catálogos nombran cada regla", () => {
    for (const catalogo of Object.values(CATALOGOS))
      for (const codigo of Object.values(REGLAS).flat()) expect(catalogo[`regla.${codigo}` as ClaveTexto], codigo).toBeTruthy();
  });
});
