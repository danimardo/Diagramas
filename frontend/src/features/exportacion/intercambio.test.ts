// 011 T022 · Exportar, Publicar y Revisión de importación con puertos
// simulados (UI-TEST-053 a 057 a nivel de componente; los recorridos con Go
// real están en tests/e2e/intercambio.spec.ts).
import { fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import { FalloDominio } from "../../shared/puertos";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import Revision from "../importacion/Revision.svelte";
import Arnes from "./ArnesIntercambio.svelte";
import Exportar from "./Exportar.svelte";
import Publicar from "./Publicar.svelte";
import { fijarNivelVisto, nivelExportacionVisto } from "../lienzo/nivel-visto";
import { crearDoblesIntercambio, plan } from "./dobles";

const t = CATALOGOS.es;
afterEach(() => document.body.replaceChildren());

const documento = { id: "d1", nombre: "ventas.dbml", tipo: "dbml", proyectoId: "p1" };
const montar = (componente: unknown, props: Record<string, unknown>) => render(Proveedor, { props: { componente: Arnes, props: { componente, props } } });

describe("Exportar (UI-SCR-006)", () => {
  it("014 T029: la casilla de definiciones solo aparece en PDF, desmarcada", async () => {
    const d = crearDoblesIntercambio();
    montar(Exportar, { puertos: d.puertos, documento });
    expect(screen.queryByLabelText(t["ix.definiciones"])).toBeNull();
    await fireEvent.click(screen.getByRole("radio", { name: "PDF" }));
    expect((screen.getByLabelText(t["ix.definiciones"]) as HTMLInputElement).checked).toBe(false);
    await fireEvent.input(screen.getByLabelText(t["ix.exportar.destino"]), { target: { value: "C:/salida" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.exportar.accion"] }));
    await waitFor(() => expect(d.planificar).toHaveBeenCalledTimes(1));
    expect(d.planificar.mock.calls[0]![0]).not.toHaveProperty("incluirDefiniciones");
    localStorage.clear();
  });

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
    d.planificar.mockResolvedValue(plan({ entradas: [{ documento: "d1", nombre: "ventas", formato: "png", destino: "ventas.png", paginas: 0, existe: true, anchoPx: 0, altoPx: 0 }] }));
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

// 011 T032 y T033: opciones de imagen, dimensiones, tema «actual» y
// exportación incompleta con confirmación (RF-041, RF-042, RF-053).
describe("Exportar · opciones de imagen e incompleto", () => {
  const destino = () => fireEvent.input(screen.getByLabelText(t["ix.exportar.destino"]), { target: { value: "C:/salida" } });
  const exportarYa = () => fireEvent.click(screen.getByRole("button", { name: t["ix.exportar.accion"] }));
  const campo = (c: keyof typeof t) => screen.getByLabelText(t[c]) as HTMLInputElement;

  it("un ancho sustituye a la escala y deshabilita alto y DPI; el fondo se envía", async () => {
    const d = crearDoblesIntercambio();
    montar(Exportar, { puertos: d.puertos, documento });
    await fireEvent.input(campo("ix.exportar.ancho"), { target: { value: "300" } });
    for (const c of ["ix.exportar.escala", "ix.exportar.alto", "ix.exportar.dpi"] as const) expect(campo(c).disabled, c).toBe(true);
    await fireEvent.change(campo("ix.exportar.fondo"), { target: { value: "#ffffff" } });
    await destino();
    await exportarYa();
    await waitFor(() => expect(d.planificar).toHaveBeenCalledWith(expect.objectContaining({ opciones: { tema: "claro", ancho: 300, fondo: "#ffffff" } })));
  });

  it("JPEG ofrece calidad y no fondo transparente", async () => {
    const d = crearDoblesIntercambio();
    montar(Exportar, { puertos: d.puertos, documento });
    await fireEvent.click(screen.getByRole("radio", { name: "JPEG" }));
    expect([...(campo("ix.exportar.fondo") as unknown as HTMLSelectElement).options].map((o) => o.value)).not.toContain("transparente");
    await fireEvent.input(campo("ix.exportar.calidad"), { target: { value: "80" } });
    await destino();
    await exportarYa();
    await waitFor(() => expect(d.planificar).toHaveBeenCalledWith(expect.objectContaining({ opciones: { tema: "claro", escalaImagen: 2, calidad: 80 } })));
  });

  it("muestra las dimensiones y el aviso de memoria antes de exportar", async () => {
    const d = crearDoblesIntercambio();
    d.dimensiones.mockResolvedValue({ ancho: 12000, alto: 9000, memoriaMb: 906, avisos: [{ codigo: "EXP-MEMORIA", parametros: { mb: "906" } }] });
    montar(Exportar, { puertos: d.puertos, documento });
    expect(await screen.findByText(t["ix.exportar.dimensiones"].replace("{ancho}", "12000").replace("{alto}", "9000"))).toBeTruthy();
    expect(screen.getByText(t["ix.aviso.memoria"].replace("{mb}", "906"))).toBeTruthy();
    expect(d.dimensiones).toHaveBeenCalledWith("p1", "d1", { tema: "claro", escalaImagen: 2 });
    expect(d.exportar).not.toHaveBeenCalled();
  });

  it("el tema «actual» se resuelve al del editor", async () => {
    document.documentElement.dataset.theme = "dark";
    try {
      const d = crearDoblesIntercambio();
      montar(Exportar, { puertos: d.puertos, documento });
      await fireEvent.change(campo("ix.exportar.tema"), { target: { value: "actual" } });
      await destino();
      await exportarYa();
      await waitFor(() => expect(d.planificar).toHaveBeenCalledWith(expect.objectContaining({ opciones: { tema: "oscuro", escalaImagen: 2 } })));
    } finally {
      delete document.documentElement.dataset.theme;
    }
  });

  it("sin gráfico: «de todos modos» pide confirmación, solo habilita PDF y marca el resultado", async () => {
    const d = crearDoblesIntercambio();
    montar(Exportar, { puertos: d.puertos, documento, motivoSinGrafico: "DBML-SINTAXIS" });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.exportar.deTodosModos"] }));
    expect((screen.getByRole("radio", { name: "PDF" }) as HTMLInputElement).disabled).toBe(true);
    await fireEvent.click(screen.getByRole("button", { name: t["ix.exportar.confirmarIncompleto"] }));
    expect((screen.getByRole("radio", { name: "PDF" }) as HTMLInputElement).checked).toBe(true);
    for (const f of ["PNG", "SVG", "Draw.io"]) expect((screen.getByRole("radio", { name: f }) as HTMLInputElement).disabled, f).toBe(true);
    await destino();
    await exportarYa();
    await waitFor(() => expect(d.exportar).toHaveBeenCalledWith("plan-1", { sobrescribir: false, permitirParcial: true }));
    expect(d.planificar).toHaveBeenCalledWith(expect.objectContaining({ formatos: ["pdf"], incompleto: true }));
    d.emitir({ tareaId: "t1", hechas: 1, total: 1, terminada: true, resultados: [{ documento: "d1", formato: "pdf", destino: "ventas.pdf", estado: "incompleto", omisiones: ["d1"], avisos: [] }] });
    expect(await screen.findByText(t["ix.exportar.exitoIncompleto"].replace("{destino}", "ventas.pdf"))).toBeTruthy();
  });

  it("con gráfico parcial, la confirmación habilita también las imágenes", async () => {
    const d = crearDoblesIntercambio();
    montar(Exportar, { puertos: d.puertos, documento, motivoSinGrafico: "BPMN-RAMA-SIN-DESTINO", dibujoParcial: true });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.exportar.deTodosModos"] }));
    await fireEvent.click(screen.getByRole("button", { name: t["ix.exportar.confirmarIncompleto"] }));
    expect((screen.getByRole("radio", { name: "PNG" }) as HTMLInputElement).disabled).toBe(false);
    expect((screen.getByRole("radio", { name: "Draw.io" }) as HTMLInputElement).disabled).toBe(true);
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

  it("014 T029: «Incluir definiciones completas» empieza desmarcada y solo viaja si se marca", async () => {
    const d = crearDoblesIntercambio();
    montar(Publicar, { puertos: d.puertos, proyecto, onCerrar: () => {} });
    const definiciones = (await screen.findByLabelText(t["ix.definiciones"])) as HTMLInputElement;
    expect(definiciones.checked).toBe(false);
    await fireEvent.click(screen.getByLabelText("modelos/a.dbml"));
    await fireEvent.input(screen.getByLabelText(t["ix.exportar.destino"]), { target: { value: "C:/salida" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.publicar.calcular"] }));
    await waitFor(() => expect(d.planificar).toHaveBeenCalledTimes(1));
    expect(d.planificar.mock.calls[0]![0]).not.toHaveProperty("incluirDefiniciones");
    await fireEvent.click(definiciones);
    await fireEvent.click(screen.getByRole("button", { name: t["ix.publicar.calcular"] }));
    await waitFor(() => expect(d.planificar).toHaveBeenCalledTimes(2));
    expect(d.planificar.mock.calls[1]![0]).toMatchObject({ incluirDefiniciones: true });
  });

  it("es el contenido de una pestaña, no un diálogo, y «Cancelar» la cierra", async () => {
    const d = crearDoblesIntercambio();
    let cerrada = 0;
    montar(Publicar, { puertos: d.puertos, proyecto, onCerrar: () => cerrada++ });
    expect(await screen.findByRole("heading", { name: t["ix.publicar.titulo"] })).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
    await fireEvent.click(screen.getByRole("button", { name: t["comun.cancelar"] }));
    expect(cerrada).toBe(1);
  });

  it("UI-TEST-056: un documento excluido por el perfil se ve marcado y no se puede seleccionar", async () => {
    const d = crearDoblesIntercambio();
    montar(Publicar, { puertos: d.puertos, proyecto, onCerrar: () => {} });
    await fireEvent.change(await screen.findByLabelText(t["ix.publicar.perfil"]), { target: { value: "publico" } });
    const b = (await screen.findByLabelText("modelos/b.dbml")) as HTMLInputElement;
    await waitFor(() => expect(b.disabled).toBe(true));
    expect(b.checked).toBe(false);
    expect(screen.getByText(t["ix.publicar.excluido"])).toBeTruthy();
    expect((screen.getByLabelText("modelos/a.dbml") as HTMLInputElement).checked).toBe(true);
    expect((screen.getByLabelText(t["ix.publicar.fuente"]) as HTMLInputElement).disabled).toBe(true);
  });

  const elegirPerfil = async (nombre: string) => fireEvent.change(await screen.findByLabelText(t["ix.publicar.perfil"]), { target: { value: nombre } });
  const casilla = (ruta: string) => screen.getByLabelText(ruta) as HTMLInputElement;

  it("RF-034: guarda la selección manual como perfil y queda elegido", async () => {
    const d = crearDoblesIntercambio();
    montar(Publicar, { puertos: d.puertos, proyecto, onCerrar: () => {} });
    await fireEvent.click(await screen.findByLabelText("modelos/a.dbml"));
    await fireEvent.click(screen.getByRole("button", { name: t["ix.perfil.guardar"] }));
    await fireEvent.input(screen.getByLabelText(t["ix.perfil.nombre"]), { target: { value: "cliente" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.perfil.confirmarGuardar"] }));
    await waitFor(() => expect(d.guardarPerfil).toHaveBeenCalled());
    expect(d.guardarPerfil).toHaveBeenCalledWith("p1", { nombre: "cliente", manual: ["modelos/a.dbml"], excluidos: [], fuente: true, sql: false, formatos: ["pdf"], tema: "claro", pagina: "A4" });
    await waitFor(() => expect((screen.getByLabelText(t["ix.publicar.perfil"]) as HTMLSelectElement).value).toBe("cliente"));
    await waitFor(() => expect(casilla("modelos/a.dbml").checked).toBe(true));
  });

  it("RF-035: con filtros la selección es dinámica, la calcula Go y se guarda así", async () => {
    const d = crearDoblesIntercambio();
    montar(Publicar, { puertos: d.puertos, proyecto, onCerrar: () => {} });
    await fireEvent.input(await screen.findByLabelText(t["ix.filtro.carpetas"]), { target: { value: "modelos, docs" } });
    await waitFor(() => expect(casilla("modelos/b.dbml").checked).toBe(true));
    expect(casilla("modelos/b.dbml").disabled).toBe(true);
    await fireEvent.click(screen.getByRole("button", { name: t["ix.perfil.guardar"] }));
    await fireEvent.input(screen.getByLabelText(t["ix.perfil.nombre"]), { target: { value: "cliente" } });
    await fireEvent.input(screen.getByLabelText(t["ix.perfil.excluir"]), { target: { value: "modelos/b.dbml\n\n" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.perfil.confirmarGuardar"] }));
    await waitFor(() => expect(d.guardarPerfil).toHaveBeenCalled());
    const perfil = d.guardarPerfil.mock.calls[0]![1];
    expect(perfil).toMatchObject({ manual: [], dinamica: { carpetas: ["modelos", "docs"], nombres: [], tipos: [], etiquetas: [] }, excluidos: ["modelos/b.dbml"] });
    await waitFor(() => expect(casilla("modelos/b.dbml").checked).toBe(false));
  });

  it("UI-TEST-092: las etiquetas de los documentos son filtros y se guardan en el perfil", async () => {
    const d = crearDoblesIntercambio();
    const conEtiquetas = { ...proyecto, documentos: proyecto.documentos.map((x) => ({ ...x, etiquetas: x.id === "a" ? ["cliente"] : [] })) };
    montar(Publicar, { puertos: d.puertos, proyecto: conEtiquetas, onCerrar: () => {} });
    await fireEvent.click(await screen.findByLabelText("cliente"));
    await waitFor(() => expect(d.seleccion).toHaveBeenCalledWith("p1", expect.objectContaining({ dinamica: expect.objectContaining({ etiquetas: ["cliente"] }) })));
  });

  const escribir = (clave: keyof typeof t, value: string) => fireEvent.input(screen.getByLabelText(t[clave]), { target: { value } });

  it("UI-TEST-093: la identidad escrita viaja al plan y al perfil, y el contraste bajo se avisa", async () => {
    const d = crearDoblesIntercambio();
    d.planificar.mockResolvedValue(plan({ avisos: [{ codigo: "EXP-CONTRASTE", parametros: { campo: "colorTexto", ratio: "1.2", minimo: "4.5" } }] }));
    montar(Publicar, { puertos: d.puertos, proyecto, onCerrar: () => {} });
    await fireEvent.click(await screen.findByLabelText("modelos/a.dbml"));
    await escribir("ix.identidad.logotipo", "recursos/logo.png");
    await escribir("ix.identidad.colorTexto", "#eeeeee");
    await fireEvent.change(screen.getByLabelText(t["ix.identidad.tipografiaTitulos"]), { target: { value: "JetBrains Mono" } });
    await escribir("ix.identidad.encabezado", "Cliente");
    await escribir("ix.identidad.pie", "Reservado");
    await escribir("ix.identidad.descripcion", "Resumen");
    await escribir("ix.identidad.autor", "Ana Ruiz");
    await escribir("ix.exportar.destino", "C:/salida");
    await fireEvent.click(screen.getByRole("button", { name: t["ix.publicar.calcular"] }));
    await waitFor(() => expect(d.planificar).toHaveBeenCalled());
    const identidad = { logotipo: "recursos/logo.png", colorTexto: "#eeeeee", tipografiaTitulos: "JetBrains Mono", encabezado: "Cliente", pie: "Reservado", descripcion: "Resumen", autor: "Ana Ruiz" };
    expect(d.planificar.mock.calls[0]![0].opciones.identidad).toEqual(identidad);
    expect(await screen.findByText(t["ix.aviso.contraste"].replace("{campo}", t["ix.identidad.colorTexto"]).replace("{ratio}", "1.2").replace("{minimo}", "4.5"))).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: t["ix.perfil.guardar"] }));
    await escribir("ix.perfil.nombre", "cliente");
    await fireEvent.click(screen.getByRole("button", { name: t["ix.perfil.confirmarGuardar"] }));
    await waitFor(() => expect(d.guardarPerfil).toHaveBeenCalled());
    expect(d.guardarPerfil.mock.calls[0]![1].identidad).toEqual(identidad);
    // Al elegir otro perfil los campos son los suyos; al volver, los guardados.
    await elegirPerfil("publico");
    await waitFor(() => expect((screen.getByLabelText(t["ix.identidad.autor"]) as HTMLInputElement).value).toBe(""));
    await elegirPerfil("cliente");
    await waitFor(() => expect((screen.getByLabelText(t["ix.identidad.autor"]) as HTMLInputElement).value).toBe("Ana Ruiz"));
  });

  it("borra el perfil elegido solo tras confirmarlo y muestra el fallo al guardar", async () => {
    const d = crearDoblesIntercambio();
    montar(Publicar, { puertos: d.puertos, proyecto, onCerrar: () => {} });
    expect(screen.queryByRole("button", { name: t["ix.perfil.borrar"] })).toBeNull();
    await elegirPerfil("publico");
    await fireEvent.click(screen.getByRole("button", { name: t["ix.perfil.borrar"] }));
    expect(d.borrarPerfil).not.toHaveBeenCalled();
    await fireEvent.click(screen.getByRole("button", { name: t["ix.perfil.confirmarBorrar"] }));
    await waitFor(() => expect(d.borrarPerfil).toHaveBeenCalledWith("p1", "publico"));
    await waitFor(() => expect(screen.queryByRole("option", { name: "publico" })).toBeNull());
    expect((screen.getByLabelText(t["ix.publicar.perfil"]) as HTMLSelectElement).value).toBe("");

    d.guardarPerfil.mockRejectedValueOnce(new FalloDominio({ codigo: "EXP-PERFIL-NO-VALIDO" }));
    await fireEvent.click(screen.getByRole("button", { name: t["ix.perfil.guardar"] }));
    await fireEvent.input(screen.getByLabelText(t["ix.perfil.nombre"]), { target: { value: "con espacio" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.perfil.confirmarGuardar"] }));
    expect((await screen.findByRole("alert")).textContent).toContain(t["error.EXP-PERFIL-NO-VALIDO"]);
    // El formulario sigue abierto para corregirlo.
    expect(screen.getByLabelText(t["ix.perfil.nombre"])).toBeTruthy();
  });

  it("UI-TEST-055: avisa del texto ilegible y ofrece el mosaico; las páginas se ven antes de generar", async () => {
    const d = crearDoblesIntercambio();
    d.planificar.mockResolvedValue(
      plan({
        entradas: [{ documento: "consolidado", nombre: "Ventas", formato: "pdf", destino: "ventas.pdf", paginas: 4, existe: false, anchoPx: 0, altoPx: 0 }],
        avisos: [{ codigo: "EXP-TEXTO-ILEGIBLE", parametros: { pt: "4.2", umbral: "10" } }],
      }),
    );
    montar(Publicar, { puertos: d.puertos, proyecto, onCerrar: () => {} });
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
    d.planificar.mockResolvedValue(plan({ entradas: [{ documento: "consolidado", nombre: "V", formato: "pdf", destino: "v.pdf", paginas: 3, existe: false, anchoPx: 0, altoPx: 0 }], incompletos: ["a"] }));
    montar(Publicar, { puertos: d.puertos, proyecto, onCerrar: () => {} });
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
    expect((screen.getByLabelText(t["ix.importar.dialecto"]) as HTMLSelectElement).value).toBe("postgres");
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

// 011 T040 · Nivel de detalle: «como se ve» por omisión (RF-042a, 27-12-2026).
describe("Exportar · nivel de detalle", () => {
  const exportar = async () => {
    await fireEvent.input(screen.getByLabelText(t["ix.exportar.destino"]), { target: { value: "C:/salida" } });
    await fireEvent.click(screen.getByRole("button", { name: t["ix.exportar.accion"] }));
  };
  const elegir = (v: string) => fireEvent.change(screen.getByLabelText(t["ix.exportar.nivel"]), { target: { value: v } });

  it("completo no añade la opción; «claves» y «como se ve» viajan a Go", async () => {
    fijarNivelVisto("d1", "esquematico");
    for (const [eleccion, esperado] of [["completo", undefined], ["claves", "claves"], [undefined, "titulos"]] as const) {
      const d = crearDoblesIntercambio();
      montar(Exportar, { puertos: d.puertos, documento });
      expect((screen.getByLabelText(t["ix.exportar.nivel"]) as HTMLSelectElement).value).toBe("como");
      if (eleccion) await elegir(eleccion);
      await exportar();
      await waitFor(() => expect(d.planificar).toHaveBeenCalled());
      expect(d.planificar.mock.calls[0]![0].opciones.nivel).toBe(esperado);
      document.body.replaceChildren();
      localStorage.clear();
    }
  });

  it("«como se ve» distingue el nivel compacto, que no lleva tipos", () => {
    for (const [visto, esperado] of [["esquematico", "titulos"], ["relaciones", "claves"], ["compacto", "compacto"], ["completo", "completo"], ["detallado", "completo"]] as const) {
      fijarNivelVisto("d2", visto);
      expect(nivelExportacionVisto("d2")).toBe(esperado);
    }
    expect(nivelExportacionVisto("sin-lienzo")).toBe("completo");
  });

  it("solo se ofrece en DBML con formato de dibujo", async () => {
    montar(Exportar, { puertos: crearDoblesIntercambio().puertos, documento });
    await fireEvent.click(screen.getByRole("radio", { name: "Draw.io" }));
    expect(screen.queryByLabelText(t["ix.exportar.nivel"])).toBeNull();
    document.body.replaceChildren();
    localStorage.clear();
    montar(Exportar, { puertos: crearDoblesIntercambio().puertos, documento: { ...documento, tipo: "bpmn" } });
    expect(screen.queryByLabelText(t["ix.exportar.nivel"])).toBeNull();
  });
});
