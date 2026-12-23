// 002 T064 a T066 · Propiedades del proyecto (UI-SCR-014): convertir carpeta ↔
// paquete (RF-096) y copias cifradas y con vinculados (RF-082, RF-083).
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import ArnesPropiedades from "./ArnesPropiedades.svelte";
import type { CopiaDTO, ProyectoDTO } from "../../shared/contratos-espacio";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosEspacio } from "../../shared/puertos-espacio";

const proyecto: ProyectoDTO = {
  id: "p1",
  nombre: "Ventas",
  paquete: false,
  soloLectura: false,
  ajeno: false,
  copia: false,
  documentos: [{ id: "d1", ruta: "", tipo: "dbml", vinculado: true, pendiente: false }],
};

const cifrada: CopiaDTO = { id: "c1", proyectoId: "p1", ruta: "D:\\c.cifrada", creada: "2026-12-19", estado: "verificada", cifrada: true };

function montar(o: { copias?: CopiaDTO[]; proyecto?: ProyectoDTO; creada?: Partial<CopiaDTO>; onConvertir?: (d: string) => Promise<void> } = {}) {
  const copias = {
    listar: vi.fn(async () => o.copias ?? []),
    crear: vi.fn(async () => ({ ...cifrada, ...o.creada })),
    verificar: vi.fn(async () => {}),
    restaurar: vi.fn(async () => ({ carpeta: "D:\\r", proyectoId: "p2", dependencias: 0 })),
  };
  const puertos = { copias, dialogos: {} } as unknown as PuertosEspacio;
  const onConvertir = vi.fn(o.onConvertir ?? (async () => {}));
  render(ArnesPropiedades, { props: { puertos, proyecto: o.proyecto ?? proyecto, onConvertir } });
  return { copias, onConvertir };
}

const escribir = (campo: HTMLElement, valor: string) => fireEvent.input(campo, { target: { value: valor } });
const pulsar = (nombre: string, en: HTMLElement = document.body) => fireEvent.click(within(en).getByRole("button", { name: nombre }));
const dialogo = (nombre: string) => screen.findByRole("dialog", { name: nombre });

afterEach(() => document.body.replaceChildren());

describe("Propiedades · convertir (RF-096)", () => {
  it("ofrece empaquetar una carpeta y pide el destino", async () => {
    const { onConvertir } = montar();
    await pulsar("Convertir en paquete .diagramas…");
    const d = await dialogo("Elegir destino");
    await escribir(within(d).getByLabelText("Ruta absoluta"), "D:\\ventas.diagramas");
    await pulsar("Aceptar", d);
    await waitFor(() => expect(onConvertir).toHaveBeenCalledWith("D:\\ventas.diagramas"));
    expect(await screen.findByText("Proyecto convertido. El original sigue donde estaba.")).toBeInTheDocument();
  });

  it("ofrece extraer un paquete y explica que antes hay que guardar", async () => {
    const { onConvertir } = montar({
      proyecto: { ...proyecto, paquete: true },
      onConvertir: async () => {
        throw new FalloDominio({ codigo: "PRY-CON-CAMBIOS" });
      },
    });
    await pulsar("Convertir en carpeta…");
    const d = await dialogo("Elegir destino");
    await escribir(within(d).getByLabelText("Ruta absoluta"), "D:\\ventas");
    await pulsar("Aceptar", d);
    await waitFor(() => expect(onConvertir).toHaveBeenCalled());
    expect(await screen.findByText("Guarda los cambios del proyecto antes de convertirlo.")).toBeInTheDocument();
  });

  it("no convierte una copia de solo lectura", () => {
    montar({ proyecto: { ...proyecto, copia: true } });
    expect(screen.getByRole("button", { name: "Convertir en paquete .diagramas…" })).toBeDisabled();
  });
});

describe("Propiedades · copias (RF-082, RF-083)", () => {
  async function abrirCrear() {
    await pulsar("Crear copia…");
    const d = await dialogo("Crear copia");
    await escribir(within(d).getByLabelText("Ruta absoluta"), "D:\\copias");
    return d;
  }

  it("por omisión no cifra ni incluye vinculados", async () => {
    const { copias } = montar();
    const d = await abrirCrear();
    await pulsar("Aceptar", d);
    await waitFor(() => expect(copias.crear).toHaveBeenCalledWith("p1", "D:\\copias", false, "", false));
  });

  it("cifra solo con contraseña válida y repetida, y avisa de la pérdida", async () => {
    const { copias } = montar();
    const d = await abrirCrear();
    await fireEvent.click(within(d).getByRole("checkbox", { name: "Cifrar con contraseña" }));
    const aceptar = within(d).getByRole("button", { name: "Aceptar" });
    expect(within(d).getByText(/Si pierdes la contraseña/)).toBeInTheDocument();
    expect(aceptar).toBeDisabled();
    await escribir(within(d).getByLabelText("Contraseña"), "corta");
    await escribir(within(d).getByLabelText("Repite la contraseña"), "corta");
    expect(aceptar).toBeDisabled();
    await escribir(within(d).getByLabelText("Contraseña"), "una-clave-portable");
    expect(within(d).getByText("Fortaleza: alta")).toBeInTheDocument();
    expect(aceptar).toBeDisabled();
    await escribir(within(d).getByLabelText("Repite la contraseña"), "una-clave-portable");
    await fireEvent.click(within(d).getByRole("checkbox", { name: "Incluir los archivos vinculados" }));
    await fireEvent.click(aceptar);
    await waitFor(() => expect(copias.crear).toHaveBeenCalledWith("p1", "D:\\copias", true, "una-clave-portable", true));
    // La contraseña no sobrevive al diálogo.
    const otra = await abrirCrear();
    expect(within(otra).getByRole("checkbox", { name: "Cifrar con contraseña" })).not.toBeChecked();
    await fireEvent.click(within(otra).getByRole("checkbox", { name: "Cifrar con contraseña" }));
    expect(within(otra).getByLabelText("Contraseña")).toHaveValue("");
  });

  it("avisa si la copia depende de archivos externos", async () => {
    montar({ creada: { dependencias: 2 } });
    const d = await abrirCrear();
    await pulsar("Aceptar", d);
    expect(await screen.findByText("La copia no incluye 2 archivos vinculados: restaurarla dependerá de ellos.")).toBeInTheDocument();
  });

  it("verifica una copia cifrada pidiendo la contraseña", async () => {
    const { copias } = montar({ copias: [cifrada] });
    await screen.findByText("Cifrada");
    await pulsar("Verificar");
    const d = await dialogo("Verificar copia cifrada");
    await escribir(within(d).getByLabelText("Contraseña"), "una-clave-portable");
    await pulsar("Aceptar", d);
    await waitFor(() => expect(copias.verificar).toHaveBeenCalledWith("c1", "una-clave-portable"));
  });

  it("restaura una copia cifrada con destino y contraseña", async () => {
    const { copias } = montar({ copias: [cifrada] });
    await screen.findByText("Cifrada");
    await pulsar("Restaurar…");
    const d = await dialogo("Restaurar copia cifrada");
    await escribir(within(d).getByLabelText("Ruta absoluta"), "D:\\r");
    await escribir(within(d).getByLabelText("Contraseña"), "una-clave-portable");
    await pulsar("Aceptar", d);
    await waitFor(() => expect(copias.restaurar).toHaveBeenCalledWith("c1", "D:\\r", "una-clave-portable"));
  });
});
