// 002 · RF-020a a RF-020c (T087 a T090): crear un proyecto, convertir una
// carpeta sin manifiesto y añadir documentos sueltos.
import { fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import ArnesCrear from "./ArnesCrear.svelte";
import { crearEspacio, rutaPropuesta } from "./espacio.svelte";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosEspacio } from "../../shared/puertos-espacio";
import type { DocumentoDTO, ProyectoDTO } from "../../shared/contratos-espacio";

const doc = (over: Partial<DocumentoDTO> = {}): DocumentoDTO => ({ id: "s1", nombre: "Sin título 1", tipo: "dbml", revision: 0, texto: "Table a {}", estado: "limpio", soloLectura: false, ...over });
const proyecto = (over: Partial<ProyectoDTO> = {}): ProyectoDTO => ({ id: "p1", nombre: "Ventas", paquete: false, soloLectura: false, ajeno: false, copia: false, documentos: [], ...over });
const sinManifiesto = () => new FalloDominio({ codigo: "PRY-MANIFIESTO-ILEGIBLE", parametros: { motivo: "sin-manifiesto" } });
const inventario = { nombre: "ventas", documentos: [{ ruta: "modelos/a.dbml", tipo: "dbml" }], omitidos: [{ ruta: "enlace", motivo: "enlace" }] };

function puertos(proyectos: Partial<PuertosEspacio["proyectos"]> = {}) {
  let n = 0;
  return {
    documentos: {
      abrir: vi.fn(async (ref) => doc({ id: ref.rutaLocal ? "r1" : ref.documentoId, nombre: "suelto.dbml" })),
      nuevo: vi.fn(async (tipo: string) => doc({ id: `s${++n}`, nombre: `Sin título ${n}`, tipo })),
    },
    proyectos: {
      abrirCarpeta: vi.fn(async () => proyecto()),
      recientes: vi.fn(async () => []),
      crear: vi.fn(async () => proyecto()),
      explorar: vi.fn(async () => inventario),
      crearDesdeCarpeta: vi.fn(async () => proyecto()),
      incorporar: vi.fn(async (proyectoId: string, pedidos: { documentoId: string; ruta: string }[]) => ({
        proyecto: proyecto({ id: proyectoId }),
        documentos: pedidos.map((x) => ({ anterior: x.documentoId, documento: doc({ id: `n-${x.documentoId}`, nombre: x.ruta, proyectoId }) })),
      })),
      ...proyectos,
    },
    sesion: { guardar: vi.fn(async () => {}) },
    dialogos: { elegirCarpeta: vi.fn(async () => "C:\\elegida") },
  } as unknown as PuertosEspacio;
}

afterEach(() => document.body.replaceChildren());

const escribir = (etiqueta: string | RegExp, valor: string) => fireEvent.input(screen.getByLabelText(etiqueta), { target: { value: valor } });
const pulsar = (nombre: string) => fireEvent.click(screen.getByRole("button", { name: nombre }));

describe("espacio: crear y ampliar proyectos", () => {
  it("una carpeta sin manifiesto con diagramas ofrece convertirla sin informar error", async () => {
    const p = puertos({ abrirCarpeta: vi.fn(async () => Promise.reject(sinManifiesto())) });
    const e = crearEspacio(p);
    await e.abrirCarpeta("C:\\ventas");
    expect(e.conversion).toEqual({ ruta: "C:\\ventas", inventario });
    expect(e.ultimoError).toBeNull();
    e.cancelarConversion();
    expect(e.conversion).toBeNull();
    expect(p.proyectos.crearDesdeCarpeta).not.toHaveBeenCalled();
  });

  it("sin diagramas, o si no se puede explorar, se mantiene el error de apertura", async () => {
    for (const explorar of [vi.fn(async () => ({ nombre: "x", documentos: [], omitidos: [] })), vi.fn(async () => Promise.reject(new FalloDominio({ codigo: "PRY-RUTA-NO-VALIDA" })))]) {
      const e = crearEspacio(puertos({ abrirCarpeta: vi.fn(async () => Promise.reject(sinManifiesto())), explorar }));
      await e.abrirCarpeta("C:\\x");
      expect(e.conversion).toBeNull();
      expect(e.ultimoError).toBe("PRY-MANIFIESTO-ILEGIBLE");
    }
  });

  it("convierte solo con las rutas mostradas", async () => {
    const p = puertos({ abrirCarpeta: vi.fn(async () => Promise.reject(sinManifiesto())) });
    const e = crearEspacio(p);
    await e.abrirCarpeta("C:\\ventas");
    await e.convertirCarpeta("Mío", { lectura: false, escritura: false });
    expect(p.proyectos.crearDesdeCarpeta).toHaveBeenCalledWith("C:\\ventas", "Mío", ["modelos/a.dbml"], { lectura: false, escritura: false });
    expect(e.conversion).toBeNull();
    expect(e.proyectos).toHaveLength(1);
  });

  it("añadir sustituye la pestaña suelta por la del proyecto, en su sitio y activa", async () => {
    const p = puertos();
    const e = crearEspacio(p);
    await e.nuevo("dbml");
    await e.nuevo("mermaid");
    e.activo = "s1";
    await e.anadirAProyecto("p1", [{ documentoId: "s1", ruta: "a.dbml" }]);
    expect(e.documentos.map((d) => d.id)).toEqual(["n-s1", "s2"]);
    expect(e.activo).toBe("n-s1");
    expect(e.proyectos).toHaveLength(1);
  });

  it("propone la ruta con la extensión de su tipo", () => {
    expect(rutaPropuesta({ nombre: "Sin título 1", tipo: "diagrams" })).toBe("Sin título 1.seq");
    expect(rutaPropuesta({ nombre: "a.MMD", tipo: "mermaid" })).toBe("a.MMD");
    expect(rutaPropuesta({ nombre: "a.dbml", tipo: "bpmn" })).toBe("a.dbml.bpmn");
    expect(rutaPropuesta({ nombre: "b.plantuml", tipo: "plantuml" })).toBe("b.plantuml");
  });
});

