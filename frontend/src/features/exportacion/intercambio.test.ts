// 011 T022 · Exportar, Publicar y Revisión de importación con puertos
// simulados (UI-TEST-053 a 057 a nivel de componente; los recorridos con Go
// real están en tests/e2e/intercambio.spec.ts).
import { fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import Revision from "../importacion/Revision.svelte";
import Arnes from "./ArnesIntercambio.svelte";
import Exportar from "./Exportar.svelte";
import Publicar from "./Publicar.svelte";
import { crearDoblesIntercambio, plan } from "./dobles";

const t = CATALOGOS.es;
afterEach(() => document.body.replaceChildren());

const documento = { id: "d1", nombre: "ventas.dbml", tipo: "dbml", proyectoId: "p1" };
const montar = (componente: unknown, props: Record<string, unknown>) => render(Proveedor, { props: { componente: Arnes, props: { componente, props } } });

describe("Exportar (UI-SCR-006)", () => {
  it("UI-TEST-053: PNG a 2x y tema claro por omisión, en tres pasos", async () => {
    const d = crearDoblesIntercambio();
    montar(Exportar, { puertos: d.puertos, documento });
    expect((screen.getByRole("radio", { name: "PNG" }) as HTMLInputElement).checked).toBe(true);
    expect((screen.getByLabelText(t["ix.exportar.escala"]) as HTMLSelectElement).value).toBe("2");
    expect((screen.getByLabelText(t["ix.exportar.tema"]) as HTMLSelectElement).value).toBe("claro");
    await fireEvent.input(screen.getByLabelText(t["ix.exportar.destino"]), { target: { value: "C:/salida" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.exportar.accion"] }));
    await waitFor(() => expect(d.exportar).toHaveBeenCalledTimes(1));
    expect(d.planificar).toHaveBeenCalledWith(expect.objectContaining({ formatos: ["png"], destino: "C:/salida", opciones: { tema: "claro", escalaImagen: 2 } }));
    d.emitir({ tareaId: "t1", hechas: 1, total: 1, terminada: true, resultados: [{ documento: "d1", formato: "png", destino: "ventas.png", estado: "completo", omisiones: [], avisos: [] }] });
    expect(await screen.findByText(t["ix.exportar.exito"].replace("{destino}", "ventas.png"))).toBeTruthy();
  });

  it("UI-TEST-054: con el gráfico fallido los formatos gráficos se deshabilitan con su motivo", async () => {
    const d = crearDoblesIntercambio();
    montar(Exportar, { puertos: d.puertos, documento, motivoSinGrafico: "DBML-SINTAXIS" });
    for (const f of ["PNG", "SVG", "PDF", "Draw.io"]) expect((screen.getByRole("radio", { name: f }) as HTMLInputElement).disabled, f).toBe(true);
    expect((screen.getByRole("radio", { name: "SQL" }) as HTMLInputElement).disabled).toBe(false);
    expect(screen.getByText(t["ix.exportar.sinGrafico"].replace("{motivo}", "DBML-SINTAXIS"))).toBeTruthy();
  });

  it("un destino existente exige confirmar antes de sustituirlo", async () => {
    const d = crearDoblesIntercambio();
    d.planificar.mockResolvedValue(plan({ entradas: [{ documento: "d1", nombre: "ventas", formato: "png", destino: "ventas.png", paginas: 0, existe: true }] }));
    montar(Exportar, { puertos: d.puertos, documento });
    await fireEvent.input(screen.getByLabelText(t["ix.exportar.destino"]), { target: { value: "C:/salida" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.exportar.accion"] }));
    const boton = await screen.findByRole("button", { name: t["ix.exportar.accion"] });
    expect((boton as HTMLButtonElement).disabled).toBe(true);
    expect(d.exportar).not.toHaveBeenCalled();
    await fireEvent.click(screen.getByLabelText(t["ix.exportar.sobrescribir"]));
    await fireEvent.click(screen.getByRole("button", { name: t["ix.exportar.accion"] }));
    await waitFor(() => expect(d.exportar).toHaveBeenCalledWith("plan-1", { sobrescribir: true }));
  });
});

describe("Publicar (UI-SCR-021)", () => {
  const proyecto = {
    id: "p1",
    nombre: "Ventas",
    documentos: [
      { id: "a", ruta: "modelos/a.dbml", tipo: "dbml", pendiente: false },
      { id: "b", ruta: "modelos/b.dbml", tipo: "dbml", pendiente: false },
    ],
  };

  it("UI-TEST-056: un documento excluido por el perfil se ve marcado y no se puede seleccionar", async () => {
    const d = crearDoblesIntercambio();
    montar(Publicar, { puertos: d.puertos, proyecto });
    await fireEvent.change(await screen.findByLabelText(t["ix.publicar.perfil"]), { target: { value: "publico" } });
    const b = (await screen.findByLabelText("modelos/b.dbml")) as HTMLInputElement;
    await waitFor(() => expect(b.disabled).toBe(true));
    expect(b.checked).toBe(false);
    expect(screen.getByText(t["ix.publicar.excluido"])).toBeTruthy();
    expect((screen.getByLabelText("modelos/a.dbml") as HTMLInputElement).checked).toBe(true);
    expect((screen.getByLabelText(t["ix.publicar.fuente"]) as HTMLInputElement).disabled).toBe(true);
  });

  it("UI-TEST-055: avisa del texto ilegible y ofrece el mosaico; las páginas se ven antes de generar", async () => {
    const d = crearDoblesIntercambio();
    d.planificar.mockResolvedValue(
      plan({
        entradas: [{ documento: "consolidado", nombre: "Ventas", formato: "pdf", destino: "ventas.pdf", paginas: 4, existe: false }],
        avisos: [{ codigo: "EXP-TEXTO-ILEGIBLE", parametros: { pt: "4.2", umbral: "10" } }],
      }),
    );
    montar(Publicar, { puertos: d.puertos, proyecto });
    await fireEvent.click(await screen.findByLabelText("modelos/a.dbml"));
    await fireEvent.input(screen.getByLabelText(t["ix.exportar.destino"]), { target: { value: "C:/salida" } });
    expect((screen.getByRole("button", { name: t["ix.publicar.generar"] }) as HTMLButtonElement).disabled).toBe(true);
    await fireEvent.click(screen.getByRole("button", { name: t["ix.publicar.calcular"] }));
    expect(await screen.findByText(t["ix.aviso.ilegible"].replace("{pt}", "4.2").replace("{umbral}", "10"))).toBeTruthy();
    expect(screen.getAllByText(/4 páginas/).length).toBeGreaterThan(0);
    await fireEvent.click(screen.getByRole("button", { name: t["ix.aviso.usarMosaico"] }));
    expect((screen.getByLabelText(t["ix.publicar.modo"]) as HTMLSelectElement).value).toBe("mosaico");
    // Cambiar una opción invalida el plan: hay que calcularlo de nuevo.
    expect((screen.getByRole("button", { name: t["ix.publicar.generar"] }) as HTMLButtonElement).disabled).toBe(true);
  });

  it("un gráfico fallido exige confirmar el resultado incompleto antes de generar", async () => {
    const d = crearDoblesIntercambio();
    d.planificar.mockResolvedValue(plan({ entradas: [{ documento: "consolidado", nombre: "V", formato: "pdf", destino: "v.pdf", paginas: 3, existe: false }], incompletos: ["a"] }));
    montar(Publicar, { puertos: d.puertos, proyecto });
    await fireEvent.click(await screen.findByLabelText("modelos/a.dbml"));
    await fireEvent.input(screen.getByLabelText(t["ix.exportar.destino"]), { target: { value: "C:/salida" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.publicar.calcular"] }));
    const generar = (await screen.findByRole("button", { name: t["ix.publicar.generar"] })) as HTMLButtonElement;
    expect(generar.disabled).toBe(true);
    await fireEvent.click(screen.getByLabelText(t["ix.publicar.permitirIncompleto"]));
    expect(generar.disabled).toBe(false);
    await fireEvent.click(generar);
    await waitFor(() => expect(d.exportar).toHaveBeenCalledWith("plan-1", { permitirParcial: true, sobrescribir: false }));
  });
});

describe("Revisión de importación (UI-SCR-022)", () => {
  it("UI-TEST-057: un SQL ambiguo pregunta el dialecto, los errores salen en su línea y cancelar no crea nada", async () => {
    const d = crearDoblesIntercambio();
    const creados: string[] = [];
    montar(Revision, { puertos: d.puertos.importacion, onCreado: (id: string) => creados.push(id) });
    await fireEvent.input(screen.getByLabelText(t["ix.importar.archivo"]), { target: { value: "C:/datos/esquema.sql" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.importar.revisar"] }));
    expect(await screen.findByText(t["ix.importar.ambiguo"])).toBeTruthy();
    expect((screen.getByLabelText(t["ix.importar.dialecto"]) as HTMLSelectElement).value).toBe("postgresql");
    await fireEvent.click(screen.getByRole("button", { name: t["ix.importar.reanalizar"] }));
    expect(await screen.findByText(t["ix.importar.linea"].replace("{linea}", "4"))).toBeTruthy();
    expect(screen.getByText(t["ix.importar.linea"].replace("{linea}", "9"))).toBeTruthy();
    expect(screen.getByText(t["ix.importar.perdidas"].replace("{lista}", "trigger"))).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: t["comun.cancelar"] }));
    expect(d.confirmar).not.toHaveBeenCalled();
    expect(creados).toEqual([]);
  });

  it("Crear documento importa solo lo seleccionado y abre el documento nuevo", async () => {
    const d = crearDoblesIntercambio();
    const creados: string[] = [];
    montar(Revision, { puertos: d.puertos.importacion, onCreado: (id: string) => creados.push(id) });
    await fireEvent.input(screen.getByLabelText(t["ix.importar.archivo"]), { target: { value: "C:/datos/esquema.sql" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.importar.revisar"] }));
    await fireEvent.click(await screen.findByRole("button", { name: t["ix.importar.reanalizar"] }));
    await fireEvent.click(await screen.findByLabelText("tabla · pedidos"));
    await fireEvent.click(screen.getByRole("button", { name: t["ix.importar.crear"] }));
    await waitFor(() => expect(d.confirmar).toHaveBeenCalledWith("prop-1", ["t:clientes"]));
    expect(creados).toEqual(["doc-nuevo"]);
  });

  it("el modo restringido deshabilita la importación con su motivo", () => {
    const d = crearDoblesIntercambio();
    montar(Revision, { puertos: d.puertos.importacion, restringido: true, onCreado: () => {} });
    expect(screen.getByText(t["ix.importar.restringido"])).toBeTruthy();
    expect(screen.queryByRole("button", { name: t["ix.importar.revisar"] })).toBeNull();
  });
});
