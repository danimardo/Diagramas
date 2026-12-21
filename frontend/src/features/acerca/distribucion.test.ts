// 016 T011 (interfaz), T017 · Acerca de, diagnóstico, política y
// actualización con puertos simulados (UI-TEST-060 a UI-TEST-063 a nivel de
// componente; T034: las comprobaciones nativas van aparte).
import { fireEvent, render, screen, waitFor, within } from "@testing-library/svelte";
import { afterEach, describe, expect, it } from "vitest";
import Proveedor from "../../aislado/Proveedor.svelte";
import { CATALOGOS } from "../../shared/i18n/index.svelte";
import { estadoActualizacionDTO, estadoPoliticaDTO } from "../../shared/contratos-distribucion";
import AcercaDe from "../ventana/AcercaDe.svelte";
import Diagnostico from "./Diagnostico.svelte";
import BandaPolitica from "../politica/BandaPolitica.svelte";
import AvisosActualizacion from "../actualizacion/AvisosActualizacion.svelte";
import IndicadorActualizacion from "../actualizacion/IndicadorActualizacion.svelte";
import { EstadoDistribucion } from "../actualizacion/distribucion.svelte";
import { crearDoblesDistribucion, estadoActualizacion, estadoPolitica } from "./dobles";

const t = CATALOGOS.es;
afterEach(() => document.body.replaceChildren());

describe("Acerca de (UI-SCR-005, UI-SCR-025, UI-TEST-062)", () => {
  it("muestra versión y licencia, y Novedades termina en la versión instalada", async () => {
    const d = crearDoblesDistribucion();
    render(Proveedor, { props: { componente: AcercaDe, props: { open: true, version: "0.2.0", puertos: d.puertos } } });
    expect(await screen.findByText(t["acerca.version"].replace("{version}", "0.2.0"))).toBeTruthy();
    expect(screen.getByText(t["acerca.licencia"].replace("{licencia}", "Apache-2.0"))).toBeTruthy();
    await fireEvent.click(screen.getByRole("tab", { name: t["acerca.pestana.novedades"] }));
    const versiones = screen.getAllByRole("heading", { level: 3 }).map((h) => h.textContent);
    expect(versiones).toEqual(["Versión 0.2.0", "Versión 0.1.0"]);
  });

  it("lista las licencias de terceros con su texto", async () => {
    const d = crearDoblesDistribucion();
    render(Proveedor, { props: { componente: AcercaDe, props: { open: true, version: "0.2.0", puertos: d.puertos } } });
    await screen.findByText(t["acerca.version"].replace("{version}", "0.2.0"));
    await fireEvent.click(screen.getByRole("tab", { name: t["acerca.pestana.licencias"] }));
    expect(screen.getByText("2 componentes de terceros")).toBeTruthy();
    expect(screen.getByText("zod 4.6.7 · MIT")).toBeTruthy();
    expect(screen.getByText("Permission is hereby granted")).toBeTruthy();
  });

  it("sin puertos o con fallo muestra la versión y un aviso, sin romper", async () => {
    const d = crearDoblesDistribucion();
    d.fallarAcerca = true;
    render(Proveedor, { props: { componente: AcercaDe, props: { open: true, version: "0.2.0", puertos: d.puertos } } });
    expect(await screen.findByText(t["acerca.error"])).toBeTruthy();
    expect(screen.getByText(t["acerca.version"].replace("{version}", "0.2.0"))).toBeTruthy();
  });
});

