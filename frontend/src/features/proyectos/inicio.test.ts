// 002 · RF-006a, RF-007a, RF-007b, RF-020d y RF-095a (T102 a T105).
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import ArnesInicio from "./ArnesInicio.svelte";
import { crearEspacio } from "./espacio.svelte";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosEspacio } from "../../shared/puertos-espacio";
import type { DocumentoDTO, ProyectoDTO, RecienteDTO } from "../../shared/contratos-espacio";

const doc = (over: Partial<DocumentoDTO> = {}): DocumentoDTO => ({ id: "s1", nombre: "Sin título 1", tipo: "dbml", revision: 0, texto: "", estado: "limpio", soloLectura: false, ...over });
const proyecto = (id: string): ProyectoDTO => ({ id, nombre: id, paquete: false, soloLectura: false, ajeno: false, copia: false, documentos: [] });
const reciente = (over: Partial<RecienteDTO> = {}): RecienteDTO => ({ clave: "k1", tipo: "documento", nombre: "ventas.dbml", ruta: "D:\\trabajo\\ventas.dbml", disponible: true, ...over }) as RecienteDTO;
const sinDocumento = () => Promise.reject(new FalloDominio({ codigo: "DOC-NO-ENCONTRADO" }));

function puertos(op: { recientes?: RecienteDTO[]; pestanas?: { documentoId: string; vista: string }[] } = {}) {
  let n = 0;
  return {
    documentos: {
      nuevo: vi.fn(async (tipo: string, ejemplo?: string) => doc({ id: `s${++n}`, nombre: `Sin título ${n}`, tipo, texto: ejemplo ? "ejemplo" : "" })),
      cerrar: vi.fn(async (ids: string[]) => ({ cerrados: ids, abiertos: [] })),
    },
    proyectos: {
      abrirCarpeta: vi.fn(async (ruta: string) => proyecto(ruta)),
      recientes: vi.fn(async () => op.recientes ?? []),
      quitarReciente: vi.fn(async () => {}),
      cerrar: vi.fn(async () => {}),
    },
    sesion: { guardar: vi.fn(async () => {}), cargar: vi.fn(async () => op.pestanas ?? []), recuperarBorrador: vi.fn(sinDocumento) },
  } as unknown as PuertosEspacio;
}

afterEach(() => {
  vi.useRealTimers();
  document.body.replaceChildren();
});

describe("cerrar proyectos", () => {
  it("cierra los proyectos y retira lo que dependía de ellos", async () => {
    const p = puertos();
    const e = crearEspacio(p);
    await e.abrirCarpeta("a");
    await e.abrirCarpeta("b");
    await e.cerrarProyectos();
    expect(vi.mocked(p.proyectos.cerrar).mock.calls).toEqual([["a"], ["b"]]);
    expect(e.proyectos).toEqual([]);
  });

  it("si Go no lo cierra, sigue abierto y se informa", async () => {
    const p = puertos();
    p.proyectos.cerrar = vi.fn((id: string) => (id === "a" ? Promise.reject(new FalloDominio({ codigo: "PRY-CON-DOCUMENTOS" })) : Promise.resolve()));
    const e = crearEspacio(p);
    await e.abrirCarpeta("a");
    await e.abrirCarpeta("b");
    await e.cerrarProyectos();
    expect(e.proyectos.map((x) => x.id)).toEqual(["a"]);
    expect(e.ultimoError).toBe("PRY-CON-DOCUMENTOS");
  });
});

describe("documento con ejemplo en la sesión", () => {
  it("la sesión recuerda el ejemplo sin cambios y lo vuelve a crear", async () => {
    vi.useFakeTimers();
    const p = puertos();
    const e = crearEspacio(p);
    await e.nuevo("mermaid", "fr");
    await vi.advanceTimersByTimeAsync(600);
    const pestana = vi.mocked(p.sesion.guardar).mock.calls.at(-1)![0][0]!;
    expect(JSON.parse(pestana.vista)).toMatchObject({ ref: { sinTitulo: true, tipo: "mermaid", ejemplo: "fr" } });

    const p2 = puertos({ pestanas: [pestana] });
    const e2 = crearEspacio(p2);
    await e2.restaurarSesion();
    expect(p2.documentos.nuevo).toHaveBeenCalledWith("mermaid", "fr");
    expect(e2.documentos).toHaveLength(1);
    expect(e2.avisoApertura).toBe(0);
  });

  it("con cambios sin guardar no se inventa otro documento si falta el borrador", async () => {
    const vista = JSON.stringify({ ref: { sinTitulo: true, nombre: "Sin título 1", tipo: "dbml" }, borrador: true });
    const p = puertos({ pestanas: [{ documentoId: "x", vista }] });
    const e = crearEspacio(p);
    await e.restaurarSesion();
    expect(p.documentos.nuevo).not.toHaveBeenCalled();
    expect(e.avisoApertura).toBe(1);
  });

  it("si se empieza en Inicio, un documento sin cambios no se reabre ni avisa", async () => {
    const vista = JSON.stringify({ ref: { sinTitulo: true, nombre: "Sin título 1", tipo: "dbml", ejemplo: "es" } });
    const p = puertos({ pestanas: [{ documentoId: "x", vista }] });
    const e = crearEspacio(p);
    await e.restaurarSesion({ inicio: "bienvenida" });
    expect(e.documentos).toEqual([]);
    expect(e.avisoApertura).toBe(0);
  });
});

