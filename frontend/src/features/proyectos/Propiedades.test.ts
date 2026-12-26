// 002 T064 a T066 · Propiedades del proyecto (UI-SCR-014): convertir carpeta ↔
// paquete (RF-096) y copias cifradas y con vinculados (RF-082, RF-083).
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import ArnesPropiedades from "./ArnesPropiedades.svelte";
import type { AjustesCopiaDTO, CopiaDTO, ProyectoDTO } from "../../shared/contratos-espacio";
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

const ajustes: AjustesCopiaDTO = { activas: true, carpeta: "", carpetaEfectiva: "D:\\Docs\\Diagramas\\Copias\\Ventas", cifrar: false, claveGuardada: false, incluirDefiniciones: false, enOneDrive: false };

function montar(
  o: { copias?: CopiaDTO[]; proyecto?: ProyectoDTO; creada?: Partial<CopiaDTO>; onConvertir?: (d: string, definiciones: boolean) => Promise<void>; ajustes?: Partial<AjustesCopiaDTO> } = {},
) {
  const copias = {
    ajustes: vi.fn(async () => ({ ...ajustes, ...o.ajustes })),
    configurar: vi.fn(async () => {}),
    fijarDefiniciones: vi.fn(async () => {}),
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
    await waitFor(() => expect(onConvertir).toHaveBeenCalledWith("D:\\ventas.diagramas", false));
    expect(await screen.findByText("Proyecto convertido. El original sigue donde estaba.")).toBeInTheDocument();
  });

  it("014 T029: las definiciones completas empiezan desmarcadas y solo viajan si se marcan", async () => {
    const { onConvertir } = montar();
    const casilla = screen.getByRole("checkbox", { name: "Incluir definiciones completas" });
    expect(casilla).not.toBeChecked();
    await fireEvent.click(casilla);
    await pulsar("Convertir en paquete .diagramas…");
    const d = await dialogo("Elegir destino");
    await escribir(within(d).getByLabelText("Ruta absoluta"), "D:\\ventas.diagramas");
    await pulsar("Aceptar", d);
    await waitFor(() => expect(onConvertir).toHaveBeenCalledWith("D:\\ventas.diagramas", true));
    expect(casilla).not.toBeChecked();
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

describe("Propiedades · copias automáticas (RF-081, RF-083)", () => {
  const guardar = () => pulsar("Guardar ajustes de copia");
  const activas = () => screen.findByRole("checkbox", { name: "Hacer una copia diaria si hay cambios" });

  it("vienen activadas en la carpeta por omisión y se pueden desactivar", async () => {
    const { copias } = montar();
    const marca = await activas();
    await waitFor(() => expect(marca).toBeChecked());
    expect(screen.getByText(/Vacía usa D:\\Docs\\Diagramas\\Copias\\Ventas/)).toBeInTheDocument();
    await fireEvent.click(marca);
    await guardar();
    await waitFor(() => expect(copias.configurar).toHaveBeenCalledWith({ proyectoId: "p1", activas: false, carpeta: "", cifrar: false }));
    expect(await screen.findByText("Ajustes de copia guardados.")).toBeInTheDocument();
  });

  it("cambia la carpeta y explica por qué no sirve una", async () => {
    const { copias } = montar();
    await activas();
    copias.configurar.mockRejectedValueOnce(new FalloDominio({ codigo: "COP-DESTINO-NO-VALIDO" }));
    await escribir(screen.getByLabelText("Carpeta de las copias"), "E:\\c");
    await guardar();
    expect(await screen.findByText(/debe existir/)).toBeInTheDocument();
    expect(copias.configurar).toHaveBeenCalledWith({ proyectoId: "p1", activas: true, carpeta: "E:\\c", cifrar: false });
  });

  it("cifrar pide contraseña repetida y consentimiento para el llavero", async () => {
    const { copias } = montar();
    await activas();
    await fireEvent.click(screen.getByRole("checkbox", { name: "Cifrar las copias de este proyecto" }));
    const boton = screen.getByRole("button", { name: "Guardar ajustes de copia" });
    expect(screen.getByText(/Si pierdes la contraseña/)).toBeInTheDocument();
    await escribir(screen.getByLabelText("Contraseña"), "una-clave-portable");
    await escribir(screen.getByLabelText("Repite la contraseña"), "una-clave-portable");
    expect(boton).toBeDisabled();
    await fireEvent.click(screen.getByRole("checkbox", { name: "Guardar la contraseña en el llavero del sistema" }));
    await fireEvent.click(boton);
    await waitFor(() =>
      expect(copias.configurar).toHaveBeenCalledWith({ proyectoId: "p1", activas: true, carpeta: "", cifrar: true, contrasena: "una-clave-portable", guardarEnLlavero: true }),
    );
    // La contraseña no se queda en la pantalla.
    await waitFor(() => expect(screen.queryByDisplayValue("una-clave-portable")).not.toBeInTheDocument());
  });

  it("con una contraseña ya guardada no la vuelve a pedir", async () => {
    const { copias } = montar({ ajustes: { cifrar: true, claveGuardada: true } });
    await screen.findByText(/Hay una contraseña guardada/);
    await guardar();
    await waitFor(() => expect(copias.configurar).toHaveBeenCalledWith({ proyectoId: "p1", activas: true, carpeta: "", cifrar: true, guardarEnLlavero: true }));
  });

  it("no configura una copia de solo lectura", async () => {
    montar({ proyecto: { ...proyecto, copia: true } });
    expect(await screen.findByRole("button", { name: "Guardar ajustes de copia" })).toBeDisabled();
  });
});

describe("Propiedades · definiciones en las copias (RF-082)", () => {
  const casilla = () => screen.getByRole("checkbox", { name: "Incluir definiciones completas en las copias" });

  it("empieza desmarcada y se guarda al marcarla", async () => {
    const { copias } = montar();
    await waitFor(() => expect(casilla()).toBeEnabled());
    expect(casilla()).not.toBeChecked();
    await fireEvent.click(casilla());
    await waitFor(() => expect(copias.fijarDefiniciones).toHaveBeenCalledWith("p1", true));
  });

  it("muestra la elección guardada y, si no se puede guardar, la repone", async () => {
    const { copias } = montar({ ajustes: { incluirDefiniciones: true } });
    await waitFor(() => expect(casilla()).toBeChecked());
    copias.fijarDefiniciones.mockRejectedValueOnce(new FalloDominio({ codigo: "COP-NO-DISPONIBLE" }));
    await fireEvent.click(casilla());
    expect(await screen.findByText(/COP-NO-DISPONIBLE/)).toBeInTheDocument();
    expect(casilla()).toBeChecked();
  });

  it("002 T098: dice qué referencia no ha entrado en la copia y por qué", async () => {
    montar({
      creada: {
        omitidos: [
          { ruta: "ingenieria/a.json", motivo: "referencia-ilegible" },
          { ruta: "ingenieria/b.json", motivo: "sin-acceso" },
        ],
      },
    });
    await pulsar("Crear copia…");
    const d = await dialogo("Crear copia");
    await escribir(within(d).getByLabelText("Ruta absoluta"), "D:\\copias");
    await pulsar("Aceptar", d);
    expect(await screen.findByText(/ingenieria\/a\.json: no se puede interpretar/)).toBeInTheDocument();
    expect(screen.getByText(/ingenieria\/b\.json: no se ha podido leer/)).toBeInTheDocument();
  });
});

describe("Propiedades · carpeta en OneDrive (RF-081)", () => {
  it("lo indica y ofrece cambiar la carpeta o cifrar", async () => {
    montar({ ajustes: { enOneDrive: true } });
    expect(await screen.findByText(/está dentro de OneDrive/)).toHaveTextContent(/cambiar la carpeta o activar el cifrado/);
  });

  it("fuera de OneDrive no dice nada", async () => {
    montar();
    await screen.findByText(/Vacía usa/);
    expect(screen.queryByText(/OneDrive/)).toBeNull();
  });
});
