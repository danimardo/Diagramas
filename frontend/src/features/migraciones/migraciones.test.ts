// 015 T022/T023 · La pantalla envía la base de tres bandas (RF-060) y deja
// elegir vistas guardadas (RF-062a, CA-062b).
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import { crearDobles } from "./dobles";
import PantallaMigracion from "./PantallaMigracion.svelte";

afterEach(() => document.body.replaceChildren());

function montar(extra: Record<string, unknown> = {}) {
  const dobles = crearDobles();
  render(Proveedor, {
    props: {
      componente: PantallaMigracion,
      props: {
        puertos: dobles.puertos,
        proyectoId: "p1",
        documentos: [{ id: "d1", nombre: "modelo.dbml" }],
        conexiones: [{ id: "c1", nombre: "Ventas", motor: "postgres" }],
        dialogos: { elegirArchivo: async () => null, elegirCarpeta: async () => null, elegirDestino: async () => "C:/informe.txt" },
        listarVistas: async () => [
          { id: "v1", nombre: "Pedidos" },
          { id: "v2", nombre: "Pagos" },
        ],
        ...extra,
      },
    },
  });
  return dobles;
}
const elegir = (etiqueta: string | RegExp, valor: string) => fireEvent.change(screen.getByLabelText(etiqueta), { target: { value: valor } });

describe("comparar con una conexión (013, CA-CONEX-05)", () => {
  it("pide paso antes de conectar y no lee si la persona cancela", async () => {
    const pedidas: string[] = [];
    let permitir = false;
    montar({ antesDeConectar: async (id: string) => (pedidas.push(id), permitir) });
    await elegir("Estado actual (a actualizar)", "conexion:c1");
    await fireEvent.click(screen.getByRole("button", { name: "Comparar" }));
    await waitFor(() => expect(pedidas).toEqual(["c1"]));
    expect(screen.queryByRole("button", { name: "Preparar migración" })).toBeNull();
    permitir = true;
    await fireEvent.click(screen.getByRole("button", { name: "Comparar" }));
    await waitFor(() => expect(screen.getByRole("button", { name: "Preparar migración" })).toBeDefined());
  });
});

describe("comparación a tres bandas", () => {
  it("sin marcar la importación compara dos lados y permite preparar la migración", async () => {
    const dobles = montar();
    await elegir("Estado actual (a actualizar)", "conexion:c1");
    await fireEvent.click(screen.getByRole("button", { name: "Comparar" }));
    await waitFor(() => expect(screen.getByRole("button", { name: "Preparar migración" })).toBeDefined());
    expect(dobles.bases).toEqual([undefined]);
  });

  it("indica qué no se compara frente a un modelo DBML", async () => {
    montar();
    await elegir("Estado actual (a actualizar)", "conexion:c1");
    await fireEvent.click(screen.getByRole("button", { name: "Comparar" }));
    const lista = await screen.findByRole("list", { name: /No se compara/ });
    expect(lista.textContent).toContain("Vistas, rutinas, disparadores y secuencias");
    expect(lista.textContent).toContain("Índices que el modelo no escribe");
  });

  it("con la importación muestra quién cambió, resuelve en selección múltiple y resume antes de preparar", async () => {
    const dobles = montar();
    await elegir("Estado actual (a actualizar)", "conexion:c1");
    await fireEvent.click(screen.getByLabelText("Comparar también con la importación original"));
    await fireEvent.click(screen.getByRole("button", { name: "Comparar" }));
    const conflictos = await screen.findByRole("list", { name: "Conflictos" });
    expect(dobles.bases).toEqual(["importacion"]);
    expect(conflictos.textContent).toContain("varchar(100)");
    expect(screen.getByRole("list", { name: "Lista de diferencias" }).textContent).toContain("remoto");
    const resumen = screen.getByRole("region", { name: "Resumen antes de preparar" });
    const grupo = (n: RegExp) => within(resumen).getByRole("list", { name: n }).textContent;
    expect(grupo(/Solo actualizan el modelo/)).toContain("public.remota");
    expect(grupo(/Pendientes/)).toContain("public.t.a");
    for (const casilla of within(conflictos).getAllByRole("checkbox")) await fireEvent.click(casilla);
    await fireEvent.click(within(screen.getByRole("group", { name: "Seleccionados: 2" })).getByRole("button", { name: "Usar remoto" }));
    await waitFor(() => expect(within(conflictos).getAllByText("Valor remoto")).toHaveLength(2));
    expect(grupo(/Solo actualizan el modelo/)).toContain("public.t.b");
    expect(within(resumen).queryByRole("list", { name: /Pendientes/ })).toBeNull();
    await fireEvent.click(screen.getByRole("button", { name: "Preparar migración" }));
    await waitFor(() => expect(screen.getByRole("button", { name: "Simular" })).toBeDefined());
  });
});

