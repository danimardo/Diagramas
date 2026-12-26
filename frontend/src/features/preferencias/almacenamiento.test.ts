// 002 T086 · Preferencias › Almacenamiento (RF-088).
import { fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import type { AlmacenamientoDTO, LimitesHistorialDTO } from "../../shared/contratos-espacio";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import { FalloDominio } from "../../shared/puertos";
import ArnesAlmacenamiento from "./ArnesAlmacenamiento.svelte";
import PreferenciasPrueba from "./PreferenciasPrueba.svelte";
import { tamanoLegible } from "./tamano";

const t = CATALOGOS.es;
afterEach(() => document.body.replaceChildren());

const datos: AlmacenamientoDTO = {
  bytes: 3072,
  proyectos: [
    { id: "p1", nombre: "Ventas", bytes: 2048, tipos: [{ tipo: "manual", bytes: 1024 }, { tipo: "automatico", bytes: 1024 }] },
    { id: "", nombre: "", bytes: 1024, tipos: [{ tipo: "borrador", bytes: 1024 }] },
  ],
  limites: { dias: 90, versiones: 100, megabytes: 1024 },
};

function montar() {
  const almacenamiento = {
    consultar: vi.fn(async () => datos),
    previsualizarLiberacion: vi.fn(async () => ({ puntos: 2, bytes: 1024 })),
    liberar: vi.fn(async () => ({ puntos: 2, bytes: 1024 })),
    previsualizarLimites: vi.fn(async (l: LimitesHistorialDTO) => ({ puntos: l.dias < 90 ? 5 : 0, bytes: 2048 })),
    guardarLimites: vi.fn(async (l: LimitesHistorialDTO) => ({ ...datos, limites: l })),
    caches: vi.fn(async () => ({ dibujos: 3, indices: 2 })),
    limpiarCaches: vi.fn(async () => ({ dibujos: 3, indices: 2 })),
  };
  render(Proveedor, { props: { componente: ArnesAlmacenamiento, props: { puertos: { almacenamiento } } } });
  return almacenamiento;
}
const boton = (name: string) => screen.getByRole("button", { name });

describe("Almacenamiento", () => {
  it("escribe los tamaños en la unidad que mejor se lee", () => {
    expect(tamanoLegible(512, "en")).toContain("512");
    expect(tamanoLegible(1536 * 1024, "en")).toMatch(/1\.5\sMB/);
  });

  it("muestra el consumo por proyecto y tipo y libera solo tras la vista previa", async () => {
    const p = montar();
    const ventas = await screen.findByRole("checkbox", { name: /^Ventas/ });
    expect(screen.getByRole("checkbox", { name: new RegExp(t["alm.sinProyecto"]) })).toBeTruthy();
    expect(screen.getByText(t["alm.tipo.manual"])).toBeTruthy();
    expect((boton(t["alm.liberar.previa"]) as HTMLButtonElement).disabled).toBe(true);
    await fireEvent.click(ventas);
    await fireEvent.click(boton(t["alm.liberar.previa"]));
    await waitFor(() => expect(p.previsualizarLiberacion).toHaveBeenCalledWith(["p1"]));
    expect(p.liberar).not.toHaveBeenCalled();
    await fireEvent.click(await screen.findByRole("button", { name: t["alm.liberar.confirmar"] }));
    await waitFor(() => expect(p.liberar).toHaveBeenCalledWith(["p1"]));
    expect(await screen.findByText(/Se quitaron 2 puntos automáticos/)).toBeTruthy();
  });

  it("guarda los límites sin preguntar si no borran nada y pide confirmación si borran", async () => {
    const p = montar();
    const dias = (await screen.findByLabelText(t["alm.limites.dias"])) as HTMLInputElement;
    await waitFor(() => expect(dias.value).toBe("90"));
    await fireEvent.click(boton(t["alm.limites.guardar"]));
    await waitFor(() => expect(p.guardarLimites).toHaveBeenCalledTimes(1));
    await screen.findByText(t["alm.limites.guardados"]);
    await fireEvent.input(dias, { target: { value: "30" } });
    await fireEvent.click(boton(t["alm.limites.guardar"]));
    expect(await screen.findByRole("alert")).toBeTruthy();
    expect(p.guardarLimites).toHaveBeenCalledTimes(1);
    await fireEvent.click(boton(t["alm.limites.aplicar"]));
    await waitFor(() => expect(p.guardarLimites).toHaveBeenLastCalledWith({ dias: 30, versiones: 100, megabytes: 1024 }));
  });

  it("dice qué cachés hay en memoria, las vacía y vuelve a consultar", async () => {
    const p = montar();
    expect(await screen.findByText(/Dibujos en memoria: 3/)).toBeTruthy();
    expect(screen.getByText(/Documentos indexados para la búsqueda: 2/)).toBeTruthy();
    expect(screen.getByText(t["alm.caches.sinDisco"])).toBeTruthy();
    p.caches.mockResolvedValue({ dibujos: 0, indices: 0 });
    await fireEvent.click(boton(t["alm.caches.vaciar"]));
    await waitFor(() => expect(p.limpiarCaches).toHaveBeenCalledTimes(1));
    expect(await screen.findByText(/Se vaciaron 3 dibujos y 2 índices/)).toBeTruthy();
    await waitFor(() => expect((boton(t["alm.caches.vaciar"]) as HTMLButtonElement).disabled).toBe(true));
  });

  it("explica un límite fuera de su intervalo", async () => {
    const p = montar();
    p.previsualizarLimites.mockRejectedValueOnce(new FalloDominio({ codigo: "HIS-LIMITE-NO-VALIDO", parametros: { campo: "dias", minimo: "1", maximo: "3650" } }));
    await screen.findByLabelText(t["alm.limites.dias"]);
    await waitFor(() => expect((boton(t["alm.limites.guardar"]) as HTMLButtonElement).disabled).toBe(false));
    await fireEvent.click(boton(t["alm.limites.guardar"]));
    expect((await screen.findByRole("alert")).textContent).toContain("entre 1 y 3650");
  });
});

describe("aviso de límite", () => {
  it("abre Preferencias en Almacenamiento cuando se pide esa categoría", async () => {
    const estado = { preferencias: {}, errores: {}, ilegibles: false, cambiar: vi.fn() };
    render(PreferenciasPrueba, { estado: estado as never, irA: "almacenamiento" });
    expect(await screen.findByRole("heading", { level: 2, name: t["pref.cat.almacenamiento"] })).toBeTruthy();
  });
});
