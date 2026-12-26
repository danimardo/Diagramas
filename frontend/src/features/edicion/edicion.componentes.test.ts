// 010 · Inspector de edición y diálogo de diferencias (UI-SCR-008):
// UI-TEST-041 (ocurrencias ambiguas), UI-TEST-042 (operación no admitida),
// UI-TEST-043 (escena obsoleta) y UI-TEST-044 (grupo bloqueado).
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { describe, expect, it, vi } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { PuertosLienzo } from "../../shared/puertos-lienzo";
import { FalloDominio } from "../../shared/puertos";
import { EstadoLienzo } from "../lienzo/estado.svelte";
import { aplicacion, propuestaVacia, puertosEdicion } from "./dobles";
import DialogoDiferencias from "./DialogoDiferencias.svelte";
import { EstadoEdicion } from "./edicion.svelte";
import InspectorEdicion from "./InspectorEdicion.svelte";

const g = { x: 0, y: 0, ancho: 1, alto: 1 };
const escenaDe = (estado: "vigente" | "obsoleta"): EscenaDTO => ({
  documentoId: "d1", revision: 1, estado, motor: { nombre: "p", version: "1" },
  elementos: [{ id: "tabla:public.clientes", tipo: "tabla", geometria: g, etiqueta: "clientes" }],
  relaciones: [], limites: g,
});
const lienzo = (): PuertosLienzo => ({
  obtener: () => Promise.resolve({ documentoId: "d1", revisionVisual: 0, elementos: [], reglas: [], estilos: [] }),
  aplicar: vi.fn(() => Promise.resolve({ revisionVisual: 1 })),
  resolver: () => Promise.resolve([]),
  estilos: vi.fn(() => Promise.resolve({ ambito: "proyecto" as const, huella: "h", soloLectura: false, estilos: [], reglas: [] })),
  guardarEstilos: vi.fn(() => Promise.resolve({ ambito: "proyecto" as const, huella: "i", soloLectura: false, estilos: [], reglas: [] })),
  quitarAjuste: vi.fn(() => Promise.resolve({ revisionVisual: 1 })),
  deshacer: () => Promise.resolve({ revisionVisual: 0 }),
  rehacer: () => Promise.resolve({ revisionVisual: 0 }),
  distribuir: () => Promise.resolve({ operacionId: "o" }),
  resultadoDistribucion: () => Promise.reject(new Error("no")),
  aplicarDistribucion: () => Promise.resolve({ revisionVisual: 0 }),
  cancelarDistribucion: () => Promise.resolve(),
});

function montarInspector(opts: { escena?: "vigente" | "obsoleta"; soloLectura?: boolean; puertos?: ReturnType<typeof puertosEdicion> } = {}) {
  const p = opts.puertos ?? puertosEdicion();
  const estado = new EstadoEdicion(p);
  const estadoLienzo = new EstadoLienzo(lienzo(), "d1");
  estadoLienzo.seleccion.fijar(["tabla:public.clientes"]);
  const propsCon = (escena: EscenaDTO) => ({ componente: InspectorEdicion, props: { estado, estadoLienzo, escena, documentoId: "d1", revision: 1, soloLectura: opts.soloLectura ?? false, nombreDe: (id: string) => id } });
  // `rerender` desenvuelve una clave `props`, y Proveedor tiene una: se envuelve otra vez.
  const { rerender } = render(Proveedor, { props: propsCon(escenaDe(opts.escena ?? "vigente")) });
  return { p, estado, estadoLienzo, conEscena: (escena: EscenaDTO) => rerender({ props: propsCon(escena) } as never) };
}