describe("actualizar el modelo (RF-060b, UI-TEST-095)", () => {
  async function comparada() {
    const dobles = montar();
    await elegir("Estado actual (a actualizar)", "conexion:c1");
    await fireEvent.click(screen.getByLabelText("Comparar también con la importación original"));
    await fireEvent.click(screen.getByRole("button", { name: "Comparar" }));
    await waitFor(() => expect(screen.getByRole("button", { name: "Actualizar el modelo" })).toBeDefined());
    return dobles;
  }

  it("muestra antes y después y la lista manual, y cancelar no escribe", async () => {
    const dobles = await comparada();
    await fireEvent.click(screen.getByRole("button", { name: "Actualizar el modelo" }));
    const panel = await screen.findByRole("region", { name: "Cambios en el modelo" });
    expect(document.activeElement?.textContent).toBe("Cambios en el modelo");
    expect(panel.textContent).toContain("importe numeric(10,2)");
    expect(panel.textContent).toContain("importe numeric(12,2)");
    expect(within(panel).getByRole("list", { name: "Hay que hacerlo a mano (1)" }).textContent).toContain("ha cambiado la clave primaria");
    await fireEvent.click(within(panel).getByRole("button", { name: "Cancelar" }));
    await waitFor(() => expect(screen.queryByRole("region", { name: "Cambios en el modelo" })).toBeNull());
    expect(dobles.modelo).toEqual(["descartar"]);
    expect(document.activeElement?.textContent?.trim()).toBe("Actualizar el modelo");
  });

  it("aplica al confirmar, permite deshacer y pide comparar de nuevo antes de preparar", async () => {
    const dobles = await comparada();
    await fireEvent.click(screen.getByRole("button", { name: "Actualizar el modelo" }));
    await fireEvent.click(await screen.findByRole("button", { name: "Aplicar al modelo" }));
    await waitFor(() => expect(screen.getByRole("status", { name: "Actualización del modelo" }).textContent).toContain("Modelo actualizado"));
    expect(dobles.modelo).toEqual(["aplicar"]);
    const preparar = screen.getByRole("button", { name: "Preparar migración" }) as HTMLButtonElement;
    expect(preparar.disabled).toBe(true);
    await fireEvent.click(screen.getByRole("button", { name: "Deshacer la actualización" }));
    await waitFor(() => expect(dobles.modelo).toEqual(["aplicar", "deshacer"]));
    await fireEvent.click(screen.getByRole("button", { name: "Comparar de nuevo" }));
    await waitFor(() => expect((screen.getByRole("button", { name: "Preparar migración" }) as HTMLButtonElement).disabled).toBe(false));
    expect(dobles.bases).toEqual(["importacion", "importacion"]);
  });

  it("explica por qué no puede actualizar y deja reintentar", async () => {
    const dobles = await comparada();
    dobles.fallarModelo("CMP-MODELO-CERRADO");
    await fireEvent.click(screen.getByRole("button", { name: "Actualizar el modelo" }));
    await waitFor(() => expect(screen.getByRole("alert").textContent).toContain("Abre el modelo"));
    dobles.fallarModelo(null);
    await fireEvent.click(screen.getByRole("button", { name: "Actualizar el modelo" }));
    expect(await screen.findByRole("region", { name: "Cambios en el modelo" })).toBeDefined();
  });
});

describe("comparación de vistas guardadas", () => {
  it("no presenta como baja lo filtrado y exporta el informe", async () => {
    const dobles = montar();
    const comparar = await screen.findByRole("button", { name: "Comparar vistas" });
    await waitFor(() => expect(screen.getByLabelText("Vista A").children).toHaveLength(3));
    expect(comparar).toHaveProperty("disabled", true);
    await elegir("Vista A", "v1");
    await elegir("Vista B", "v2");
    await fireEvent.click(comparar);
    expect((await screen.findByRole("list", { name: /Fuera de una vista/ })).textContent).toContain("public.clientes");
    expect(screen.getByRole("list", { name: /causa sin confirmar/ }).textContent).toContain("public.pagos");
    await fireEvent.click(screen.getByRole("button", { name: "Exportar informe" }));
    await waitFor(() => expect(dobles.informes).toEqual(["C:/informe.txt"]));
  });
});

describe("comparaciones guardadas (RF-062j)", () => {
  it("guarda con nombre y reabre en solo consulta, con lista y gráfico", async () => {
    montar();
    await elegir("Estado actual (a actualizar)", "conexion:c1");
    await fireEvent.click(screen.getByRole("button", { name: "Comparar" }));
    const guardar = await screen.findByRole("button", { name: "Guardar comparación" });
    expect(guardar).toHaveProperty("disabled", true);
    await fireEvent.input(screen.getByLabelText("Nombre de la comparación"), { target: { value: "Antes de publicar" } });
    await fireEvent.click(guardar);
    const lista = await screen.findByRole("list", { name: "Comparaciones guardadas" });
    await fireEvent.click(within(lista).getByRole("button", { name: /Antes de publicar/ }));
    expect((await screen.findByText(/Solo consulta/)).textContent).toContain("Antes de publicar");
    expect((await screen.findByRole("list", { name: "Lista de diferencias" })).textContent).toContain("viejo");
    expect(screen.getByRole("group", { name: "Gráfico en paralelo" })).toBeDefined();
    expect(screen.queryByRole("button", { name: "Preparar migración" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Vincular" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Guardar comparación" })).toBeNull();
  });
});