describe("Diagnóstico (UI-SCR-023, UI-SCR-024, UI-TEST-063)", () => {
  it("tabla con encabezados de columna, filtro por nivel con teclado y sin acción de envío", async () => {
    const d = crearDoblesDistribucion();
    render(Proveedor, { props: { componente: Diagnostico, props: { open: true, puertos: d.puertos.diagnostico } } });
    const tabla = await screen.findByRole("table");
    const columnas = within(tabla).getAllByRole("columnheader").map((c) => c.textContent?.trim());
    expect(columnas).toEqual([t["diag.col.instante"], t["diag.col.nivel"], t["diag.col.codigo"], t["diag.col.campos"]]);
    expect(within(tabla).getAllByRole("row")).toHaveLength(3);
    const error = screen.getByRole("checkbox", { name: "ERROR" });
    error.focus();
    await fireEvent.click(error);
    await fireEvent.submit(screen.getByRole("search"));
    await waitFor(() => expect(within(screen.getByRole("table")).getAllByRole("row")).toHaveLength(2));
    expect(d.filtros.at(-1)).toMatchObject({ niveles: ["ERROR"] });
    expect(screen.queryByRole("button", { name: /enviar/i })).toBeNull();
  });

  it("muestra la vista previa del paquete y lo guarda en local", async () => {
    const d = crearDoblesDistribucion();
    render(Proveedor, { props: { componente: Diagnostico, props: { open: true, puertos: d.puertos.diagnostico } } });
    await fireEvent.click(await screen.findByRole("button", { name: t["diag.crearPaquete"] }));
    expect(await screen.findByText("resumen.json")).toBeTruthy();
    expect(screen.getByText('{"sistema":"Windows 11"}')).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: t["diag.guardarEn"] }));
    await waitFor(() => expect(d.guardados).toBe(1));
    expect(await screen.findByText(t["diag.guardado"])).toBeTruthy();
  });

  it("sin eventos muestra el estado vacío", async () => {
    const d = crearDoblesDistribucion();
    d.registros = { total: 0, entradas: [] };
    render(Proveedor, { props: { componente: Diagnostico, props: { open: true, puertos: d.puertos.diagnostico } } });
    expect(await screen.findByText(t["diag.vacio"])).toBeTruthy();
  });
});

describe("Política de versión mínima (UI-EST-012, UI-TEST-061)", () => {
  it("con trabajo en curso avisa y, al terminar, pasa a modo restringido", async () => {
    const d = crearDoblesDistribucion();
    const est = new EstadoDistribucion(d.puertos);
    const liberar = est.conectar();
    render(Proveedor, { props: { componente: BandaPolitica, props: { estado: est } } });
    d.emitirPolitica(estadoPolitica({ modo: "restringido", minima: "0.3.0", enCurso: 1 }));
    expect(await screen.findByText(t["politica.enCurso"].replace("{minima}", "0.3.0"))).toBeTruthy();
    d.emitirPolitica(estadoPolitica({ modo: "restringido", minima: "0.3.0", enCurso: 0 }));
    expect(await screen.findByText(t["politica.restringido.titulo"])).toBeTruthy();
    expect(screen.queryByText(t["politica.enCurso"].replace("{minima}", "0.3.0"))).toBeNull();
    liberar();
  });

  it("en modo normal solo muestra los avisos informativos en texto plano", async () => {
    const d = crearDoblesDistribucion();
    d.politica = estadoPolitica({ avisos: [{ tipo: "seguridad", texto: "<b>Actualice</b>" }] });
    const est = new EstadoDistribucion(d.puertos);
    const liberar = est.conectar();
    render(Proveedor, { props: { componente: BandaPolitica, props: { estado: est } } });
    expect(await screen.findByText("<b>Actualice</b>")).toBeTruthy();
    expect(screen.queryByText(t["politica.restringido.titulo"])).toBeNull();
    liberar();
  });

  it("el contrato acepta listas nulas de Go y rechaza modos desconocidos", () => {
    expect(estadoPoliticaDTO.parse({ modo: "normal", version: "0.1.0", enCurso: 0, bloqueadas: null, avisos: null }).avisos).toEqual([]);
    expect(estadoPoliticaDTO.safeParse({ modo: "otro", version: "0.1.0", enCurso: 0, bloqueadas: [], avisos: [] }).success).toBe(false);
  });
});

