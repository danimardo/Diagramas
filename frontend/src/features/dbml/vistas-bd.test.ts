// 014 T031 (RF-057a, RF-057b) · Vistas de la base en la escena y panel de linaje.
import { render, screen } from "@testing-library/svelte";
import { fireEvent } from "@testing-library/svelte";
import { describe, expect, it, vi } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { GrafoLinaje, VistaBaseDTO } from "../../shared/contratos-ingenieria";
import type { PuertosModelo } from "../../shared/puertos-modelo";
import { describir } from "../lienzo/extensiones";
import { Seleccion } from "../lienzo/seleccion.svelte";
import { EstadoDbml, type PuertosVistasBd } from "./estado.svelte";
import { construirEscena } from "./modelo";
import { registrarDbml } from "./niveles";
import PanelLinaje from "./PanelLinaje.svelte";

registrarDbml();

const g = { x: 0, y: 0, ancho: 240, alto: 56 };
function escena(): EscenaDTO {
  return {
    documentoId: "d",
    revision: 1,
    estado: "vigente",
    motor: { nombre: "dbml", version: "1" },
    elementos: [
      { id: "tabla:ventas.pedidos", tipo: "tabla", geometria: g, etiqueta: "pedidos" },
      { id: "columna:ventas.pedidos.importe", tipo: "columna", geometria: g, etiqueta: "importe", padre: "tabla:ventas.pedidos" },
      { id: "tabla:ventas.clientes", tipo: "tabla", geometria: { ...g, x: 300 }, etiqueta: "clientes" },
    ],
    relaciones: [],
    limites: { x: 0, y: 0, ancho: 540, alto: 56 },
  };
}

const resumen: VistaBaseDTO = {
  id: "vista:ventas.resumen",
  esquema: "ventas",
  nombre: "resumen",
  materializada: false,
  columnas: [{ id: "columna:ventas.resumen.total", nombre: "total", tipo: "numeric" }],
  dependeDe: ["tabla:ventas.pedidos"],
};
const deResumen: VistaBaseDTO = { ...resumen, id: "vista-materializada:ventas.sobre", nombre: "sobre", materializada: true, columnas: [], dependeDe: ["vista:ventas.resumen"] };
const vistas = [resumen, deResumen];
const opciones = { previsualizadas: new Set<string>(), extras: [] };

describe("vistas de la base en la escena", () => {
  it("añade cada vista con sus columnas, a la derecha de las tablas, unida a lo que depende", () => {
    const e = construirEscena(escena(), { ...opciones, tablas: null, vistasBd: vistas });
    const v = e.elementos.find((x) => x.id === resumen.id)!;
    expect(v).toMatchObject({ tipo: "vista", etiqueta: "ventas.resumen" });
    expect(v.geometria.x).toBeGreaterThan(540);
    expect(e.elementos.find((x) => x.id === "columna:ventas.resumen.total")).toMatchObject({ tipo: "columna", padre: resumen.id, etiqueta: "total: numeric" });
    const otra = e.elementos.find((x) => x.id === deResumen.id)!;
    expect(otra.geometria.y).toBeGreaterThanOrEqual(v.geometria.y + v.geometria.alto);
    expect(e.relaciones.map((r) => [r.tipo, r.origen, r.destino])).toEqual([
      ["vista-bd", resumen.id, "tabla:ventas.pedidos"],
      ["vista-bd", deResumen.id, resumen.id],
    ]);
  });

  it("en una vista de trabajo solo aparecen las que dependen, directa o indirectamente, de algo visible", () => {
    const sin = construirEscena(escena(), { ...opciones, tablas: ["tabla:ventas.clientes"], vistasBd: vistas });
    expect(sin.elementos.some((x) => x.tipo === "vista")).toBe(false);
    const con = construirEscena(escena(), { ...opciones, tablas: ["tabla:ventas.pedidos"], vistasBd: vistas });
    expect(con.elementos.filter((x) => x.tipo === "vista")).toHaveLength(2);
  });

  it("el nodo se describe como vista con sus columnas", () => {
    const e = construirEscena(escena(), { ...opciones, tablas: null, vistasBd: vistas });
    const v = e.elementos.find((x) => x.id === resumen.id)!;
    const hijos = e.elementos.filter((x) => x.padre === v.id);
    expect(describir("dbml", v, hijos, { nivel: "completo", extra: "Vista de la base de datos" })).toMatchObject({
      titulo: "ventas.resumen",
      subtitulo: "Vista de la base de datos",
      lineas: ["total: numeric"],
    });
  });
});

const GRAFO: GrafoLinaje = {
  nodos: [
    { id: "columna:ventas.resumen.total", nivel: 0 },
    { id: "columna:ventas.pedidos.importe", nivel: 1 },
    { id: "tabla:ventas.clientes", nivel: 1 },
  ],
  aristas: [
    { origen: "columna:ventas.pedidos.importe", destino: "columna:ventas.resumen.total", transformacion: "agregacion" },
    { origen: "tabla:ventas.clientes", destino: "columna:ventas.resumen.total", transformacion: "indeterminado" },
  ],
};

function montar(ingenieria: PuertosVistasBd) {
  const seleccion = new Seleccion();
  const dbml = new EstadoDbml({ sugerencias: async () => [], logicas: async () => [], detalle: async () => [], vistas: async () => [] } as unknown as PuertosModelo, "d", seleccion, ingenieria);
  return { dbml, seleccion };
}

describe("estado y panel de linaje", () => {
  it("carga las vistas con la escena y las oculta a petición", async () => {
    const vistasBase = vi.fn(async () => vistas);
    const { dbml } = montar({ vistasBase, linaje: async () => GRAFO });
    await dbml.cargar(escena());
    expect(vistasBase).toHaveBeenCalledWith("d");
    expect(dbml.escenaVista!.elementos.filter((e) => e.tipo === "vista")).toHaveLength(2);
    dbml.ocultarVistasBd = true;
    expect(dbml.escenaVista!.elementos.some((e) => e.tipo === "vista")).toBe(false);
  });

  it("sin importación o con fallo del servicio el diagrama sigue sin vistas", async () => {
    const { dbml } = montar({ vistasBase: async () => Promise.reject(new Error("x")), linaje: async () => GRAFO });
    await dbml.cargar(escena());
    expect(dbml.vistasBd).toEqual([]);
    expect(dbml.error).toBeNull();
  });

  it("lista los enlaces por nivel, marca los inciertos y resalta la cadena", async () => {
    const linaje = vi.fn(async () => GRAFO);
    const { dbml } = montar({ vistasBase: async () => vistas, linaje });
    await dbml.cargar(escena());
    render(Proveedor, { props: { componente: PanelLinaje, props: { dbml, elemento: "columna:ventas.resumen.total" } } as never });
    await fireEvent.click(screen.getByRole("button", { name: "Ver linaje" }));
    expect(linaje).toHaveBeenCalledWith("d", "columna:ventas.resumen.total", "ascendente", -1);
    expect(await screen.findByText(/ventas\.pedidos\.importe → ventas\.resumen\.total · Agregación/)).toBeTruthy();
    expect(screen.getByText(/ventas\.clientes → ventas\.resumen\.total · Indeterminada \(incierto\)/)).toBeTruthy();
    expect(dbml.decoraciones.nodos.get("tabla:ventas.pedidos")?.resaltado).toBe(true);
    await fireEvent.click(screen.getByRole("button", { name: "Cerrar linaje" }));
    expect(dbml.decoraciones.nodos.get("tabla:ventas.pedidos")?.resaltado).toBeUndefined();
  });
});
