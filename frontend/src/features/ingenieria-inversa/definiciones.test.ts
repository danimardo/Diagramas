// 014 T026 y T027 · RF-058 (retirar definiciones con confirmación) y
// RF-059h (recordatorios por importancia) con puertos simulados.
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import { FalloDominio } from "../../shared/puertos";
import CentroAvisos from "../avisos/CentroAvisos.svelte";
import DefinicionesConservadas from "./DefinicionesConservadas.svelte";
import { crearDobles } from "./dobles";

const t = CATALOGOS.es;
afterEach(() => document.body.replaceChildren());
const montar = (componente: unknown, props: Record<string, unknown>) => render(Proveedor, { props: { componente, props } as never });
const conservadas = t["ing.def.conservadas"].replace("{n}", "3");

describe("Definiciones conservadas (RF-058, UI-DEC-024)", () => {
  it("pide confirmación; cancelar no retira y confirmar retira", async () => {
    const d = crearDobles();
    d.definiciones = 3;
    montar(DefinicionesConservadas, { puertos: d.puertos, documentoId: "doc-1" });
    expect(await screen.findByText(conservadas)).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: t["ing.def.retirar"] }));
    let dialogo = screen.getByRole("dialog");
    expect(within(dialogo).getByText(t["ing.def.confirmar.texto"])).toBeTruthy();
    await fireEvent.click(within(dialogo).getAllByRole("button", { name: t["comun.cancelar"] }).at(-1)!);
    expect(d.retiradas).toEqual([]);
    await fireEvent.click(screen.getByRole("button", { name: t["ing.def.retirar"] }));
    dialogo = screen.getByRole("dialog");
    await fireEvent.click(within(dialogo).getByRole("button", { name: t["ing.def.confirmar"] }));
    await waitFor(() => expect(d.retiradas).toEqual(["doc-1"]));
    expect(await screen.findByText(t["ing.def.retiradas"])).toBeTruthy();
    expect(screen.queryByRole("button", { name: t["ing.def.retirar"] })).toBeNull();
  });

  it("un rechazo se explica y las definiciones siguen disponibles para reintentar", async () => {
    const d = crearDobles();
    d.definiciones = 3;
    d.puertos.inversa.retirarDefiniciones = async () => {
      throw new FalloDominio({ codigo: "RI-SOLO-LECTURA" } as never);
    };
    montar(DefinicionesConservadas, { puertos: d.puertos, documentoId: "doc-1" });
    await fireEvent.click(await screen.findByRole("button", { name: t["ing.def.retirar"] }));
    await fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: t["ing.def.confirmar"] }));
    expect((await screen.findByRole("alert")).textContent).toContain("RI-SOLO-LECTURA");
    expect(screen.getByRole("button", { name: t["ing.def.retirar"] })).toBeTruthy();
  });

  it("sin definiciones o sin importación no muestra nada", async () => {
    const d = crearDobles();
    montar(DefinicionesConservadas, { puertos: d.puertos, documentoId: "doc-1" });
    d.puertos.inversa.definiciones = async () => {
      throw new FalloDominio({ codigo: "RI-SIN-IMPORTACION" } as never);
    };
    montar(DefinicionesConservadas, { puertos: d.puertos, documentoId: "doc-2" });
    await Promise.resolve();
    expect(screen.queryByRole("button")).toBeNull();
    expect(screen.queryByRole("alert")).toBeNull();
  });
});

describe("Recordatorios (RF-059h)", () => {
  it("se configuran por importancia y empiezan desactivados", async () => {
    const d = crearDobles();
    montar(CentroAvisos, { puertos: d.puertos, proyectoId: "p1", onVerComparacion: () => {} });
    await fireEvent.click(screen.getByRole("tab", { name: t["av.pestana.reglas"] }));
    const alta = (await screen.findByLabelText(t["av.importancia.alta"], { selector: "input" })) as HTMLInputElement;
    expect(alta.value).toBe("0");
    await fireEvent.change(alta, { target: { value: "24" } });
    await waitFor(() => expect(d.recordatorios).toEqual([{ importancia: "alta", horas: 24 }]));
  });

  it("los cuatro catálogos traducen los textos nuevos", () => {
    const claves = Object.keys(t).filter((c) => c.startsWith("ing.def.") || c.startsWith("av.recordatorio") || c.startsWith("pref.notificar") || c === "pref.cat.notificaciones");
    expect(claves.length).toBeGreaterThan(10);
    for (const catalogo of Object.values(CATALOGOS)) for (const c of claves) expect((catalogo as Record<string, string>)[c]).toBeTruthy();
  });
});