describe("InspectorEdicion", () => {
  it("UI-TEST-042: una operación que la matriz no admite aparece deshabilitada y su motivo está asociado al control", async () => {
    montarInspector();
    const boton = await screen.findByRole("button", { name: "Mover columna" });
    expect(boton).toBeDisabled();
    const motivo = document.getElementById(boton.getAttribute("aria-describedby")!);
    expect(motivo).toHaveTextContent("varias interpretaciones");
    expect(screen.getByRole("button", { name: "Renombrar (F2)" })).toBeEnabled();
  });

  it("UI-TEST-043: con la escena obsoleta las operaciones sobre la fuente se deshabilitan con motivo", async () => {
    montarInspector({ escena: "obsoleta" });
    const mover = await screen.findByRole("button", { name: "Mover" });
    expect(mover).toBeDisabled();
    expect(document.getElementById(mover.getAttribute("aria-describedby")!)).toHaveTextContent("La vista está obsoleta: corrige la fuente");
    expect(screen.getByRole("button", { name: "Renombrar (F2)" })).toBeDisabled();
  });

  it("en solo lectura deshabilita las operaciones admitidas con su motivo", async () => {
    montarInspector({ soloLectura: true });
    const r = await screen.findByRole("button", { name: "Renombrar (F2)" });
    expect(r).toBeDisabled();
    expect(document.getElementById(r.getAttribute("aria-describedby")!)).toHaveTextContent("solo lectura");
  });

  it("F2 abre el campo con el nombre actual; un nombre duplicado muestra el error junto al campo y conserva el anterior", async () => {
    const p = puertosEdicion({ renombrar: vi.fn(() => Promise.reject(new FalloDominio({ codigo: "EDI-NOMBRE-DUPLICADO" }))) });
    const { estado } = montarInspector({ puertos: p });
    await screen.findByRole("button", { name: "Renombrar (F2)" });
    estado.pedirRenombrar();
    const campo = await screen.findByRole("textbox", { name: "Nuevo nombre de clientes" });
    await waitFor(() => expect(campo).toHaveFocus());
    expect(campo).toHaveValue("clientes");
    await fireEvent.input(campo, { target: { value: "pedidos" } });
    await fireEvent.keyDown(campo, { key: "Enter" });
    await fireEvent.submit(campo.closest("form")!);
    const error = await screen.findByText(/Ya existe un elemento con ese nombre\. Se conserva el nombre anterior\./);
    expect(error).toHaveAttribute("data-codigo", "EDI-NOMBRE-DUPLICADO");
    expect(campo).toHaveAttribute("aria-invalid", "true");
    expect(p.aplicar).not.toHaveBeenCalled();
  });

  it("un dibujo nuevo con el mismo elemento conserva el campo y lo escrito; elegir otro elemento lo cierra", async () => {
    const { estado, estadoLienzo, conEscena } = montarInspector();
    await screen.findByRole("button", { name: "Renombrar (F2)" });
    estado.pedirRenombrar();
    const campo = await screen.findByRole("textbox", { name: "Nuevo nombre de clientes" });
    await fireEvent.input(campo, { target: { value: "cuent" } });
    await conEscena(escenaDe("vigente"));
    expect(screen.getByRole("textbox", { name: "Nuevo nombre de clientes" })).toBe(campo);
    expect(campo).toHaveValue("cuent");
    estadoLienzo.seleccion.fijar([]);
    await waitFor(() => expect(screen.queryByRole("textbox", { name: "Nuevo nombre de clientes" })).toBeNull());
  });

  it("Escape cierra el campo sin llamar al servicio", async () => {
    const { p, estado } = montarInspector();
    await screen.findByRole("button", { name: "Renombrar (F2)" });
    estado.pedirRenombrar();
    const campo = await screen.findByRole("textbox", { name: "Nuevo nombre de clientes" });
    await fireEvent.keyDown(campo, { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("textbox", { name: "Nuevo nombre de clientes" })).toBeNull());
    expect(p.renombrar).not.toHaveBeenCalled();
  });

  it("tras aplicar muestra el informe y Deshacer revierte la operación en conjunto; un documento cambiado después se nombra", async () => {
    const p = puertosEdicion({ deshacerOperacion: vi.fn(() => Promise.reject(new FalloDominio({ codigo: "HIS-GRUPO-DIVERGENTE", parametros: { documentoId: "informes.mmd" } }))) });
    const { estado } = montarInspector({ puertos: p });
    await screen.findByRole("button", { name: "Renombrar (F2)" });
    estado.pedirRenombrar();
    const campo = await screen.findByRole("textbox", { name: "Nuevo nombre de clientes" });
    await fireEvent.input(campo, { target: { value: "cuentas" } });
    await fireEvent.submit(campo.closest("form")!);
    expect(await screen.findByText("Cambios aplicados en 1 documentos.")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Deshacer" }));
    expect(await screen.findByText("El documento informes.mmd cambió después: no se deshizo nada.")).toBeInTheDocument();
    expect(p.deshacerOperacion).toHaveBeenCalledWith("op1");
  });
});

const ocurrencias = [
  { documentoId: "ventas.dbml", rango: { desde: 0, hasta: 8 }, clase: "inequivoca" as const, seleccionada: true, contexto: "Table clientes {" },
  { documentoId: "ventas.dbml", rango: { desde: 20, hasta: 28 }, clase: "inequivoca" as const, seleccionada: true, contexto: "ref: > clientes.id" },
  { documentoId: "informes.mmd", rango: { desde: 3, hasta: 11 }, clase: "texto-libre" as const, seleccionada: false, motivo: "comentario-o-cadena", contexto: "%% clientes" },
  { documentoId: "notas.puml", rango: { desde: 5, hasta: 13 }, clase: "ambigua" as const, seleccionada: false, motivo: "otro-lenguaje", contexto: "participant clientes" },
];

async function montarDialogo(propuesta = propuestaVacia({ requiereRevision: true, ocurrencias, documentos: [] }), puertos = puertosEdicion({ renombrar: () => Promise.resolve(propuesta) })) {
  const estado = new EstadoEdicion(puertos);
  render(Proveedor, { props: { componente: DialogoDiferencias, props: { estado, nombreDe: (id: string) => id } } });
  await estado.renombrar("d1", "tabla:public.clientes", "cuentas", "Renombrar clientes → cuentas");
  return { estado, puertos };
}

describe("DialogoDiferencias", () => {
  it("UI-TEST-041: agrupa por documento; las ambiguas y el texto libre salen sin marcar y deshabilitadas con motivo", async () => {
    await montarDialogo();
    const dialogo = await screen.findByRole("dialog", { name: "Renombrar clientes → cuentas" });
    expect(dialogo).toHaveTextContent("4 ocurrencias en 3 documentos. Revisa antes de aplicar.");
    expect(dialogo).toHaveTextContent("Se creará un punto recuperable.");
    const ambigua = within(dialogo).getByRole("checkbox", { name: /participant clientes/ });
    expect(ambigua).toBeDisabled();
    expect(ambigua).not.toBeChecked();
    expect(document.getElementById(ambigua.getAttribute("aria-describedby")!)).toHaveTextContent(/Ambigua\..*otro lenguaje/);
    const comentario = within(dialogo).getByRole("checkbox", { name: /%% clientes/ });
    expect(comentario).toBeDisabled();
    expect(within(dialogo).getAllByRole("checkbox", { checked: true })).toHaveLength(2);
    expect(within(dialogo).getByRole("button", { name: "Aplicar 2 cambios" })).toBeEnabled();
  });

  it("el foco inicial está en la primera casilla y Aplicar envía solo lo marcado", async () => {
    const { puertos } = await montarDialogo();
    const dialogo = await screen.findByRole("dialog", { name: "Renombrar clientes → cuentas" });
    const primera = within(dialogo).getAllByRole("checkbox")[0]!;
    await waitFor(() => expect(primera).toHaveFocus());
    await fireEvent.click(within(dialogo).getAllByRole("checkbox")[1]!);
    await fireEvent.click(within(dialogo).getByRole("button", { name: "Aplicar 1 cambio" }));
    await waitFor(() => expect(puertos.aplicar).toHaveBeenCalledWith("p1", { ocurrencias: [0] }));
  });

  it("con todo desmarcado no se puede aplicar, porque una selección vacía aplicaría lo propuesto", async () => {
    await montarDialogo();
    const dialogo = await screen.findByRole("dialog", { name: "Renombrar clientes → cuentas" });
    for (const c of within(dialogo).getAllByRole("checkbox", { checked: true })) await fireEvent.click(c);
    expect(within(dialogo).getByRole("button", { name: "Aplicar 0 cambios" })).toBeDisabled();
  });

  it("Cancelar descarta la propuesta y no aplica nada", async () => {
    const { puertos, estado } = await montarDialogo();
    const dialogo = await screen.findByRole("dialog", { name: "Renombrar clientes → cuentas" });
    await fireEvent.click(within(dialogo).getByRole("button", { name: "Cancelar" }));
    await waitFor(() => expect(puertos.descartar).toHaveBeenCalledWith("p1"));
    expect(puertos.aplicar).not.toHaveBeenCalled();
    expect(estado.revision).toBeNull();
  });

  it("UI-TEST-044: con un grupo bloqueado se muestran los estados y el informe nombra el bloqueado tras aplicar los seguros", async () => {
    const propuesta = propuestaVacia({
      requiereRevision: true,
      documentos: [{ documentoId: "a.dbml", revisionBase: 1, regeneracion: true, diferencias: [{ desde: 0, hasta: 1, antes: "x", despues: "y" }] }],
      grupos: [
        { id: "g1", documentos: ["a.dbml"], estado: "aplicable" },
        { id: "g2", documentos: ["b.dbml"], estado: "bloqueado", motivo: "solo-lectura" },
      ],
    });
    const puertos = puertosEdicion({
      proponer: () => Promise.resolve(propuesta),
      aplicar: vi.fn(() => Promise.resolve(aplicacion({ grupos: [{ grupoId: "g1", estado: "aplicado" }, { grupoId: "g2", estado: "omitido", motivo: "solo-lectura" }] }))),
    });
    const estado = new EstadoEdicion(puertos);
    render(Proveedor, { props: { componente: DialogoDiferencias, props: { estado, nombreDe: (id: string) => id } } });
    await estado.proponer({ tipo: "borrar-tabla", documentoId: "a.dbml", revision: 1 }, "Borrar");
    const dialogo = await screen.findByRole("dialog", { name: "Borrar" });
    const grupos = within(dialogo).getByTestId("grupos");
    expect(grupos).toHaveTextContent("Aplicable");
    expect(grupos).toHaveTextContent("Bloqueado");
    expect(grupos).toHaveTextContent("Bloqueado: el documento es de solo lectura.");
    await fireEvent.click(within(dialogo).getByRole("button", { name: "Aplicar 1 cambio" }));
    await waitFor(() => expect(estado.informe?.omitidos).toEqual([{ grupoId: "g2", documentos: ["b.dbml"], motivo: "solo-lectura", codigo: undefined }]));
    expect(estado.informe?.aplicados).toBe(1);
  });

  it("UI-TEST-084: nombra las otras tablas que comparten la definición y confirma al aplicar", async () => {
    const propuesta = propuestaVacia({
      requiereRevision: true,
      tablasAfectadas: ["pedidos", "ventas.lineas"],
      documentos: [{ documentoId: "d1", revisionBase: 1, regeneracion: false, diferencias: [{ desde: 0, hasta: 1, antes: "x", despues: "y" }] }],
    });
    const { puertos } = await montarDialogo(propuesta);
    const dialogo = await screen.findByRole("dialog", { name: "Renombrar clientes → cuentas" });
    const aviso = within(dialogo).getByRole("alert");
    expect(aviso).toHaveTextContent("Este cambio afecta también a otras tablas que comparten la definición:");
    expect(within(aviso).getAllByRole("listitem").map((l) => l.textContent)).toEqual(["pedidos", "ventas.lineas"]);
    expect(puertos.aplicar).not.toHaveBeenCalled();
    await fireEvent.click(within(dialogo).getByRole("button", { name: "Aplicar 1 cambio" }));
    await waitFor(() => expect(puertos.aplicar).toHaveBeenCalledWith("p1", { confirmarAfectadas: true }));
  });

  it("UI-TEST-090: muestra las expresiones que no se reescriben y confirma al aplicar", async () => {
    const propuesta = propuestaVacia({
      requiereRevision: true,
      expresionesAfectadas: [{ origen: "clientes", expresion: "edad > 0" }],
      documentos: [{ documentoId: "d1", revisionBase: 1, regeneracion: false, diferencias: [{ desde: 0, hasta: 1, antes: "x", despues: "y" }] }],
    });
    const { puertos } = await montarDialogo(propuesta);
    const dialogo = await screen.findByRole("dialog", { name: "Renombrar clientes → cuentas" });
    const aviso = within(dialogo).getByRole("alert");
    expect(aviso).toHaveTextContent("Estas expresiones usan el nombre anterior y no se reescriben:");
    expect(within(aviso).getByRole("listitem")).toHaveTextContent("clientes: edad > 0");
    await fireEvent.click(within(dialogo).getByRole("button", { name: "Aplicar 1 cambio" }));
    await waitFor(() => expect(puertos.aplicar).toHaveBeenCalledWith("p1", { confirmarAfectadas: true }));
  });

  it("UI-TEST-091: sin ocurrencias ni grupos el botón cuenta los cambios listados, no los documentos", async () => {
    const d = { desde: 0, hasta: 1, antes: "x", despues: "y" };
    const { puertos } = await montarDialogo(propuestaVacia({
      requiereRevision: true,
      documentos: [{ documentoId: "d1", revisionBase: 1, regeneracion: false, diferencias: [d, { ...d, desde: 2, hasta: 3 }, { ...d, desde: 4, hasta: 5 }] }],
    }));
    const dialogo = await screen.findByRole("dialog", { name: "Renombrar clientes → cuentas" });
    expect(within(dialogo).queryByRole("alert")).toBeNull();
    await fireEvent.click(within(dialogo).getByRole("button", { name: "Aplicar 3 cambios" }));
    await waitFor(() => expect(puertos.aplicar).toHaveBeenCalledWith("p1", {}));
  });
});

// 006 RF-055h · Columnas DBML en la sección «Edición».
const COLUMNAS_DBML = [
  { lenguaje: "dbml", operacion: "mover", estado: "admitida" },
  { lenguaje: "dbml", operacion: "estilo", estado: "admitida" },
  { lenguaje: "dbml", operacion: "renombrar-columna", estado: "admitida" },
  { lenguaje: "dbml", operacion: "cambiar-tipo", estado: "admitida" },
  { lenguaje: "dbml", operacion: "cambiar-nulabilidad", estado: "admitida" },
  { lenguaje: "dbml", operacion: "borrar-columna", estado: "admitida-con-diferencias" },
] as const;

function montarColumna(opts: { soloLectura?: boolean; pk?: boolean; nulable?: boolean } = {}) {
  const p = puertosEdicion({ capacidades: vi.fn(() => Promise.resolve([...COLUMNAS_DBML])) });
  const estado = new EstadoEdicion(p);
  const estadoLienzo = new EstadoLienzo(lienzo(), "d1");
  const id = "columna:public.clientes.nombre";
  estadoLienzo.seleccion.fijar([id]);
  const escena = escenaDe("vigente");
  escena.elementos.push({ id, tipo: "columna", geometria: g, etiqueta: "nombre", padre: "tabla:public.clientes" });
  const detalle = new Map([["tabla:public.clientes", { id: "tabla:public.clientes", indices: [], columnas: [{ id, nombre: "nombre", tipo: "varchar", nulable: opts.nulable ?? true, pk: opts.pk ?? false, unica: false, incremento: false }] }]]);
  render(Proveedor, { props: { componente: InspectorEdicion, props: { estado, estadoLienzo, escena, documentoId: "d1", revision: 1, soloLectura: opts.soloLectura ?? false, nombreDe: (x: string) => x, detalle } } });
  return { p, estado, id };
}

describe("InspectorEdicion · columnas (RF-055h)", () => {
  it("nombra la columna y no ofrece mover ni estilo", async () => {
    montarColumna();
    expect(await screen.findByRole("button", { name: "Borrar columna" })).toBeEnabled();
    expect(screen.getByRole("heading", { name: "Columna clientes.nombre" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Mover" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Estilo" })).toBeNull();
  });

  it("cambia el tipo y la nulabilidad con los parámetros de la operación", async () => {
    const { p, id } = montarColumna();
    const campo = await screen.findByRole("textbox", { name: "Tipo de dato" });
    expect(campo).toHaveValue("varchar");
    await fireEvent.input(campo, { target: { value: "text" } });
    await fireEvent.submit(campo.closest("form")!);
    await waitFor(() => expect(p.proponer).toHaveBeenCalledWith({ tipo: "cambiar-tipo", documentoId: "d1", revision: 1, elementoId: id, parametros: { tipo: "text" } }));
    await fireEvent.click(screen.getByRole("button", { name: "No permitir nulos (NOT NULL)" }));
    await waitFor(() => expect(p.proponer).toHaveBeenCalledWith({ tipo: "cambiar-nulabilidad", documentoId: "d1", revision: 1, elementoId: id, parametros: { nulable: "false" } }));
  });

  it("la clave primaria no admite cambiar la nulabilidad y lo explica", async () => {
    montarColumna({ pk: true, nulable: false });
    const boton = await screen.findByRole("button", { name: "Permitir nulos" });
    expect(boton).toBeDisabled();
    expect(document.getElementById(boton.getAttribute("aria-describedby")!)).toHaveTextContent("La clave primaria no admite nulos.");
  });

  it("en solo lectura todo aparece deshabilitado con su motivo", async () => {
    montarColumna({ soloLectura: true });
    for (const nombre of ["Borrar columna", "Cambiar tipo", "No permitir nulos (NOT NULL)", "Renombrar columna (F2)"]) {
      const boton = await screen.findByRole("button", { name: nombre });
      expect(boton).toBeDisabled();
      expect(document.getElementById(boton.getAttribute("aria-describedby")!)).toHaveTextContent("solo lectura");
    }
    expect(screen.getByRole("textbox", { name: "Tipo de dato" })).toBeDisabled();
  });
});
