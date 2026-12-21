// 003 · Componentes de los estados de la escena (UI-TEST-020 a 023 en
// componente; los recorridos en navegador están en tests/aislado).
import { fireEvent, render, screen, within } from "@testing-library/svelte";

import { describe, expect, it, vi } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import type { EscenaDTO } from "../../shared/contratos-escena";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import Lienzo from "./Lienzo.svelte";
import PanelEscena, { LOTE_PROBLEMAS } from "./PanelEscena.svelte";
import type { VistaEscena } from "./escena.svelte";

const escena: EscenaDTO = {
  documentoId: "d", revision: 1, estado: "vigente", motor: { nombre: "p", version: "1" },
  elementos: [{ id: "tabla:a", tipo: "tabla", geometria: { x: 0, y: 0, ancho: 1, alto: 1 }, etiqueta: "usuarios" }],
  relaciones: [], limites: { x: 0, y: 0, ancho: 1, alto: 1 },
};
const base: VistaEscena = { escena: null, obsoleta: false, progreso: false, actividad: "inactiva", diagnosticos: [], primerError: null, demasiadoGrande: false, fallo: null };
const vista = (v: Partial<VistaEscena>): VistaEscena => ({ ...base, ...v });

function lienzo(v: Partial<VistaEscena>, extra: Record<string, unknown> = {}) {
  const onIrAlError = vi.fn();
  render(Proveedor, { props: { componente: Lienzo, props: { vista: vista(v), onIrAlError, ...extra } } });
  return { onIrAlError };
}

describe("Lienzo", () => {
  it("sin progreso no hay barra y con progreso la escena anterior sigue visible (UI-TEST-020)", () => {
    lienzo({ escena, progreso: true });
    expect(screen.getByRole("progressbar", { name: CATALOGOS.es["escena.progreso"] })).toBeInTheDocument();
    expect(screen.getByText("usuarios")).toBeVisible();
    expect(screen.getByRole("region", { name: /Escena anterior/ })).toHaveAttribute("tabindex", "0");
  });

  it("sin progreso ni escena no pinta barra", () => {
    lienzo({});
    expect(screen.queryByRole("progressbar")).toBeNull();
  });

  it("la etiqueta de obsoleta lleva texto e icono y pulsarla emite el primer error (UI-TEST-021)", async () => {
    const { onIrAlError } = lienzo({ escena, obsoleta: true, primerError: { desde: 3, hasta: 9 } });
    const etiqueta = screen.getByRole("button", { name: CATALOGOS.es["escena.obsoleta"] });
    expect(etiqueta.querySelector("svg")).not.toBeNull();
    expect(within(screen.getByRole("status")).getByRole("button")).toBe(etiqueta);
    await fireEvent.click(etiqueta);
    expect(onIrAlError).toHaveBeenCalledExactlyOnceWith({ desde: 3, hasta: 9 });
  });

  it("la banda de escena demasiado grande explica el tope y deja inactivo el modo de rendimiento (UI-TEST-023)", () => {
    lienzo({
      escena, demasiadoGrande: true,
      diagnosticos: [{ codigo: "REN-TOPE-SUPERADO", gravedad: "error", clase: "semantica", parametros: { maximo: "200 tablas" }, documentoId: "d" }],
    });
    expect(screen.getByText(/200 tablas/)).toBeVisible();
    expect(screen.getByText(CATALOGOS.es["escena.grande.fuente"])).toBeVisible();
    expect(screen.getByRole("button", { name: CATALOGOS.es["escena.grande.rendimiento"] })).toBeDisabled();
    expect(screen.getByText(CATALOGOS.es["escena.grande.noDisponible"])).toBeVisible();
  });

  it("con modo de rendimiento conectado el botón se activa", async () => {
    const onModoRendimiento = vi.fn();
    lienzo({ demasiadoGrande: true }, { onModoRendimiento });
    await fireEvent.click(screen.getByRole("button", { name: CATALOGOS.es["escena.grande.rendimiento"] }));
    expect(onModoRendimiento).toHaveBeenCalledOnce();
  });
});

describe("PanelEscena", () => {
  function panel(v: Partial<VistaEscena>) {
    const onCancelar = vi.fn();
    const onIrA = vi.fn();
    render(Proveedor, { props: { componente: PanelEscena, props: { vista: vista(v), documentoId: "d", lenguaje: "dbml", onCancelar, onIrA } } });
    return { onCancelar, onIrA };
  }

  it("muestra «Cancelado» en Actividad sin diálogo (UI-TEST-022)", () => {
    panel({ actividad: "cancelado", escena });
    expect(within(screen.getByRole("status")).getByText("Cancelado")).toBeVisible();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.queryByRole("alertdialog")).toBeNull();
  });

  it("en curso ofrece cancelar", async () => {
    const { onCancelar } = panel({ actividad: "en-curso" });
    await fireEvent.click(screen.getByRole("button", { name: CATALOGOS.es["escena.act.cancelar"] }));
    expect(onCancelar).toHaveBeenCalledOnce();
  });

  it("017 · con miles de problemas dibuja un lote y el resto se pide con un botón, sin perder ninguno", async () => {
    const muchos = Array.from({ length: 2500 }, (_, i) => ({ codigo: "DBML-RELACION-TIPOS", gravedad: "advertencia" as const, clase: "semantica" as const, rango: { desde: i, hasta: i + 1 }, documentoId: "d" }));
    panel({ diagnosticos: muchos });
    expect(screen.getAllByRole("listitem")).toHaveLength(LOTE_PROBLEMAS);
    const mas = screen.getByRole("button", { name: /Mostrar \d+ problemas más/ });
    expect(mas).toHaveTextContent(String(2500 - LOTE_PROBLEMAS));
    await fireEvent.click(mas);
    expect(screen.getAllByRole("listitem")).toHaveLength(2 * LOTE_PROBLEMAS);
  });

  it("017 · con pocos problemas no hay botón", () => {
    panel({ diagnosticos: [{ codigo: "REN-MOTOR-FALLO", gravedad: "error", clase: "semantica", documentoId: "d" }] });
    expect(screen.queryByRole("button", { name: /problemas más/ })).toBeNull();
  });

  it("lista el error del motor con su código estable y lleva al rango (UI-TEST-022)", async () => {
    const { onIrA } = panel({
      diagnosticos: [{ codigo: "REN-MOTOR-FALLO", gravedad: "error", clase: "semantica", rango: { desde: 1, hasta: 2 }, documentoId: "d" }],
    });
    const item = screen.getByRole("listitem");
    expect(within(item).getByText("REN-MOTOR-FALLO")).toBeVisible();
    expect(within(item).getByText(CATALOGOS.es["diag.REN-MOTOR-FALLO"])).toBeVisible();
    await fireEvent.click(within(item).getByRole("button"));
    expect(onIrA).toHaveBeenCalledExactlyOnceWith({ desde: 1, hasta: 2 });
  });

  it("un fallo de adaptador se lista como diagnóstico, no como error bloqueante", () => {
    panel({ actividad: "fallida", fallo: "REN-LENGUAJE-NO-ADMITIDO" });
    expect(screen.getByText("REN-LENGUAJE-NO-ADMITIDO")).toBeVisible();
    expect(screen.getByText(/«dbml»/)).toBeVisible();
    expect(screen.queryByRole("alertdialog")).toBeNull();
  });

  it("sin problemas lo dice", () => {
    panel({});
    expect(screen.getByText(CATALOGOS.es["escena.problemas.vacio"])).toBeVisible();
  });
});
