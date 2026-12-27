// 004 T015 · Estado y componente de la actividad Buscar (UI-TEST-016/018):
// éxito, regex no válida sin lanzar búsqueda, cancelación, truncado y recuperación.
import { fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import { crearDoblesEditor } from "../../aislado/dobles-editor";
import { FalloDominio } from "../../shared/puertos";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import type { ResultadoBusqueda } from "../../shared/contratos-editor";
import Buscar from "./Buscar.svelte";
import { Busqueda, MAX_COINCIDENCIAS } from "./estadoBusqueda.svelte";

const t = CATALOGOS.es;
const grupo = (n: number, doc = "d1") => ({
  proyecto: "p",
  documentoId: doc,
  nombreProyecto: "Proyecto",
  nombreDocumento: `${doc}.dbml`,
  coincidencias: Array.from({ length: n }, (_, i) => ({ rango: { desde: i * 10, hasta: i * 10 + 3 }, contexto: `linea ${i}` })),
});
const resultado = (grupos: ResultadoBusqueda["grupos"], estado: "completo" | "parcial" = "completo"): ResultadoBusqueda => ({ operacionId: "", terminada: true, estado, grupos });

afterEach(() => document.body.replaceChildren());

describe("estado de búsqueda", () => {
  it("busca, agrupa y cuenta", async () => {
    const d = crearDoblesEditor("d1", "x");
    d.busqueda.resultado = resultado([grupo(2), grupo(1, "d2")]);
    const b = new Busqueda(d.editor);
    b.texto = "usuarios";
    await b.buscar("d1");
    expect(b.estado).toBe("completa");
    expect(b.total).toBe(3);
    expect(d.busqueda.consultas[0]).toMatchObject({ texto: "usuarios", modo: "texto", ambito: "proyecto", regex: false });
  });

  it("una expresión regular no válida se detecta sin lanzar la búsqueda (UI-TEST-018)", async () => {
    const d = crearDoblesEditor("d1", "x");
    const b = new Busqueda(d.editor);
    b.texto = "([";
    b.regex = true;
    await b.buscar("d1");
    expect(b.validacion).toBe("BUS-REGEX-NO-VALIDA");
    expect(d.busqueda.consultas).toHaveLength(0);
    expect(b.estado).toBe("inactiva");
  });

  it("solo tablas añade el tipo a la consulta y el ámbito documento exige documento", async () => {
    const d = crearDoblesEditor("d1", "x");
    const b = new Busqueda(d.editor);
    b.texto = "a";
    b.soloTablas = true;
    b.ambito = "documento";
    await b.buscar(undefined);
    expect(b.validacion).toBe("BUS-CONSULTA-NO-VALIDA");
    await b.buscar("d1");
    expect(d.busqueda.consultas[0]).toMatchObject({ tipos: ["tabla"], documentoId: "d1", ambito: "documento" });
  });

  it("limita a 10 000 coincidencias y lo avisa, y conserva el total real", async () => {
    const d = crearDoblesEditor("d1", "x");
    d.busqueda.resultado = resultado([grupo(MAX_COINCIDENCIAS + 5)]);
    const b = new Busqueda(d.editor);
    b.texto = "a";
    await b.buscar("d1");
    expect(b.total).toBe(MAX_COINCIDENCIAS);
    expect(b.truncado).toBe(true);
    expect(b.encontrados).toBe(MAX_COINCIDENCIAS + 5);
  });

  it("un resultado parcial se marca como tal", async () => {
    const d = crearDoblesEditor("d1", "x");
    d.busqueda.resultado = resultado([grupo(1)], "parcial");
    const b = new Busqueda(d.editor);
    b.texto = "a";
    await b.buscar("d1");
    expect(b.estado).toBe("parcial");
  });

  it("cancelar durante la búsqueda la cancela en Go y la respuesta tardía no pisa nada", async () => {
    const d = crearDoblesEditor("d1", "x");
    d.busqueda.retener = true;
    d.busqueda.resultado = resultado([grupo(2)]);
    const b = new Busqueda(d.editor);
    b.texto = "a";
    const p = b.buscar("d1");
    await waitFor(() => expect(b.estado).toBe("buscando"));
    await waitFor(() => expect(d.busqueda.consultas).toHaveLength(1));
    await b.cancelar();
    expect(d.busqueda.canceladas).toContain("bus-1");
    d.busqueda.liberar();
    await p;
    expect(b.estado).toBe("cancelada");
    expect(b.grupos).toEqual([]);
  });

  it("una búsqueda nueva cancela la anterior y gana la última", async () => {
    const d = crearDoblesEditor("d1", "x");
    d.busqueda.retener = true;
    d.busqueda.resultado = resultado([grupo(1)]);
    const b = new Busqueda(d.editor);
    b.texto = "a";
    const p1 = b.buscar("d1");
    await waitFor(() => expect(d.busqueda.consultas).toHaveLength(1));
    b.texto = "b";
    const p2 = b.buscar("d1");
    await waitFor(() => expect(d.busqueda.consultas).toHaveLength(2));
    expect(d.busqueda.canceladas).toContain("bus-1");
    d.busqueda.retener = false;
    d.busqueda.liberar();
    await Promise.all([p1, p2]);
    expect(b.estado).toBe("completa");
    expect(d.busqueda.consultas.at(-1)?.texto).toBe("b");
  });

  it("un fallo del servicio se muestra y una búsqueda posterior se recupera", async () => {
    const d = crearDoblesEditor("d1", "x");
    const buscar = vi.spyOn(d.editor.busqueda, "buscar").mockRejectedValueOnce(new FalloDominio({ codigo: "BUS-REGEX-NO-VALIDA" }));
    const b = new Busqueda(d.editor);
    b.texto = "a";
    await b.buscar("d1");
    expect(b.estado).toBe("fallida");
    expect(b.fallo).toBe("BUS-REGEX-NO-VALIDA");
    buscar.mockRestore();
    d.busqueda.resultado = resultado([grupo(1)]);
    await b.buscar("d1");
    expect(b.estado).toBe("completa");
    expect(b.fallo).toBeNull();
  });
});

describe("componente Buscar", () => {
  function montar() {
    const d = crearDoblesEditor("d1", "x");
    const busqueda = new Busqueda(d.editor);
    const onIr = vi.fn();
    render(Proveedor, { props: { componente: Buscar, props: { busqueda, documentoId: "d1", nombreDe: (g: { documentoId: string }) => `${g.documentoId}.dbml`, onIr } } });
    return { d, busqueda, onIr };
  }

  it("Entrar busca y los resultados se agrupan por documento con su recuento; elegir uno navega", async () => {
    const { d, onIr } = montar();
    d.busqueda.resultado = resultado([grupo(2), grupo(1, "d2")]);
    const campo = screen.getByRole("searchbox", { name: t["buscar.consulta"] });
    await fireEvent.input(campo, { target: { value: "usuarios" } });
    await fireEvent.submit(campo.closest("form")!);
    await screen.findByText("3 coincidencias en 2 documentos");
    expect(screen.getByText("d1.dbml (2)")).toBeVisible();
    await fireEvent.click(screen.getByRole("button", { name: /Ir a d1\.dbml: linea 1/ }));
    expect(onIr).toHaveBeenCalledOnce();
    expect(onIr.mock.calls[0]![1].rango).toEqual({ desde: 10, hasta: 13 });
  });

  it("con una expresión no válida muestra el motivo bajo el campo y no busca", async () => {
    const { d } = montar();
    await fireEvent.click(screen.getByRole("checkbox", { name: t["buscar.regex"] }));
    const campo = screen.getByRole("searchbox", { name: t["buscar.consulta"] });
    await fireEvent.input(campo, { target: { value: "([" } });
    expect(await screen.findByRole("alert")).toHaveTextContent(t["error.BUS-REGEX-NO-VALIDA"]!);
    expect(campo).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByRole("button", { name: t["buscar.buscar"] })).toBeDisabled();
    await fireEvent.submit(campo.closest("form")!);
    expect(d.busqueda.consultas).toHaveLength(0);
  });

  it("Intro busca aunque el navegador no envíe el formulario, una sola vez y no al componer texto", async () => {
    const { d } = montar();
    const campo = screen.getByRole("searchbox", { name: t["buscar.consulta"] });
    await fireEvent.input(campo, { target: { value: "usuarios" } });
    await fireEvent.keyDown(campo, { key: "Enter", isComposing: true });
    expect(d.busqueda.consultas).toHaveLength(0);
    // Sin envío implícito posterior: se anula la acción por omisión de Intro.
    const noAnulado = await fireEvent.keyDown(campo, { key: "Enter" });
    expect(noAnulado).toBe(false);
    await waitFor(() => expect(d.busqueda.consultas).toHaveLength(1));
  });

  it("sin coincidencias lo dice", async () => {
    const { d } = montar();
    d.busqueda.resultado = resultado([]);
    const campo = screen.getByRole("searchbox", { name: t["buscar.consulta"] });
    await fireEvent.input(campo, { target: { value: "zzz" } });
    await fireEvent.submit(campo.closest("form")!);
    expect(await screen.findByText(t["buscar.sinResultados"]!)).toBeVisible();
  });
});
