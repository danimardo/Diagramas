// 005 · T011: origen de cada valor, «Varios», quitar ajuste y color rechazado.
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { describe, expect, it, vi } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { ValorResueltoDTO } from "../../shared/contratos-lienzo";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosLienzo } from "../../shared/puertos-lienzo";
import { EstadoLienzo } from "../lienzo/estado.svelte";
import Inspector from "./Inspector.svelte";
import { combinar } from "./origen";

const g = { x: 0, y: 0, ancho: 1, alto: 1 };
const escena: EscenaDTO = {
  documentoId: "doc", revision: 1, estado: "vigente", motor: { nombre: "p", version: "1" },
  elementos: [
    { id: "tabla:a", tipo: "tabla", geometria: g, etiqueta: "a" },
    { id: "tabla:b", tipo: "tabla", geometria: g, etiqueta: "b" },
  ],
  relaciones: [], limites: g,
};
const v = (propiedad: string, valor: string, origen: ValorResueltoDTO["origen"], referencia?: string): ValorResueltoDTO => ({ propiedad, valor, origen, ...(referencia ? { referencia } : {}) });

describe("combinar", () => {
  it("un elemento muestra su valor y origen; con valores distintos, «Varios»", () => {
    const uno = combinar(new Map([["a", [v("relleno", "#336699", "manual"), v("borde", "token:cat-0", "regla", "1")]]]));
    expect(uno.find((f) => f.propiedad === "relleno")).toMatchObject({ valor: "#336699", origen: "manual", hayAjuste: true });
    expect(uno.find((f) => f.propiedad === "borde")).toMatchObject({ origen: "regla", referencia: "1", hayAjuste: false });
    const dos = combinar(new Map([["a", [v("relleno", "#336699", "manual")]], ["b", [v("relleno", "token:x", "tema")]]]));
    expect(dos.find((f) => f.propiedad === "relleno")).toMatchObject({ valor: undefined, origen: undefined, hayAjuste: true });
    const iguales = combinar(new Map([["a", [v("relleno", "token:x", "tema")]], ["b", [v("relleno", "token:x", "tema")]]]));
    expect(iguales.find((f) => f.propiedad === "relleno")?.valor).toBe("token:x");
  });
});

function montar(extra: Partial<PuertosLienzo> = {}) {
  let ajustado = true;
  let rev = 0;
  const p: PuertosLienzo = {
    obtener: () => Promise.resolve({ documentoId: "doc", revisionVisual: rev, elementos: [], reglas: [], estilos: [] }),
    aplicar: vi.fn(() => Promise.resolve({ revisionVisual: 1 })),
    resolver: (_d, id) =>
      Promise.resolve(id === "tabla:a" && ajustado ? [v("relleno", "#336699", "manual"), v("borde", "token:cat-0", "regla")] : [v("relleno", "token:surface-raised", "tema"), v("borde", "token:cat-0", "regla")]),
    quitarAjuste: vi.fn(() => {
      ajustado = false;
      return Promise.resolve({ revisionVisual: ++rev });
    }),
    estilos: () => Promise.resolve({ ambito: "proyecto" as const, huella: "h", soloLectura: false, estilos: [], reglas: [] }),
    guardarEstilos: (x) => Promise.resolve({ ambito: "proyecto" as const, huella: "i", soloLectura: false, estilos: x.estilos, reglas: x.reglas }),
    deshacer: () => Promise.resolve({ revisionVisual: 0 }),
    rehacer: () => Promise.resolve({ revisionVisual: 0 }),
    distribuir: () => Promise.resolve({ operacionId: "o" }),
    resultadoDistribucion: () => Promise.reject(new Error("no")),
    aplicarDistribucion: () => Promise.resolve({ revisionVisual: 0 }),
    cancelarDistribucion: () => Promise.resolve(),
    ...extra,
  };
  const estado = new EstadoLienzo(p, "doc");
  render(Proveedor, { props: { componente: Inspector, props: { estado, escena } } });
  return { estado, p };
}

