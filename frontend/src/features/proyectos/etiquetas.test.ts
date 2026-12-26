// 011 RF-034 · Etiquetas en las propiedades del documento, desde el explorador.
import { fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import { FalloDominio } from "../../shared/puertos";
import ArnesExplorador from "./ArnesExplorador.svelte";

const t = CATALOGOS.es;
afterEach(() => document.body.replaceChildren());

function montar(soloLectura = false) {
  const proyecto = { id: "p1", nombre: "Ventas", paquete: false, soloLectura, ajeno: false, copia: false, documentos: [{ id: "d1", ruta: "modelos/a.dbml", tipo: "dbml", vinculado: false, pendiente: false, etiquetas: ["interno"] }] };
  const etiquetar = vi.fn(async (_p: string, _d: string, _e: string[]) => {});
  const espacio = { proyectos: [proyecto], documentos: [], documento: () => undefined, activo: undefined, guardarProyecto: () => {}, etiquetar };
  const vistas = { abierto: () => false, de: () => ({ estado: "sin-cargar", vistas: [] }), alternar: async () => {} };
  render(ArnesExplorador, { props: { espacio: espacio as never, vistas: vistas as never, gestion: undefined as never } });
  return { etiquetar };
}

const abrirPropiedades = () => fireEvent.click(screen.getByRole("button", { name: t["explorador.documento.propiedades"].replace("{nombre}", "a.dbml") }));
const campo = () => screen.getByLabelText(t["documento.etiquetas"]) as HTMLInputElement;

describe("Explorador · propiedades del documento", () => {
  it("muestra las etiquetas y guarda las nuevas separadas por comas", async () => {
    const { etiquetar } = montar();
    await abrirPropiedades();
    expect(campo().value).toBe("interno");
    await fireEvent.input(campo(), { target: { value: " cliente, facturación ,, " } });
    await fireEvent.click(screen.getByRole("button", { name: t["documento.etiquetas.guardar"] }));
    await waitFor(() => expect(etiquetar).toHaveBeenCalledWith("p1", "d1", ["cliente", "facturación"]));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("Alt+Intro sobre el documento abre las propiedades", async () => {
    montar();
    await fireEvent.keyDown(document.querySelector('[data-fila="d:d1"]')!, { key: "Enter", altKey: true });
    expect(await screen.findByRole("dialog")).toBeTruthy();
  });

  it("un rechazo se muestra y el diálogo sigue abierto", async () => {
    const { etiquetar } = montar();
    etiquetar.mockRejectedValue(new FalloDominio({ codigo: "PRY-ETIQUETA-NO-VALIDA" }));
    await abrirPropiedades();
    await fireEvent.click(screen.getByRole("button", { name: t["documento.etiquetas.guardar"] }));
    expect((await screen.findByRole("alert")).textContent).toContain(t["error.PRY-ETIQUETA-NO-VALIDA" as keyof typeof t]);
    expect(screen.getByRole("dialog")).toBeTruthy();
  });

  it("en solo lectura no se puede guardar", async () => {
    montar(true);
    await abrirPropiedades();
    expect(campo().disabled).toBe(true);
    expect((screen.getByRole("button", { name: t["documento.etiquetas.guardar"] }) as HTMLButtonElement).disabled).toBe(true);
  });
});