describe("Actualización (UI-DEC-016, UI-TEST-060)", () => {
  it("una firma inválida muestra el aviso y ningún indicador de «lista»", async () => {
    const d = crearDoblesDistribucion();
    const est = new EstadoDistribucion(d.puertos);
    const liberar = est.conectar();
    render(Proveedor, { props: { componente: IndicadorActualizacion, props: { estado: est } } });
    render(Proveedor, { props: { componente: AvisosActualizacion, props: { estado: est } } });
    d.emitirActualizacion(estadoActualizacion({ estado: "fallo", version: "0.3.0", error: "ACT-FIRMA" }));
    expect(await screen.findByText(t["act.firma.titulo"])).toBeTruthy();
    expect(screen.queryByRole("button", { name: /lista/ })).toBeNull();
    liberar();
  });

  it("lista: indicador, panel con bloqueos y «Reiniciar e instalar»", async () => {
    const d = crearDoblesDistribucion();
    const est = new EstadoDistribucion(d.puertos);
    const liberar = est.conectar();
    render(Proveedor, { props: { componente: IndicadorActualizacion, props: { estado: est } } });
    d.emitirActualizacion(estadoActualizacion({ estado: "lista", version: "0.3.0", notas: "- Mejoras.", bloqueos: [{ tipo: "proceso-cli", detalle: "PID 42" }] }));
    await fireEvent.click(await screen.findByRole("button", { name: t["act.indicador.lista"].replace("{version}", "0.3.0") }));
    expect(await screen.findByText(t["act.bloqueo.proceso-cli"], { exact: false })).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: t["act.instalar"] }));
    await waitFor(() => expect(d.instalaciones).toBe(1));
    liberar();
  });

  it("el contrato rechaza estados desconocidos", () => {
    expect(estadoActualizacionDTO.safeParse({ ...estadoActualizacion(), estado: "raro" }).success).toBe(false);
    expect(estadoActualizacionDTO.parse({ ...estadoActualizacion(), bloqueos: null }).bloqueos).toEqual([]);
  });
});

describe("Aviso de restauración (016 T026)", () => {
  it("avisa una sola vez, sin bloquear, con las versiones y se puede cerrar", async () => {
    const d = crearDoblesDistribucion();
    d.restauracion = { hay: true, versionFallida: "0.3.0", versionRestaurada: "0.2.0" };
    const est = new EstadoDistribucion(d.puertos);
    const liberar = est.conectar();
    render(Proveedor, { props: { componente: AvisosActualizacion, props: { estado: est } } });
    expect(await screen.findByText(t["act.restaurado.titulo"])).toBeTruthy();
    const texto = t["act.restaurado.texto"].replace("{fallida}", "0.3.0").replace("{restaurada}", "0.2.0");
    expect(screen.getByText(texto)).toBeTruthy();
    // No es modal: no hay diálogo ni se interrumpe la interfaz.
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.queryByRole("alertdialog")).toBeNull();
    await fireEvent.click(screen.getByRole("button", { name: t["act.restaurado.cerrar"] }));
    expect(screen.queryByText(t["act.restaurado.titulo"])).toBeNull();
    // Se pidió una vez; un segundo arranque no lo repite.
    expect(d.peticionesRestauracion).toBe(1);
    liberar();
    const est2 = new EstadoDistribucion(d.puertos);
    const liberar2 = est2.conectar();
    render(Proveedor, { props: { componente: AvisosActualizacion, props: { estado: est2 } } });
    await waitFor(() => expect(d.peticionesRestauracion).toBe(2));
    expect(screen.queryByText(t["act.restaurado.titulo"])).toBeNull();
    liberar2();
  });

  it("sin restauración no muestra nada", async () => {
    const d = crearDoblesDistribucion();
    const est = new EstadoDistribucion(d.puertos);
    const liberar = est.conectar();
    render(Proveedor, { props: { componente: AvisosActualizacion, props: { estado: est } } });
    await waitFor(() => expect(d.peticionesRestauracion).toBe(1));
    expect(screen.queryByText(t["act.restaurado.titulo"])).toBeNull();
    liberar();
  });

  it("un fallo al pedir el aviso no rompe la interfaz", async () => {
    const d = crearDoblesDistribucion();
    d.puertos.actualizacion.avisoRestauracion = () => Promise.reject(new Error("sin servicio"));
    const est = new EstadoDistribucion(d.puertos);
    const liberar = est.conectar();
    render(Proveedor, { props: { componente: AvisosActualizacion, props: { estado: est } } });
    d.emitirActualizacion(estadoActualizacion({ estado: "fallo", error: "ACT-RED" }));
    expect(await screen.findByText(t["act.red"])).toBeTruthy();
    liberar();
  });

  it("los cuatro idiomas tienen el aviso con sus marcadores", () => {
    for (const idioma of ["es", "en", "fr", "pt"] as const) {
      const c = CATALOGOS[idioma];
      expect(c["act.restaurado.titulo"].length).toBeGreaterThan(5);
      expect(c["act.restaurado.texto"]).toContain("{fallida}");
      expect(c["act.restaurado.texto"]).toContain("{restaurada}");
      expect(c["act.restaurado.cerrar"].length).toBeGreaterThan(2);
    }
    expect(CATALOGOS.en["act.restaurado.titulo"]).not.toBe(CATALOGOS.es["act.restaurado.titulo"]);
  });
});