describe("Inspector · sección Estilo", () => {
  it("UI-TEST-029: fondo con «ajuste manual» y borde con «regla»; quitar el ajuste vuelve al valor de la capa siguiente", async () => {
    const { estado, p } = montar();
    estado.seleccion.fijar(["tabla:a"]);
    await waitFor(() => expect(screen.getByTestId("origen-relleno")).toHaveTextContent("ajuste manual"));
    expect(screen.getByTestId("origen-borde")).toHaveTextContent("regla");
    const fila = screen.getByTestId("origen-relleno").closest("li")!;
    await fireEvent.click(within(fila).getByRole("button", { name: "Quitar ajuste" }));
    expect(p.quitarAjuste).toHaveBeenCalledWith("doc", "tabla:a", "relleno");
    await waitFor(() => expect(screen.getByTestId("origen-relleno")).toHaveTextContent("tema"));
    expect(within(screen.getByTestId("origen-borde").closest("li")!).queryByRole("button", { name: "Quitar ajuste" })).toBeNull();
  });

  it("con varios elementos distintos muestra «Varios»", async () => {
    const { estado } = montar();
    estado.seleccion.fijar(["tabla:a", "tabla:b"]);
    await waitFor(() => expect(screen.getByTestId("valor-relleno")).toHaveTextContent("Varios"));
    expect(screen.getByTestId("valor-borde")).toHaveTextContent("token:cat-0");
  });

  it("UI-TEST-030: un color sin contraste se rechaza con el contraste obtenido y el exigido", async () => {
    const { estado } = montar({ aplicar: () => Promise.reject(new FalloDominio({ codigo: "CMP-COLOR-SIN-CONTRASTE", parametros: { relacion: "1.20", minimo: "3", tema: "claro" } })) });
    estado.seleccion.fijar(["tabla:b"]);
    await waitFor(() => expect(screen.getByTestId("valor-relleno")).toHaveTextContent("surface-raised"));
    await fireEvent.input(screen.getByRole("textbox", { name: "Valor libre para Fondo" }), { target: { value: "#FEFEFE" } });
    await fireEvent.keyDown(screen.getByRole("textbox", { name: "Valor libre para Fondo" }), { key: "Enter" });
    const alerta = await screen.findByText(/Color rechazado: contraste 1\.20:1 en el tema claro; se exige al menos 3:1\./);
    expect(alerta).toHaveAttribute("data-codigo", "CMP-COLOR-SIN-CONTRASTE");
  });

  it("sin selección muestra el vacío y en solo lectura no ofrece controles", async () => {
    montar();
    expect(screen.getByText("Selecciona un elemento para ver sus propiedades.")).toBeInTheDocument();
  });
});

