// 002 · Diálogo de acceso (UI-SCR-012, RF-022) y reparación de UI-TEST-009:
// la respuesta tardía de la consulta de permisos no debe pisar lo que la
// persona marcó ni permitir aplicar un estado que aún no se ha leído
// (aplicar con todo desmarcado revoca la confianza del proyecto).
import { fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import ArnesAcceso from "./ArnesAcceso.svelte";
import type { Espacio } from "./espacio.svelte";
import type { AccesoDTO, ProyectoDTO } from "../../shared/contratos-espacio";
import type { PuertosEspacio } from "../../shared/puertos-espacio";

const proyecto: ProyectoDTO = {
  id: "p1",
  nombre: "Normal",
  paquete: false,
  soloLectura: false,
  ajeno: true,
  copia: false,
  documentos: [],
};

function diferido<T>() {
  let resolver!: (v: T) => void;
  let rechazar!: (e: unknown) => void;
  const promesa = new Promise<T>((res, rej) => {
    resolver = res;
    rechazar = rej;
  });
  return { promesa, resolver, rechazar };
}

function montar(acceso: () => Promise<AccesoDTO>) {
  const conceder = vi.fn(async () => {});
  const puertos = { proyectos: { acceso: vi.fn(acceso) } } as unknown as PuertosEspacio;
  const espacio = { conceder } as unknown as Espacio;
  const r = render(ArnesAcceso, { props: { puertos, proyecto, espacio } });
  return { conceder, acceso: puertos.proyectos.acceso, rerender: r.rerender };
}

const aplicar = () => screen.getByRole("button", { name: "Aplicar" });
const escritura = () => screen.getByRole("checkbox", { name: "Escritura" });

afterEach(() => document.body.replaceChildren());

describe("Acceso", () => {
  it("no deja aplicar ni marcar hasta conocer los permisos actuales", async () => {
    const d = diferido<AccesoDTO>();
    montar(() => d.promesa);
    expect(aplicar()).toBeDisabled();
    expect(escritura()).toBeDisabled();
    d.resolver({ ajeno: true, recursos: [] });
    await waitFor(() => expect(aplicar()).toBeEnabled());
    expect(escritura()).toBeEnabled();
  });

  it("un clic durante la consulta no cuenta y la respuesta fija el estado visible", async () => {
    const d = diferido<AccesoDTO>();
    const { conceder } = montar(() => d.promesa);
    await fireEvent.click(escritura());
    d.resolver({ ajeno: false, recursos: [{ recurso: "proyecto", lectura: true, escritura: true, concedida: "" }] });
    await waitFor(() => expect(aplicar()).toBeEnabled());
    expect(escritura()).toBeChecked();
    await fireEvent.click(aplicar());
    expect(conceder).toHaveBeenCalledWith("p1", "proyecto", true, true);
  });

  it("una nueva copia del mismo proyecto no relee los permisos ni pisa lo marcado (UI-TEST-009)", async () => {
    const { conceder, acceso, rerender } = montar(async () => ({ ajeno: true, recursos: [] }));
    await waitFor(() => expect(aplicar()).toBeEnabled());
    await fireEvent.click(escritura());
    expect(escritura()).toBeChecked();
    // El espacio refresca la lista y la ventana pasa un objeto nuevo del mismo proyecto.
    await rerender({ proyecto: { ...proyecto } });
    await Promise.resolve();
    expect(acceso).toHaveBeenCalledTimes(1);
    expect(escritura()).toBeChecked();
    await fireEvent.click(aplicar());
    expect(conceder).toHaveBeenCalledWith("p1", "proyecto", true, true);
  });

  it("muestra los permisos concedidos y los conserva al aplicar", async () => {
    const { conceder } = montar(async () => ({ ajeno: false, recursos: [{ recurso: "proyecto", lectura: true, escritura: true, concedida: "" }] }));
    await waitFor(() => expect(escritura()).toBeChecked());
    await fireEvent.click(aplicar());
    expect(conceder).toHaveBeenCalledWith("p1", "proyecto", true, true);
  });

  it("si la consulta falla, se puede decidir igualmente partiendo de nada concedido", async () => {
    const { conceder } = montar(async () => {
      throw new Error("no disponible");
    });
    await waitFor(() => expect(aplicar()).toBeEnabled());
    expect(escritura()).not.toBeChecked();
    await fireEvent.click(escritura());
    await fireEvent.click(aplicar());
    expect(conceder).toHaveBeenCalledWith("p1", "proyecto", true, true);
  });
});
