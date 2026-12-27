// 014 T024 (RF-061c, UI-DEC-021): renombrar y borrar vistas desde el explorador.
import { fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import ArnesExplorador from "./ArnesExplorador.svelte";
import type { Espacio } from "./espacio.svelte";
import { EstadoVistasExplorador } from "./vistas-explorador.svelte";
import type { VistaNombreDTO } from "../../shared/contratos-modelo";
import { FalloDominio } from "../../shared/puertos";

const v = (id: string, nombre: string): VistaNombreDTO => ({ id, nombre, modalidad: "estatica" });

async function montar(opciones: { soloLectura?: boolean; fallo?: string; vistas?: VistaNombreDTO[] } = {}) {
  let lista = opciones.vistas ?? [v("a", "Alfa"), v("b", "Beta")];
  const vistas = new EstadoVistasExplorador(async () => lista.map((x) => ({ ...x })));
  const fallar = () => {
    if (opciones.fallo) throw new FalloDominio({ codigo: opciones.fallo });
  };
  const gestion = {
    renombrar: vi.fn(async (d: string, id: string, nombre: string) => {
      fallar();
      lista = lista.map((x) => (x.id === id ? { ...x, nombre } : x));
      await vistas.cambio(d);
    }),
    borrar: vi.fn(async (d: string, id: string) => {
      fallar();
      lista = lista.filter((x) => x.id !== id);
      await vistas.cambio(d);
    }),
  };
  const proyecto = { id: "p", nombre: "P", paquete: false, soloLectura: false, ajeno: false, copia: false, documentos: [{ id: "d", tipo: "dbml", ruta: "m/ventas.dbml", pendiente: false, vinculado: false }] };
  const espacio = {
    proyectos: [proyecto],
    activo: null,
    documento: () => (opciones.soloLectura ? { id: "d", soloLectura: true, estado: "guardado" } : undefined),
    guardarTodo: () => {},
  } as unknown as Espacio;
  await vistas.alternar("d");
  render(ArnesExplorador, { props: { espacio, vistas, gestion } });
  return { gestion };
}

const fila = (nombre: string) => screen.getByRole("button", { name: `${nombre}, vista estática` });

async function pulsar(nombre: string, key: string) {
  fila(nombre).focus();
  await fireEvent.keyDown(fila(nombre), { key });
}

afterEach(() => document.body.replaceChildren());

describe("renombrar una vista", () => {
  it("F2 abre el diálogo con el nombre actual, lo cambia y devuelve el foco a la fila", async () => {
    const { gestion } = await montar();
    await pulsar("Alfa", "F2");
    const campo = screen.getByLabelText("Nombre de la vista") as HTMLInputElement;
    expect(campo.value).toBe("Alfa");
    await fireEvent.input(campo, { target: { value: "  Gamma  " } });
    await fireEvent.submit(campo.closest("form")!);
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(gestion.renombrar).toHaveBeenCalledWith("d", "a", "Gamma");
    await waitFor(() => expect(fila("Gamma")).toHaveFocus());
  });

  it("un nombre en blanco no se envía y se explica", async () => {
    const { gestion } = await montar();
    await pulsar("Alfa", "F2");
    const campo = screen.getByLabelText("Nombre de la vista");
    await fireEvent.input(campo, { target: { value: "   " } });
    await fireEvent.submit(campo.closest("form")!);
    expect(gestion.renombrar).not.toHaveBeenCalled();
    expect(screen.getByRole("alert")).toHaveTextContent("El nombre de la vista no puede quedar en blanco.");
  });

  it("un rechazo del servicio se muestra y el diálogo sigue abierto", async () => {
    await montar({ fallo: "DOC-SOLO-LECTURA" });
    await pulsar("Alfa", "F2");
    await fireEvent.submit(screen.getByLabelText("Nombre de la vista").closest("form")!);
    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent("solo lectura"));
    expect(screen.getByRole("dialog")).toBeInTheDocument();
  });
});

describe("borrar una vista", () => {
  it("Supr pide confirmación y cancelar no borra", async () => {
    const { gestion } = await montar();
    await pulsar("Alfa", "Delete");
    expect(screen.getByRole("dialog", { name: "Borrar vista" })).toHaveTextContent("«Alfa»");
    await fireEvent.click(screen.getByRole("button", { name: "Cancelar", description: "" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(gestion.borrar).not.toHaveBeenCalled();
    expect(fila("Alfa")).toBeInTheDocument();
  });

  it("confirmar borra y el foco pasa a la vista siguiente, a la anterior y al modelo", async () => {
    const { gestion } = await montar({ vistas: [v("a", "Alfa"), v("b", "Beta"), v("c", "Ce")] });
    const confirmar = async (nombre: string) => {
      await pulsar(nombre, "Delete");
      await fireEvent.click(screen.getByRole("button", { name: "Borrar la vista" }));
      await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    };
    await confirmar("Beta");
    expect(gestion.borrar).toHaveBeenCalledWith("d", "b");
    await waitFor(() => expect(fila("Ce")).toHaveFocus());
    await confirmar("Ce");
    await waitFor(() => expect(fila("Alfa")).toHaveFocus());
    await confirmar("Alfa");
    await waitFor(() => expect(screen.getByRole("button", { name: "ventas.dbml" })).toHaveFocus());
  });

  it("los botones de la fila hacen lo mismo que las teclas y no son paradas de tabulación", async () => {
    await montar();
    const borrar = screen.getByRole("button", { name: "Borrar la vista Alfa" });
    expect(borrar).toHaveAttribute("tabindex", "-1");
    await fireEvent.click(borrar);
    expect(screen.getByRole("dialog", { name: "Borrar vista" })).toBeInTheDocument();
  });

  it("con el documento en solo lectura no se puede confirmar", async () => {
    const { gestion } = await montar({ soloLectura: true });
    // Apagado con motivo (RF-153): se puede enfocar y leer por qué, y no actúa.
    const papelera = screen.getByRole("button", { name: "Borrar la vista Alfa" });
    expect(papelera).toHaveAttribute("aria-disabled", "true");
    expect(papelera).toHaveAccessibleDescription(/no tienes permiso de escritura|solo lectura/i);
    await fireEvent.click(papelera);
    expect(screen.queryByRole("dialog")).toBeNull();
    await pulsar("Alfa", "Delete");
    expect(screen.getByRole("button", { name: "Borrar la vista" })).toBeDisabled();
    expect(gestion.borrar).not.toHaveBeenCalled();
  });
});