describe("Inspector · estilos con nombre del proyecto", () => {
  const conjunto = {
    ambito: "proyecto" as const,
    huella: "h1",
    soloLectura: false,
    estilos: [{ id: "e1", nombre: "Hechos", propiedades: { relleno: "token:cat-1" } }],
    reglas: [{ campo: "tipo", valor: "tabla", estilo: "e1" }],
  };

  it("aplica un estilo del proyecto a la selección", async () => {
    const { estado, p } = montar({ estilos: () => Promise.resolve(conjunto) });
    estado.seleccion.fijar(["tabla:a", "tabla:b"]);
    const select = await screen.findByRole("combobox", { name: "Estilo reutilizable" });
    await waitFor(() => expect(within(select).getByRole("option", { name: "Hechos" })).toBeInTheDocument());
    await fireEvent.change(select, { target: { value: "e1" } });
    await waitFor(() =>
      expect(p.aplicar).toHaveBeenCalledWith(
        expect.objectContaining({ cambios: [{ tipo: "asignar-estilo", elementoId: "tabla:a", estiloId: "e1" }, { tipo: "asignar-estilo", elementoId: "tabla:b", estiloId: "e1" }] }),
      ),
    );
  });

  it("renombra y guarda el conjunto entero con su huella; borrar un estilo quita sus reglas", async () => {
    const guardarEstilos = vi.fn<PuertosLienzo["guardarEstilos"]>((x) => Promise.resolve({ ...conjunto, huella: "h2", estilos: x.estilos, reglas: x.reglas }));
    montar({ estilos: () => Promise.resolve(conjunto), guardarEstilos });
    await fireEvent.click(screen.getByRole("button", { name: "Estilos y reglas" }));
    const nombre = await screen.findByRole("textbox", { name: "Nombre del estilo 1" });
    await fireEvent.input(nombre, { target: { value: "Dimensiones" } });
    await fireEvent.click(screen.getByRole("button", { name: "Guardar estilos" }));
    await waitFor(() => expect(guardarEstilos).toHaveBeenCalled());
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(guardarEstilos.mock.calls[0]![0]).toEqual({ documentoId: "doc", huella: "h1", estilos: [{ id: "e1", nombre: "Dimensiones", propiedades: { relleno: "token:cat-1" } }], reglas: conjunto.reglas });

    await fireEvent.click(screen.getByRole("button", { name: "Estilos y reglas" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Borrar estilo Hechos" }));
    await fireEvent.click(screen.getByRole("button", { name: "Guardar estilos" }));
    await waitFor(() => expect(guardarEstilos).toHaveBeenCalledTimes(2));
    expect(guardarEstilos.mock.calls[1]![0]).toMatchObject({ estilos: [], reglas: [] });
  });

  it("un estilo nuevo rechazado por contraste se explica sin cerrar el diálogo", async () => {
    montar({ guardarEstilos: () => Promise.reject(new FalloDominio({ codigo: "CMP-COLOR-SIN-CONTRASTE", parametros: { relacion: "1.10", minimo: "3", tema: "claro" } })) });
    await fireEvent.click(screen.getByRole("button", { name: "Estilos y reglas" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Nuevo estilo" }));
    await fireEvent.input(screen.getByRole("textbox", { name: "Nombre del estilo 1" }), { target: { value: "Claro" } });
    await fireEvent.input(screen.getByRole("combobox", { name: "Fondo del estilo 1" }), { target: { value: "#FFFFFF" } });
    await fireEvent.click(screen.getByRole("button", { name: "Guardar estilos" }));
    expect(await screen.findByText(/Color rechazado: contraste 1\.10:1/)).toBeInTheDocument();
    expect(screen.getByRole("textbox", { name: "Nombre del estilo 1" })).toHaveValue("Claro");
  });
});

describe("Inspector · reglas condicionales", () => {
  const conjunto = {
    ambito: "proyecto" as const,
    huella: "h1",
    soloLectura: false,
    estilos: [{ id: "e1", nombre: "Hechos", propiedades: { relleno: "token:cat-1" } }],
    reglas: [{ campo: "tipo", valor: "tabla", estilo: "e1" }],
  };

  it("añade una regla por nombre y la sube: el orden es el que se guarda", async () => {
    const guardarEstilos = vi.fn<PuertosLienzo["guardarEstilos"]>((x) => Promise.resolve({ ...conjunto, huella: "h2", estilos: x.estilos, reglas: x.reglas }));
    montar({ estilos: () => Promise.resolve(conjunto), guardarEstilos });
    await fireEvent.click(screen.getByRole("button", { name: "Estilos y reglas" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Nueva regla" }));
    await fireEvent.change(screen.getByRole("combobox", { name: "Condición de la regla 2" }), { target: { value: "nombre" } });
    await fireEvent.input(screen.getByRole("textbox", { name: "Valor de la regla 2" }), { target: { value: "ventas" } });
    await fireEvent.click(screen.getByRole("button", { name: "Subir la regla 2" }));
    await fireEvent.click(screen.getByRole("button", { name: "Guardar estilos" }));
    await waitFor(() => expect(guardarEstilos).toHaveBeenCalled());
    expect(guardarEstilos.mock.calls[0]![0].reglas).toEqual([
      { campo: "nombre", valor: "ventas", estilo: "e1" },
      { campo: "tipo", valor: "tabla", estilo: "e1" },
    ]);
  });

  it("sin estilos no se pueden crear reglas", async () => {
    montar();
    await fireEvent.click(screen.getByRole("button", { name: "Estilos y reglas" }));
    expect(await screen.findByRole("button", { name: "Nueva regla" })).toBeDisabled();
  });
});