describe("diálogo Nuevo proyecto", () => {
  it("empieza en Nombre, exige nombre y carpeta, y crea con Intro", async () => {
    const p = puertos();
    const hecho = vi.fn();
    render(ArnesCrear, { props: { puertos: p, espacio: crearEspacio(p), dialogo: "nuevo", onHecho: hecho } });
    await waitFor(() => expect(screen.getByLabelText("Nombre del proyecto")).toHaveFocus());
    const crear = screen.getByRole("button", { name: "Crear proyecto" });
    expect(crear).toBeDisabled();
    await escribir("Nombre del proyecto", "Ventas");
    await pulsar("Examinar…");
    await waitFor(() => expect(crear).toBeEnabled());
    expect(crear).toHaveAttribute("type", "submit");
    await fireEvent.submit(crear.closest("form")!);
    await waitFor(() => expect(hecho).toHaveBeenCalled());
    expect(p.proyectos.crear).toHaveBeenCalledWith("C:\\elegida", "Ventas");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("muestra el motivo del rechazo y conserva lo escrito", async () => {
    const p = puertos({ crear: vi.fn(async () => Promise.reject(new FalloDominio({ codigo: "PRY-CARPETA-NO-VACIA" }))) });
    render(ArnesCrear, { props: { puertos: p, espacio: crearEspacio(p), dialogo: "nuevo" } });
    await escribir("Nombre del proyecto", "Ventas");
    await escribir("Carpeta vacía", "C:\\llena");
    await pulsar("Crear proyecto");
    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent("La carpeta no está vacía"));
    expect(screen.getByLabelText("Carpeta vacía")).toHaveValue("C:\\llena");
  });
});

describe("diálogo Convertir carpeta", () => {
  it("lista lo que se incluirá y lo omitido; Cancelar no crea nada", async () => {
    const p = puertos({ abrirCarpeta: vi.fn(async () => Promise.reject(sinManifiesto())) });
    const e = crearEspacio(p);
    await e.abrirCarpeta("C:\\ventas");
    render(ArnesCrear, { props: { puertos: p, espacio: e, dialogo: "convertir" } });
    expect(screen.getByLabelText("Nombre del proyecto")).toHaveValue("ventas");
    expect(screen.getByRole("list", { name: "Archivos que se incluirán (1)" })).toHaveTextContent("modelos/a.dbml");
    expect(screen.getByRole("list", { name: "Omitidos (1)" })).toHaveTextContent("es un enlace");
    // El último «Cancelar» es el del formulario; el primero, el aspa del diálogo.
    await fireEvent.click(screen.getAllByRole("button", { name: "Cancelar" }).at(-1)!);
    expect(e.conversion).toBeNull();
    expect(p.proyectos.crearDesdeCarpeta).not.toHaveBeenCalled();
  });

  it("crea el proyecto con el nombre elegido", async () => {
    const p = puertos({ abrirCarpeta: vi.fn(async () => Promise.reject(sinManifiesto())) });
    const e = crearEspacio(p);
    await e.abrirCarpeta("C:\\ventas");
    const hecho = vi.fn();
    render(ArnesCrear, { props: { puertos: p, espacio: e, dialogo: "convertir", onHecho: hecho } });
    await escribir("Nombre del proyecto", "Otro");
    await pulsar("Convertir en proyecto");
    await waitFor(() => expect(hecho).toHaveBeenCalled());
    expect(p.proyectos.crearDesdeCarpeta).toHaveBeenCalledWith("C:\\ventas", "Otro", ["modelos/a.dbml"], { lectura: false, escritura: false });
  });

  it("las casillas de concesión empiezan desmarcadas y la escritura incluye la lectura", async () => {
    const p = puertos({ abrirCarpeta: vi.fn(async () => Promise.reject(sinManifiesto())) });
    const e = crearEspacio(p);
    await e.abrirCarpeta("C:\\ventas");
    render(ArnesCrear, { props: { puertos: p, espacio: e, dialogo: "convertir" } });
    const lectura = screen.getByRole("checkbox", { name: "Conceder lectura" });
    const escritura = screen.getByRole("checkbox", { name: "Conceder escritura" });
    expect(lectura).not.toBeChecked();
    expect(escritura).not.toBeChecked();
    await fireEvent.click(escritura);
    expect(lectura).toBeChecked();
    expect(lectura).toBeDisabled();
    await pulsar("Convertir en proyecto");
    await waitFor(() => expect(p.proyectos.crearDesdeCarpeta).toHaveBeenCalledWith("C:\\ventas", "ventas", ["modelos/a.dbml"], { lectura: true, escritura: true }));
  });
});

describe("diálogo Añadir al proyecto", () => {
  async function conSueltos(proyectos: Partial<PuertosEspacio["proyectos"]> = {}) {
    const p = puertos(proyectos);
    const e = crearEspacio(p);
    await e.abrirCarpeta("C:\\ventas");
    await e.nuevo("dbml");
    await e.nuevo("mermaid");
    return { p, e };
  }

  it("marca el activo, propone la ruta y añade al proyecto abierto", async () => {
    const { p, e } = await conSueltos();
    const hecho = vi.fn();
    render(ArnesCrear, { props: { puertos: p, espacio: e, dialogo: "anadir", onHecho: hecho } });
    expect(screen.getByRole("checkbox", { name: "Sin título 2" })).toBeChecked();
    expect(screen.getByRole("checkbox", { name: "Sin título 1" })).not.toBeChecked();
    expect(screen.getByLabelText("Ruta en el proyecto de Sin título 2")).toHaveValue("Sin título 2.mmd");
    await pulsar("Añadir");
    await waitFor(() => expect(hecho).toHaveBeenCalled());
    expect(p.proyectos.incorporar).toHaveBeenCalledWith("p1", [{ documentoId: "s2", ruta: "Sin título 2.mmd" }]);
  });

  it("no sobrescribe sin confirmar: nombra el destino y ofrece Sobrescribir y añadir", async () => {
    const incorporar = vi.fn().mockRejectedValueOnce(new FalloDominio({ codigo: "PRY-DESTINO-EXISTE", parametros: { rutas: "Sin título 2.mmd" } }));
    incorporar.mockImplementation(async () => ({ proyecto: proyecto(), documentos: [] }));
    const { p, e } = await conSueltos({ incorporar });
    render(ArnesCrear, { props: { puertos: p, espacio: e, dialogo: "anadir" } });
    await pulsar("Añadir");
    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent("Sin título 2.mmd"));
    await pulsar("Sobrescribir y añadir");
    await waitFor(() => expect(incorporar).toHaveBeenCalledTimes(2));
    expect(incorporar.mock.calls[1]![1]).toEqual([{ documentoId: "s2", ruta: "Sin título 2.mmd", sobrescribir: true }]);
  });

  it("sin proyecto en el que escribir, crea uno nuevo y añade los marcados; si fallara no lo crea dos veces", async () => {
    const incorporar = vi.fn().mockRejectedValueOnce(new FalloDominio({ codigo: "PRY-DUPLICADO" }));
    incorporar.mockImplementation(async () => ({ proyecto: proyecto(), documentos: [] }));
    const p = puertos({ incorporar });
    const e = crearEspacio(p);
    await e.nuevo("dbml");
    await e.nuevo("dbml");
    render(ArnesCrear, { props: { puertos: p, espacio: e, dialogo: "anadir" } });
    await fireEvent.click(screen.getByRole("checkbox", { name: "Sin título 1" }));
    await escribir("Nombre del proyecto", "Nuevo");
    await escribir("Carpeta vacía", "C:\\vacia");
    await pulsar("Añadir");
    await waitFor(() => expect(screen.getByRole("alert")).toBeInTheDocument());
    await pulsar("Añadir");
    await waitFor(() => expect(incorporar).toHaveBeenCalledTimes(2));
    expect(p.proyectos.crear).toHaveBeenCalledTimes(1);
    expect(incorporar.mock.calls[1]![1]).toHaveLength(2);
  });
});
