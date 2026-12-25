// 013 T036 (RF-CONEX-02a, UI-DEC-026) · Gestión de las categorías de entorno.
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import { FalloDominio } from "../../shared/puertos";
import DialogoCategorias from "./DialogoCategorias.svelte";
import { crearDoblesConexiones } from "./dobles";
import { EstadoConexiones } from "./estado.svelte";

afterEach(() => document.body.replaceChildren());
const es = CATALOGOS.es;

async function montar() {
  const d = crearDoblesConexiones();
  const estado = new EstadoConexiones(d.puertos);
  await estado.cargar("");
  render(Proveedor, { props: { componente: DialogoCategorias, props: { open: true, estado, puertos: d.puertos } } as never });
  return { d, estado };
}
const campo = (nombre: string) => screen.getByLabelText(nombre, { exact: false }) as HTMLInputElement;

describe("categorías de entorno", () => {
  it("crea una con su clase y avisa de un color no válido", async () => {
    const { d, estado } = await montar();
    await fireEvent.click(screen.getByRole("button", { name: es["cx.cat.nueva"] }));
    await fireEvent.input(campo(es["cx.cat.nombre"]), { target: { value: "Ensayo" } });
    await fireEvent.input(campo(es["cx.cat.etiqueta"]), { target: { value: "ENS" } });
    await fireEvent.input(campo(es["cx.cat.color"]), { target: { value: "rojo" } });
    const guardar = screen.getByRole("button", { name: es["cx.cat.guardar"] }) as HTMLButtonElement;
    expect(guardar.disabled).toBe(true);
    await fireEvent.input(campo(es["cx.cat.color"]), { target: { value: "#336699" } });
    await fireEvent.change(campo(es["cx.cat.clase"]), { target: { value: "produccion" } });
    await fireEvent.click(guardar);
    await waitFor(() => expect(estado.categorias.some((c) => c.nombre === "Ensayo")).toBe(true));
    expect(d.categorias.at(-1)).toMatchObject({ nombre: "Ensayo", etiqueta: "ENS", color: "#336699", clase: "produccion" });
  });

  it("personaliza sin permitir cambiar la clase", async () => {
    const { d } = await montar();
    await fireEvent.click(screen.getByRole("button", { name: es["cx.cat.editarNombre"].replace("{nombre}", "Producción") }));
    expect(screen.queryByLabelText(es["cx.cat.clase"])).toBeNull();
    await fireEvent.input(campo(es["cx.cat.nombre"]), { target: { value: "Real" } });
    await fireEvent.click(screen.getByRole("button", { name: es["cx.cat.guardar"] }));
    await waitFor(() => expect(d.categorias.find((c) => c.id === "produccion")).toMatchObject({ nombre: "Real", clase: "produccion" }));
  });

  it("borrar pide confirmación; una en uso se explica y no se borra", async () => {
    const { d } = await montar();
    const nombre = es["cx.cat.borrarNombre"].replace("{nombre}", "Pruebas");
    await fireEvent.click(screen.getByRole("button", { name: nombre }));
    const real = d.puertos.borrarCategoria;
    d.puertos.borrarCategoria = async () => {
      throw new FalloDominio({ codigo: "CON-CATEGORIA-EN-USO" } as never);
    };
    await fireEvent.click(within(screen.getByRole("group", { name: es["cx.cat.confirmar"].replace("{nombre}", "Pruebas") })).getByRole("button", { name: es["cx.borrar"] }));
    expect((await screen.findByRole("alert")).textContent).toContain(es["cx.error.CON-CATEGORIA-EN-USO"]);
    expect(d.categorias.some((c) => c.id === "pruebas")).toBe(true);
    d.puertos.borrarCategoria = real;
    await fireEvent.click(screen.getByRole("button", { name: nombre }));
    await fireEvent.click(within(screen.getByRole("group", { name: es["cx.cat.confirmar"].replace("{nombre}", "Pruebas") })).getByRole("button", { name: es["cx.borrar"] }));
    await waitFor(() => expect(d.categorias.some((c) => c.id === "pruebas")).toBe(false));
  });
});