describe("Inicio", () => {
  it("explica cada acción y ofrece los cinco lenguajes", async () => {
    render(ArnesInicio, { props: { espacio: crearEspacio(puertos()) } });
    expect(screen.getByRole("heading", { level: 1, name: "¿Qué quieres hacer?" })).toBeInTheDocument();
    for (const nombre of ["Nuevo documento", "Nuevo proyecto", "Abrir archivo o paquete", "Abrir carpeta de proyecto"]) {
      expect(screen.getByRole("button", { name: nombre })).toHaveAccessibleDescription(/.{30,}/);
    }
    const tipos = within(screen.getByRole("group", { name: "Tipos de documento" })).getAllByRole("button");
    expect(tipos.map((b) => b.textContent.trim().replace(/\s+/g, " "))).toEqual(["DBML Tablas", "Mermaid Flujo y más", "PlantUML Secuencias", "Diagrams (.seq) Secuencias simples", "BPMN Procesos"]);
    expect(await screen.findByText(/Aquí aparecerán los documentos/)).toBeInTheDocument();
  });

  it("quitar está en la fila del reciente y no lo abre", async () => {
    const p = puertos({ recientes: [reciente(), reciente({ clave: "k2", nombre: "roto.dbml", ruta: "D:\\roto.dbml", disponible: false, motivo: "no-existe" })] });
    render(ArnesInicio, { props: { espacio: crearEspacio(p) } });
    const quitar = await screen.findByRole("button", { name: "Quitar ventas.dbml de recientes" });
    expect(screen.getByText("Documento · D:\\trabajo\\ventas.dbml")).toBeInTheDocument();
    expect(screen.getByText("No encontrado")).toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: "Relocalizar…" })).toHaveLength(1);
    await fireEvent.click(quitar);
    expect(p.proyectos.quitarReciente).toHaveBeenCalledWith("k1");
    await waitFor(() => expect(screen.queryByText("ventas.dbml")).toBeNull());
  });
});

describe("Nuevo documento", () => {
  it("abre con el lenguaje pulsado y el ejemplo marcado, y recuerda «En blanco»", async () => {
    const crear = vi.fn();
    render(ArnesInicio, { props: { espacio: crearEspacio(puertos()), onCrear: crear } });
    await fireEvent.click(screen.getByRole("button", { name: /^BPMN/ }));
    let dialogo = screen.getByRole("dialog", { name: "Nuevo documento" });
    expect(within(dialogo).getByRole("radio", { name: "BPMN" })).toBeChecked();
    expect(within(dialogo).getByRole("radio", { name: "BPMN" })).toHaveAccessibleDescription(/Procesos de trabajo/);
    expect(within(dialogo).getByRole("radio", { name: "Con un ejemplo" })).toBeChecked();
    await waitFor(() => expect(within(dialogo).getByRole("radio", { name: "BPMN" })).toHaveFocus());
    await fireEvent.click(within(dialogo).getByRole("button", { name: "Crear documento" }));
    expect(crear).toHaveBeenLastCalledWith("bpmn", true);

    // Sin elegir lenguaje se conserva el último (UI-spec T2).
    await fireEvent.click(screen.getByRole("button", { name: "Nuevo documento" }));
    dialogo = screen.getByRole("dialog", { name: "Nuevo documento" });
    expect(within(dialogo).getByRole("radio", { name: "BPMN" })).toBeChecked();
    await fireEvent.click(within(dialogo).getByRole("radio", { name: "En blanco" }));
    await fireEvent.click(within(dialogo).getByRole("button", { name: "Crear documento" }));
    expect(crear).toHaveBeenLastCalledWith("bpmn", false);
    await fireEvent.click(screen.getByRole("button", { name: /^DBML/ }));
    dialogo = screen.getByRole("dialog", { name: "Nuevo documento" });
    expect(within(dialogo).getByRole("radio", { name: "DBML" })).toBeChecked();
    expect(within(dialogo).getByRole("radio", { name: "En blanco" })).toBeChecked();
  });
});
