// 005 · T013: modelo y árbol de la vista estructurada (RF-105).
import { fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import type { EscenaDTO } from "../../shared/contratos-escena";
import { Seleccion } from "../lienzo/seleccion.svelte";
import Estructura from "./Estructura.svelte";
import { aplanar, construirArbol, construirEstructura, mapaDePadres, modoDe } from "./modelo";

const g = { x: 0, y: 0, ancho: 1, alto: 1 };
const escena: EscenaDTO = {
  documentoId: "d", revision: 1, estado: "vigente", motor: { nombre: "p", version: "1" },
  elementos: [
    { id: "tabla:pedidos", tipo: "tabla", geometria: g, etiqueta: "pedidos" },
    { id: "columna:pedidos.cliente_id", tipo: "columna", geometria: g, etiqueta: "cliente_id", padre: "tabla:pedidos" },
    { id: "tabla:clientes", tipo: "tabla", geometria: g, etiqueta: "clientes" },
    { id: "columna:clientes.id", tipo: "columna", geometria: g, etiqueta: "clientes.id", padre: "tabla:clientes" },
  ],
  relaciones: [
    { id: "rel:1", tipo: "fisica", origen: "columna:pedidos.cliente_id", destino: "columna:clientes.id", puntos: [], cardinalidad: "N:1" },
    { id: "rel:2", tipo: "fisica", origen: "tabla:clientes", destino: "tabla:pedidos", puntos: [] },
  ],
  limites: g,
};

describe("construirEstructura", () => {
  it("lista los elementos de primer nivel ordenados y cuelga cada relación de la raíz de su origen", () => {
    const e = construirEstructura(escena);
    expect(e.map((x) => x.etiqueta)).toEqual(["clientes", "pedidos"]);
    expect(e.find((x) => x.id === "tabla:pedidos")?.relaciones).toEqual([
      { id: "rel:1", origen: "cliente_id", destino: "clientes.id", cardinalidad: "N:1", tipo: "fisica" },
    ]);
    expect(e.find((x) => x.id === "tabla:clientes")?.relaciones.map((r) => r.id)).toEqual(["rel:2"]);
  });
});

describe("Estructura", () => {
  function pintar(sel = new Seleccion()) {
    render(Proveedor, { props: { componente: Estructura, props: { escena, seleccion: sel } } });
    return sel;
  }

  it("expone un árbol con nivel, posición y estado expandido", () => {
    pintar();
    const items = screen.getAllByRole("treeitem");
    expect(items).toHaveLength(2);
    expect(items[0]).toHaveAttribute("aria-level", "1");
    expect(items[0]).toHaveAttribute("aria-expanded", "false");
    expect(items[1]).toHaveAttribute("aria-posinset", "2");
  });

  it("con flechas se recorre, se expande y la relación se lee con extremos y cardinalidad", async () => {
    pintar();
    const pedidos = screen.getByRole("treeitem", { name: /pedidos/ });
    pedidos.focus();
    await fireEvent.keyDown(pedidos, { key: "ArrowRight" });
    const rel = await screen.findByRole("treeitem", { name: "cliente_id → clientes.id, muchos a uno" });
    expect(rel).toHaveAttribute("aria-level", "2");
    await fireEvent.keyDown(pedidos, { key: "ArrowRight" });
    expect(rel).toHaveFocus();
  });

  it("Intro selecciona y pide revelar en el lienzo; la selección se refleja en aria-selected", async () => {
    const sel = pintar();
    const pedidos = screen.getByRole("treeitem", { name: /pedidos/ });
    await fireEvent.keyDown(pedidos, { key: "ArrowRight" });
    const rel = await screen.findByRole("treeitem", { name: /cliente_id →/ });
    await fireEvent.keyDown(rel, { key: "Enter" });
    expect(sel.ids).toEqual(["rel:1"]);
    expect(sel.revelar?.id).toBe("rel:1");
    expect(rel).toHaveAttribute("aria-selected", "true");
  });

  it("sin elementos muestra el estado vacío", () => {
    render(Proveedor, { props: { componente: Estructura, props: { escena: null, seleccion: new Seleccion() } } });
    expect(screen.getByText("No hay elementos que mostrar.")).toBeInTheDocument();
  });
});

// 008 (UI-SPEC) · Procesos › carriles › elementos › flujos, en orden de recorrido.
const el = (id: string, tipo: string, etiqueta: string, padre?: string) => ({ id, tipo, geometria: g, etiqueta, ...(padre ? { padre } : {}) });
const flujo = (id: string, origen: string, destino: string, tipo = "flujo-secuencia") => ({ id, tipo, origen, destino, puntos: [] });

const bpmn: EscenaDTO = {
  documentoId: "d", revision: 1, estado: "vigente", motor: { nombre: "bpmn", version: "1" },
  elementos: [
    el("proceso:p1", "proceso", "Pedido"),
    el("carril:ventas", "carril", "Ventas", "proceso:p1"),
    el("carril:almacen", "carril", "Almacén", "proceso:p1"),
    // Fuera de orden a propósito: el árbol sigue el recorrido de los flujos.
    el("nodo:fin", "evento-fin", "Fin", "carril:almacen"),
    el("nodo:enviar", "tarea", "Enviar", "carril:almacen"),
    el("nodo:ok", "compuerta-exclusiva", "¿Hay stock?", "carril:ventas"),
    el("nodo:inicio", "evento-inicio", "Inicio", "carril:ventas"),
  ],
  relaciones: [
    flujo("flujo:1", "nodo:inicio", "nodo:ok"),
    flujo("flujo:2", "nodo:ok", "nodo:enviar"),
    flujo("flujo:3", "nodo:enviar", "nodo:fin"),
  ],
  limites: g,
};

describe("modoDe y construirArbol (008)", () => {
  it("solo BPMN usa la jerarquía; los demás lenguajes conservan la lista", () => {
    expect(modoDe("bpmn")).toBe("jerarquia");
    for (const l of ["dbml", "mermaid", "secuencias", undefined]) expect(modoDe(l)).toBe("lista");
    expect(construirArbol(escena, "lista").map((n) => n.id)).toEqual(["tabla:clientes", "tabla:pedidos"]);
  });

  it("anida procesos › carriles › elementos y cuelga cada flujo de su origen", () => {
    const [proceso, ...resto] = construirArbol(bpmn, "jerarquia");
    expect(resto).toEqual([]);
    expect(proceso?.id).toBe("proceso:p1");
    expect(proceso?.hijos.map((c) => c.id)).toEqual(["carril:ventas", "carril:almacen"]);
    const ventas = proceso?.hijos[0];
    // Orden de recorrido: Inicio antes que la compuerta, aunque la escena los traiga al revés.
    expect(ventas?.hijos.map((c) => c.id)).toEqual(["nodo:inicio", "nodo:ok", ]);
    expect(ventas?.nElementos).toBe(2);
    const inicio = ventas?.hijos[0];
    expect(inicio?.hijos.map((c) => [c.id, c.clase, c.origen, c.destino])).toEqual([["flujo:1", "relacion", "Inicio", "¿Hay stock?"]]);
    const almacen = proceso?.hijos[1];
    expect(almacen?.hijos.map((c) => c.id)).toEqual(["nodo:enviar", "nodo:fin"]);
  });

  it("aplana solo lo visible con nivel, posición y tamaño del grupo", () => {
    const raices = construirArbol(bpmn, "jerarquia");
    const cerrado = aplanar(raices, () => false);
    expect(cerrado.map((f) => f.nodo.id)).toEqual(["proceso:p1"]);
    const abiertos = new Set(["proceso:p1", "carril:ventas"]);
    const filas = aplanar(raices, (n) => abiertos.has(n.id));
    expect(filas.map((f) => [f.nodo.id, f.nivel, f.posicion, f.hermanos])).toEqual([
      ["proceso:p1", 1, 1, 1],
      ["carril:ventas", 2, 1, 2],
      ["nodo:inicio", 3, 1, 2],
      ["nodo:ok", 3, 2, 2],
      ["carril:almacen", 2, 2, 2],
    ]);
    expect(filas[2]?.padre).toBe("carril:ventas");
  });

  it("mapaDePadres permite abrir los antecesores de un elemento", () => {
    const padres = mapaDePadres(construirArbol(bpmn, "jerarquia"));
    expect(padres.get("flujo:3")).toBe("nodo:enviar");
    expect(padres.get("nodo:enviar")).toBe("carril:almacen");
    expect(padres.get("proceso:p1")).toBeNull();
  });

  it("tolera un padre inexistente y un ciclo de padres sin colgarse", () => {
    const rara: EscenaDTO = { ...bpmn, elementos: [el("a", "tarea", "A", "b"), el("b", "tarea", "B", "a"), el("c", "tarea", "C", "no-existe")], relaciones: [flujo("f", "no-existe", "a")] };
    const r = construirArbol(rara, "jerarquia");
    expect(r.map((n) => n.id).sort()).toEqual(["a", "b", "c", "f"]);
    expect(aplanar(r, () => true).length).toBe(4);
  });

  it("construye 5.000 elementos y los aplana en un tiempo razonable", () => {
    const elementos = [el("proceso:p", "proceso", "P"), ...Array.from({ length: 50 }, (_, i) => el(`carril:${i}`, "carril", `C${i}`, "proceso:p"))];
    const relaciones = [];
    for (let i = 0; i < 4950; i++) {
      elementos.push(el(`nodo:${i}`, "tarea", `T${i}`, `carril:${i % 50}`));
      if (i > 0) relaciones.push(flujo(`flujo:${i}`, `nodo:${i - 1}`, `nodo:${i}`));
    }
    const grande: EscenaDTO = { ...bpmn, elementos, relaciones };
    const t0 = performance.now();
    const raices = construirArbol(grande, "jerarquia");
    const filas = aplanar(raices, () => true);
    expect(performance.now() - t0).toBeLessThan(2000);
    expect(filas.length).toBe(1 + 50 + 4950 + 4949);
  });
});

describe("Estructura de BPMN (árbol jerárquico, 008)", () => {
  function pintarBpmn(esc: EscenaDTO = bpmn, sel = new Seleccion()) {
    render(Proveedor, { props: { componente: Estructura, props: { escena: esc, seleccion: sel, lenguaje: "bpmn" } } });
    return sel;
  }
  const item = (nombre: RegExp | string) => screen.getByRole("treeitem", { name: nombre });

  it("muestra procesos y carriles abiertos, con tipo, nombre, nivel, posición y estado", () => {
    pintarBpmn();
    expect(screen.getByRole("tree", { name: "Estructura del diagrama" })).toBeInTheDocument();
    const filas = screen.getAllByRole("treeitem");
    expect(filas.map((f) => f.textContent?.trim())).toEqual(["Proceso Pedido, 2 elementos", "Carril Ventas, 2 elementos", "Carril Almacén, 2 elementos"]);
    expect(filas[0]).toHaveAttribute("aria-level", "1");
    expect(filas[0]).toHaveAttribute("aria-expanded", "true");
    expect(filas[1]).toHaveAttribute("aria-level", "2");
    expect(filas[1]).toHaveAttribute("aria-expanded", "false");
    expect(filas[2]).toHaveAttribute("aria-posinset", "2");
    expect(filas[2]).toHaveAttribute("aria-setsize", "2");
  });

  it("con las flechas se abre y se cierra, se baja al primer hijo y se vuelve al padre", async () => {
    pintarBpmn();
    const ventas = item(/^Carril Ventas/);
    ventas.focus();
    await fireEvent.keyDown(ventas, { key: "ArrowRight" });
    expect(ventas).toHaveAttribute("aria-expanded", "true");
    const inicio = await screen.findByRole("treeitem", { name: /^Evento de inicio Inicio, 1 flujos?/ });
    expect(inicio).toHaveAttribute("aria-level", "3");
    await fireEvent.keyDown(ventas, { key: "ArrowRight" });
    expect(inicio).toHaveFocus();
    await fireEvent.keyDown(inicio, { key: "ArrowRight" });
    const flujo1 = await screen.findByRole("treeitem", { name: "Flujo de secuencia: Inicio → ¿Hay stock?" });
    expect(flujo1).toHaveAttribute("aria-level", "4");
    await fireEvent.keyDown(flujo1, { key: "ArrowLeft" });
    expect(inicio).toHaveFocus();
    await fireEvent.keyDown(inicio, { key: "ArrowLeft" });
    expect(inicio).toHaveAttribute("aria-expanded", "false");
    await fireEvent.keyDown(inicio, { key: "ArrowLeft" });
    expect(ventas).toHaveFocus();
    await fireEvent.keyDown(ventas, { key: "ArrowLeft" });
    expect(ventas).toHaveAttribute("aria-expanded", "false");
  });

  it("Inicio y Fin saltan al primero y al último elemento visible", async () => {
    pintarBpmn();
    const almacen = item(/^Carril Almacén/);
    almacen.focus();
    await fireEvent.keyDown(almacen, { key: "Home" });
    expect(item(/^Proceso Pedido/)).toHaveFocus();
    await fireEvent.keyDown(item(/^Proceso Pedido/), { key: "End" });
    expect(almacen).toHaveFocus();
  });

  it("Intro selecciona en el lienzo y la selección del lienzo abre los antecesores y se refleja en el árbol", async () => {
    const sel = pintarBpmn();
    const ventas = item(/^Carril Ventas/);
    await fireEvent.keyDown(ventas, { key: "Enter" });
    expect(sel.ids).toEqual(["carril:ventas"]);
    expect(sel.revelar?.id).toBe("carril:ventas");
    expect(ventas).toHaveAttribute("aria-selected", "true");
    // Selección hecha en el lienzo: el árbol abre carril y se muestra el elemento.
    sel.fijar(["nodo:fin"]);
    const fin = await screen.findByRole("treeitem", { name: /^Evento de fin Fin/ });
    expect(fin).toHaveAttribute("aria-selected", "true");
    expect(item(/^Carril Almacén/)).toHaveAttribute("aria-expanded", "true");
    expect(ventas).toHaveAttribute("aria-selected", "false");
  });

  it("un solo elemento del árbol está en el orden de tabulación (el seleccionado o el primero)", async () => {
    const sel = pintarBpmn();
    expect(screen.getAllByRole("treeitem").filter((f) => f.getAttribute("tabindex") === "0")).toHaveLength(1);
    sel.fijar(["nodo:fin"]);
    const fin = await screen.findByRole("treeitem", { name: /^Evento de fin Fin/ });
    expect(fin).toHaveAttribute("tabindex", "0");
    expect(screen.getAllByRole("treeitem").filter((f) => f.getAttribute("tabindex") === "0")).toHaveLength(1);
  });

  it("con miles de elementos solo pinta una ventana pero anuncia el tamaño real, y Fin llega al último", async () => {
    const elementos = [el("proceso:p", "proceso", "P"), el("carril:c", "carril", "C", "proceso:p")];
    for (let i = 0; i < 5000; i++) elementos.push(el(`nodo:${i}`, "tarea", `T${i}`, "carril:c"));
    const grande: EscenaDTO = { ...bpmn, elementos, relaciones: [] };
    pintarBpmn(grande);
    const carril = item(/^Carril C/);
    carril.focus();
    await fireEvent.keyDown(carril, { key: "ArrowRight" });
    const pintados = screen.getAllByRole("treeitem");
    expect(pintados.length).toBeLessThan(200);
    const primera = await screen.findByRole("treeitem", { name: /^Tarea T0,?/ });
    expect(primera).toHaveAttribute("aria-setsize", "5000");
    expect(primera).toHaveAttribute("aria-posinset", "1");
    await fireEvent.keyDown(carril, { key: "End" });
    const ultima = await screen.findByRole("treeitem", { name: /^Tarea T4999/ });
    expect(ultima).toHaveAttribute("aria-posinset", "5000");
    await waitFor(() => expect(ultima).toHaveFocus());
    expect(screen.getAllByRole("treeitem").length).toBeLessThan(200);
  });

  it("las demás lenguas de la lista no cambian: sin lenguaje de jerarquía conserva la lista de elementos", () => {
    render(Proveedor, { props: { componente: Estructura, props: { escena, seleccion: new Seleccion(), lenguaje: "dbml" } } });
    expect(screen.getAllByRole("treeitem")).toHaveLength(2);
  });
});

describe("Estructura · columnas DBML (RF-055h)", () => {
  // RF-105a cambió el orden (columnas y después relaciones) y cuenta también las que llegan.
  it("cada tabla contiene sus columnas y después sus relaciones, seleccionables con teclado", async () => {
    const sel = new Seleccion();
    render(Proveedor, { props: { componente: Estructura, props: { escena, seleccion: sel, lenguaje: "dbml" } } });
    const pedidos = screen.getByRole("treeitem", { name: "tabla pedidos, 2 relaciones" });
    await fireEvent.keyDown(pedidos, { key: "ArrowRight" });
    const col = await screen.findByRole("treeitem", { name: "columna cliente_id, otro tipo" });
    expect(col).toHaveAttribute("aria-level", "2");
    expect(col).toHaveAttribute("aria-posinset", "1");
    expect(col).toHaveAttribute("aria-setsize", "3");
    await fireEvent.keyDown(col, { key: "Enter" });
    expect(sel.ids).toEqual(["columna:pedidos.cliente_id"]);
  });
});

// 005 RF-105a · DBML: tablas agrupadas por TableGroup o área, campos con tipo y filtro.
describe("Estructura de DBML agrupada", () => {
  const col = (tabla: string, nombre: string, campo: Record<string, unknown>) => ({
    id: `columna:${tabla}.${nombre}`, tipo: "columna", geometria: g, etiqueta: nombre, padre: `tabla:${tabla}`,
    campo: { familia: "numero" as const, tipo: "int", ...campo },
  });
  const tabla = (nombre: string, extra: Record<string, unknown> = {}) => ({ id: `tabla:${nombre}`, tipo: "tabla", geometria: g, etiqueta: nombre, color: "neutro", ...extra });
  const dbml: EscenaDTO = {
    ...escena,
    elementos: [
      { id: "grupo:ventas", tipo: "grupo", geometria: g, etiqueta: "ventas", color: "cat-2" },
      tabla("pedidos", { padre: "grupo:ventas", color: "cat-2" }),
      col("pedidos", "id", { pk: true }),
      col("pedidos", "cliente_id", { fk: true, nulable: true }),
      tabla("stock_alta", { area: "stock", areaColor: "cat-1", color: "cat-1" }),
      tabla("stock_baja", { area: "stock", areaColor: "cat-1", color: "cat-1" }),
      col("stock_baja", "fecha", { familia: "fecha", tipo: "date" }),
      tabla("clientes"),
      col("clientes", "id", { pk: true }),
      { id: "enum:estado", tipo: "enumeracion", geometria: g, etiqueta: "estado" },
    ],
    relaciones: [{ id: "rel:1", tipo: "fisica", origen: "columna:pedidos.cliente_id", destino: "columna:clientes.id", puntos: [], cardinalidad: "N:1" }],
  };
  const pintar = (sel = new Seleccion()) => {
    render(Proveedor, { props: { componente: Estructura, props: { escena: dbml, seleccion: sel, lenguaje: "dbml" } } });
    return sel;
  };
  const nombres = () => screen.getAllByRole("treeitem").map((e) => e.getAttribute("aria-label"));

  it("encabeza grupos, áreas y «Otras» con su recuento, y cuenta las relaciones de cada tabla", () => {
    pintar();
    expect(nombres()).toEqual([
      "grupo ventas, 1 tablas", "tabla pedidos, 1 relaciones",
      "área stock, 2 tablas", "tabla stock_alta, 0 relaciones", "tabla stock_baja, 0 relaciones",
      "área Otras, 1 tablas", "tabla clientes, 1 relaciones",
      "enumeracion estado, 0 relaciones",
    ]);
    expect(screen.getByRole("treeitem", { name: "tabla pedidos, 1 relaciones" })).toHaveAttribute("aria-level", "2");
  });

  it("al abrir una tabla muestra campos con nombre accesible completo y relaciones como texto", async () => {
    const sel = pintar();
    const pedidos = screen.getByRole("treeitem", { name: "tabla pedidos, 1 relaciones" });
    await fireEvent.keyDown(pedidos, { key: "ArrowRight" });
    const fila = await screen.findByRole("treeitem", { name: "columna cliente_id, int, número, admite nulos, clave foránea" });
    screen.getByRole("treeitem", { name: "cliente_id → clientes.id, muchos a uno" });
    await fireEvent.keyDown(fila, { key: "Enter" });
    expect(sel.ids).toEqual(["columna:pedidos.cliente_id"]);
    // La tabla referida lista la relación que le llega, con el origen calificado.
    await fireEvent.keyDown(screen.getByRole("treeitem", { name: "tabla clientes, 1 relaciones" }), { key: "ArrowRight" });
    const entrante = await screen.findByRole("treeitem", { name: "pedidos.cliente_id → clientes.id, muchos a uno" });
    await fireEvent.keyDown(entrante, { key: "Enter" });
    expect(sel.ids).toEqual(["rel:1"]);
  });

  it("filtra por tabla y por campo, y al borrar el filtro vuelve el árbol", async () => {
    pintar();
    const filtro = screen.getByRole("searchbox", { name: "Filtrar tablas y campos" });
    await fireEvent.input(filtro, { target: { value: "FECH" } });
    await waitFor(() => expect(nombres()).toEqual(["área stock, 1 tablas", "tabla stock_baja, 0 relaciones", "columna fecha, date, fecha y hora, no admite nulos"]));
    await fireEvent.input(filtro, { target: { value: "pedi" } });
    await waitFor(() => expect(nombres()).toEqual(["grupo ventas, 1 tablas", "tabla pedidos, 1 relaciones"]));
    await fireEvent.input(filtro, { target: { value: "nada" } });
    await waitFor(() => expect(screen.getByText("No hay coincidencias.")).toBeInTheDocument());
    await fireEvent.input(filtro, { target: { value: "" } });
    await waitFor(() => expect(nombres()).toHaveLength(8));
  });

  it("sin grupos ni áreas no pone encabezados", () => {
    render(Proveedor, { props: { componente: Estructura, props: { escena: { ...dbml, elementos: [tabla("a"), tabla("b")], relaciones: [] }, seleccion: new Seleccion(), lenguaje: "dbml" } } });
    expect(nombres()).toEqual(["tabla a, 0 relaciones", "tabla b, 0 relaciones"]);
  });
});
