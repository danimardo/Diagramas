// Estado del espacio de trabajo de 002 (T023, T024): pestañas, guardado,
// cierre agrupado, conflictos y avisos, con dobles de los puertos.
import { describe, expect, it, vi } from "vitest";
import { crearEspacio, cambioMinimo } from "./espacio.svelte";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosEspacio } from "../../shared/puertos-espacio";
import type { DocumentoDTO, ProyectoDTO } from "../../shared/contratos-espacio";

function doc(over: Partial<DocumentoDTO> = {}): DocumentoDTO {
  return { id: "d1", nombre: "ventas.dbml", tipo: "dbml", revision: 0, texto: "Table a {}", estado: "limpio", soloLectura: false, ...over };
}

const proyecto: ProyectoDTO = {
  id: "p1",
  nombre: "Ventas",
  paquete: false,
  soloLectura: false,
  ajeno: true,
  copia: false,
  documentos: [{ id: "d1", ruta: "modelos/ventas.dbml", tipo: "dbml", vinculado: false, pendiente: false }],
};

function puertos(over: Partial<PuertosEspacio> = {}) {
  const oyentes: Record<string, (d: unknown) => void> = {};
  const p: PuertosEspacio = {
    documentos: {
      abrir: vi.fn(async (ref) => doc({ id: ref.documentoId ?? "d1", proyectoId: ref.proyectoId })),
      nuevo: vi.fn(async () => doc({ id: "n1", nombre: "Sin título 1", texto: "" })),
      aplicarCambios: vi.fn(async (c) => ({ revision: c.revisionBase + 1 })),
      deshacer: vi.fn(async () => ({ revision: 2 })),
      pasarAUTF8: vi.fn(async () => ({ revision: 2 })),
      rehacer: vi.fn(async () => ({ revision: 3 })),
      guardar: vi.fn(async (id) => ({ documentoId: id, revision: 1, estado: "limpio" as const })),
      guardarComo: vi.fn(async (id) => ({ documentoId: id, revision: 1, estado: "limpio" as const })),
      guardarAlcance: vi.fn(async () => []),
      resolverConflicto: vi.fn(async (id) => doc({ id })),
      cerrar: vi.fn(async (ids) => ({ cerrados: ids, abiertos: [] })),
    },
    proyectos: {
      abrirCarpeta: vi.fn(async () => proyecto),
      abrirPaquete: vi.fn(async () => ({ ...proyecto, paquete: true })),
      recientes: vi.fn(async () => [
        { clave: "C:\\a", tipo: "proyecto" as const, nombre: "A", ruta: "C:\\a", ultimoUso: "2026-12-19T10:00:00Z", disponible: false, motivo: "no-existe" },
      ]),
      quitarReciente: vi.fn(async () => {}),
      cerrar: vi.fn(async () => {}),
      acceso: vi.fn(async () => ({ ajeno: true, recursos: [] })),
      concederAcceso: vi.fn(async () => ({ ajeno: false, recursos: [{ recurso: "proyecto", lectura: true, escritura: false, concedida: "" }] })),
      relocalizar: vi.fn(async (id) => doc({ id })),
      etiquetar: vi.fn(async () => proyecto),
      convertir: vi.fn(async () => proyecto),
      crear: vi.fn(async () => proyecto),
      explorar: vi.fn(async () => ({ nombre: "ventas", documentos: [], omitidos: [] })),
      crearDesdeCarpeta: vi.fn(async () => proyecto),
      incorporar: vi.fn(async () => ({ proyecto, documentos: [] })),
    },
    historial: {
      puntos: vi.fn(async () => []),
      crearPunto: vi.fn(async () => ({ id: "pt", documentoId: "d1", clase: "manual" as const, creado: "", tamano: 1 })),
      previsualizar: vi.fn(async () => ({ punto: { id: "pt", documentoId: "d1", clase: "manual" as const, creado: "", tamano: 1 }, texto: "x" })),
      restaurar: vi.fn(async () => ({ revision: 5 })),
    },
    recuperacion: { pendientes: vi.fn(async () => []), resolver: vi.fn(async () => {}) },
    copias: {
      crear: vi.fn(async () => ({ id: "c1", proyectoId: "p1", ruta: "", creada: "", estado: "verificada", cifrada: false })),
      listar: vi.fn(async () => []),
      verificar: vi.fn(async () => {}),
      restaurar: vi.fn(async () => ({ carpeta: "", proyectoId: "p2", dependencias: 0 })),
      ajustes: vi.fn(async () => ({ activas: true, carpeta: "", carpetaEfectiva: "", cifrar: false, claveGuardada: false, incluirDefiniciones: false, enOneDrive: false })),
      configurar: vi.fn(async () => {}),
      fijarDefiniciones: vi.fn(async () => {}),
      atenderAvisoNube: vi.fn(async () => {}),
    },
    sesion: {
      guardar: vi.fn(async () => {}),
      cargar: vi.fn(async () => []),
      recuperarBorrador: vi.fn(async (id: string, nombre: string, tipo: string) => doc({ id, nombre, tipo, texto: "x", estado: "modificado" })),
      permitirCierre: vi.fn(async () => {}),
    },
    eventos: {
      alRevision: (cb) => ((oyentes.revision = cb as (d: unknown) => void), () => {}),
      alEstado: (cb) => ((oyentes.estado = cb as (d: unknown) => void), () => {}),
      alAlmacen: (cb) => ((oyentes.almacen = cb as (d: unknown) => void), () => {}),
      alLimiteHistorial: (cb) => ((oyentes.limite = cb as (d: unknown) => void), () => {}),
      alFalloCopia: (cb) => ((oyentes.falloCopia = cb as (d: unknown) => void), () => {}),
      alAvisoNube: (cb) => ((oyentes.avisoNube = cb as (d: unknown) => void), () => {}),
      alOmitidosCopia: (cb) => ((oyentes.omitidosCopia = cb as (d: unknown) => void), () => {}),
      alRecuperacion: (cb) => ((oyentes.recuperacion = cb as (d: unknown) => void), () => {}),
      alAbrir: (cb) => ((oyentes.abrir = cb as (d: unknown) => void), () => {}),
      alCerrarVentana: (cb) => ((oyentes.cerrarVentana = cb as (d: unknown) => void), () => {}),
    },
    dialogos: { elegirArchivo: vi.fn(async () => null), elegirCarpeta: vi.fn(async () => null), elegirDestino: vi.fn(async () => null) },
    ...over,
  };
  return { p, emitir: (n: string, d: unknown) => oyentes[n]?.(d) };
}

describe("cambio mínimo en UTF-16", () => {
  it("reduce el reemplazo al tramo distinto", () => {
    expect(cambioMinimo("hola mundo", "hola mundial")).toEqual({ desde: 9, hasta: 10, texto: "ial" });
    expect(cambioMinimo("abc", "abc")).toBeNull();
    expect(cambioMinimo("", "x")).toEqual({ desde: 0, hasta: 0, texto: "x" });
  });

  it("no parte un par sustituto", () => {
    const c = cambioMinimo("a😀b", "a😃b")!;
    expect(c.desde).toBe(1);
    expect(c.hasta).toBe(3);
  });
});

describe("espacio de trabajo", () => {
  it("abre un proyecto ajeno y su documento en una pestaña activa", async () => {
    const { p } = puertos();
    const e = crearEspacio(p);
    await e.abrirCarpeta("C:\\ventas");
    expect(e.proyectos[0]?.ajeno).toBe(true);
    await e.abrirDocumento({ proyectoId: "p1", documentoId: "d1" });
    expect(e.documentos).toHaveLength(1);
    expect(e.activo).toBe("d1");
    await e.abrirDocumento({ proyectoId: "p1", documentoId: "d1" });
    expect(e.documentos).toHaveLength(1);
  });

  it("un documento que termina de abrirse después de otra elección no la sustituye", async () => {
    const { p } = puertos();
    const e = crearEspacio(p);
    await e.abrirDocumento({ proyectoId: "p1", documentoId: "previo" });
    const lenta = e.abrirDocumento({ proyectoId: "p1", documentoId: "lento" });
    const activaciones = e.activaciones;
    e.intervenir();
    await lenta;
    expect(e.documentos.map((d) => d.id)).toEqual(["previo", "lento"]);
    expect(e.activo).toBe("previo");
    expect(e.activaciones).toBe(activaciones);
  });

  it("de dos aperturas a la vez se muestra la última pedida, llegue antes o después", async () => {
    const { p } = puertos();
    const soltar: Record<string, () => void> = {};
    vi.mocked(p.documentos.abrir).mockImplementation(
      (ref) => new Promise((r) => (soltar[ref.documentoId!] = () => r(doc({ id: ref.documentoId! })))),
    );
    const e = crearEspacio(p);
    const a = e.abrirDocumento({ proyectoId: "p1", documentoId: "a" });
    const b = e.abrirDocumento({ proyectoId: "p1", documentoId: "b" });
    soltar.b!();
    await b;
    soltar.a!();
    await a;
    expect(e.activo).toBe("b");
  });

  it("escribe con la revisión base y marca cambios; obsoleta vuelve a pedir el texto", async () => {
    const { p } = puertos();
    const e = crearEspacio(p);
    await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
    await e.escribir("d1", "Table ab {}");
    expect(p.documentos.aplicarCambios).toHaveBeenCalledWith(expect.objectContaining({ documentoId: "d1", revisionBase: 0, cambios: [{ desde: 7, hasta: 7, texto: "b" }] }));
    expect(e.documento("d1")?.revision).toBe(1);
    expect(e.documento("d1")?.estado).toBe("modificado");

    vi.mocked(p.documentos.aplicarCambios).mockRejectedValueOnce(new FalloDominio({ codigo: "DOC-REVISION-OBSOLETA" }));
    vi.mocked(p.documentos.abrir).mockResolvedValueOnce(doc({ revision: 7, texto: "remoto" }));
    await e.escribir("d1", "otro");
    expect(e.documento("d1")?.texto).toBe("remoto");
    expect(e.documento("d1")?.revision).toBe(7);
  });

  it("guardar informa del resultado real y conserva el error", async () => {
    const { p } = puertos();
    const e = crearEspacio(p);
    await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
    vi.mocked(p.documentos.guardar).mockRejectedValueOnce(new FalloDominio({ codigo: "DOC-SIN-ESPACIO" }));
    await e.guardar("d1");
    expect(e.documento("d1")?.error).toBe("DOC-SIN-ESPACIO");
    await e.guardar("d1");
    expect(e.documento("d1")?.error).toBeUndefined();
    expect(e.documento("d1")?.estado).toBe("limpio");
  });

  it("un carácter que no cabe en ISO-8859-1 se resuelve pasando a UTF-8 y guardando", async () => {
    const { p } = puertos();
    const e = crearEspacio(p);
    await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
    vi.mocked(p.documentos.guardar).mockRejectedValueOnce(new FalloDominio({ codigo: "DOC-CARACTER-NO-ADMITIDO", parametros: { caracter: "€" } }));
    const id = e.documentos[0]!.id;
    await e.guardar(id);
    expect(e.documentos[0]!.error).toBe("DOC-CARACTER-NO-ADMITIDO");
    await e.pasarAUTF8(id);
    expect(p.documentos.pasarAUTF8).toHaveBeenCalledWith(id);
    expect(p.documentos.guardar).toHaveBeenCalledTimes(2);
    expect(e.documentos[0]!.error).toBeUndefined();
  });

  it("002 T098: mantiene un aviso por proyecto de lo que no entra en la copia y lo retira", async () => {
    const { p, emitir } = puertos();
    const e = crearEspacio(p);
    e.conectar();
    const aviso = { proyectoId: "p1", nombre: "Ventas", archivos: [{ ruta: "ingenieria/a.json", motivo: "referencia-ilegible" }] };
    emitir("omitidosCopia", aviso);
    emitir("omitidosCopia", aviso);
    expect(e.omitidosCopia).toEqual([aviso]);
    emitir("omitidosCopia", { ...aviso, archivos: [] });
    expect(e.omitidosCopia).toEqual([]);
  });

  it("los eventos actualizan estado y piden el texto de una revisión ajena", async () => {
    const { p, emitir } = puertos();
    const e = crearEspacio(p);
    e.conectar();
    await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
    emitir("estado", { documentoId: "d1", estado: "en-conflicto", soloLectura: false });
    expect(e.documento("d1")?.estado).toBe("en-conflicto");
    vi.mocked(p.documentos.abrir).mockResolvedValueOnce(doc({ revision: 4, texto: "de otra vista" }));
    emitir("revision", { documentoId: "d1", revision: 4, origen: "lienzo" });
    await vi.waitFor(() => expect(e.documento("d1")?.texto).toBe("de otra vista"));
    emitir("almacen", { estado: "degradado" });
    expect(e.almacen).toBe("degradado");
    // RF-009, CA-009: solo quedan versiones protegidas; el aviso se retira después.
    emitir("limite", { soloProtegidos: true });
    expect(e.historialProtegido).toBe(true);
    emitir("limite", { soloProtegidos: false });
    expect(e.historialProtegido).toBe(false);
    // RF-081: el fallo de la copia automática avisa hasta que se retira.
    const fallo = { proyectoId: "p1", nombre: "Ventas", codigo: "COP-DESTINO-NO-VALIDO" };
    emitir("falloCopia", fallo);
    emitir("falloCopia", fallo);
    expect(e.fallosCopia).toEqual([fallo]);
    emitir("falloCopia", { ...fallo, codigo: "" });
    expect(e.fallosCopia).toEqual([]);
    const nube = { proyectoId: "p1", nombre: "Ventas", activo: true };
    emitir("avisoNube", nube);
    emitir("avisoNube", nube);
    expect(e.avisosNube).toEqual([nube]);
    await e.atenderAvisoNube("p1");
    expect(p.copias.atenderAvisoNube).toHaveBeenCalledWith("p1");
    expect(e.avisosNube).toEqual([]);
    emitir("avisoNube", nube);
    emitir("avisoNube", { ...nube, activo: false });
    expect(e.avisosNube).toEqual([]);
    emitir("recuperacion", { proyectos: ["p1"] });
    expect(e.recuperacionPendiente).toEqual(["p1"]);
  });

  it("cerrar con cambios devuelve los documentos y cierra solo lo confirmado", async () => {
    const { p } = puertos();
    const e = crearEspacio(p);
    await e.nuevo("dbml");
    await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
    await e.escribir("n1", "x");
    expect(e.conCambios(["n1", "d1"]).map((d) => d.id)).toEqual(["n1"]);
    vi.mocked(p.documentos.cerrar).mockResolvedValueOnce({ cerrados: ["n1"], abiertos: [{ documentoId: "d1", revision: 0, estado: "en-conflicto", codigo: "DOC-CONFLICTO" }] });
    const r = await e.cerrar(["n1", "d1"], "guardar");
    expect(r.abiertos).toHaveLength(1);
    expect(e.documentos.map((d) => d.id)).toEqual(["d1"]);
    expect(e.activo).toBe("d1");
  });

  it("muestra el proyecto en pestañas homónimas (CA-015)", async () => {
    const { p } = puertos();
    vi.mocked(p.documentos.abrir)
      .mockResolvedValueOnce(doc({ id: "a", proyectoId: "p1" }))
      .mockResolvedValueOnce(doc({ id: "b", proyectoId: "p2" }));
    const e = crearEspacio(p);
    await e.abrirCarpeta("C:\\v");
    vi.mocked(p.proyectos.abrirCarpeta).mockResolvedValueOnce({ ...proyecto, id: "p2", nombre: "Compras" });
    await e.abrirCarpeta("C:\\c");
    await e.abrirDocumento({ proyectoId: "p1", documentoId: "a" });
    await e.abrirDocumento({ proyectoId: "p2", documentoId: "b" });
    expect(e.etiqueta(e.documento("a")!)).toBe("ventas.dbml — Ventas");
    expect(e.etiqueta(e.documento("b")!)).toBe("ventas.dbml — Compras");
  });

  it("las rutas de otra instancia abren pestañas y proyectos", async () => {
    const { p, emitir } = puertos();
    vi.mocked(p.documentos.abrir).mockResolvedValueOnce(doc({ id: "r1" }));
    const e = crearEspacio(p);
    e.conectar();
    emitir("abrir", { documentos: ["r1"], proyectos: [], fallidas: 1 });
    await vi.waitFor(() => expect(e.activo).toBe("r1"));
    expect(e.avisoApertura).toBe(1);
  });
});

describe("alcances de guardado (002 RF-019)", () => {
  it("guardar un documento sin ruta no es un error: avisa para pedir la ubicación (RF-020)", async () => {
    const { p } = puertos();
    const e = crearEspacio(p);
    await e.nuevo("dbml");
    vi.mocked(p.documentos.guardar).mockRejectedValueOnce(new FalloDominio({ codigo: "DOC-RUTA-NO-VALIDA" }));
    expect((await e.guardar("n1"))?.codigo).toBe("DOC-RUTA-NO-VALIDA");
    expect(e.documento("n1")?.error).toBeUndefined();
  });

  it("guardar proyecto y guardar ventana piden su alcance y recogen el resultado por documento", async () => {
    const { p } = puertos();
    const e = crearEspacio(p);
    await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
    await e.guardarProyecto("p1");
    expect(p.documentos.guardarAlcance).toHaveBeenLastCalledWith("proyecto", "p1", undefined);
    vi.mocked(p.documentos.guardarAlcance).mockResolvedValueOnce([{ documentoId: "d1", revision: 0, estado: "en-conflicto", codigo: "DOC-CONFLICTO" }]);
    await e.guardarVentana();
    expect(p.documentos.guardarAlcance).toHaveBeenLastCalledWith("ventana", undefined, ["d1"]);
    expect(e.documento("d1")?.estado).toBe("en-conflicto");
    expect(e.documento("d1")?.error).toBe("DOC-CONFLICTO");
  });
});

describe("sesión (PAR-028, UI-TEST-013)", () => {
  it("guarda las pestañas con su origen y selección medio segundo después del último cambio", async () => {
    vi.useFakeTimers();
    try {
      const { p } = puertos();
      p.documentos.abrir = vi.fn(async (ref) => doc({ id: ref.documentoId ?? "s1", ...(ref.proyectoId ? { proyectoId: ref.proyectoId } : {}) }));
      const e = crearEspacio(p);
      await e.abrirCarpeta("C:\\ventas");
      await e.abrirDocumento({ proyectoId: "p1", documentoId: "d1" });
      e.recordarSeleccion("d1", 2, 5);
      await e.abrirDocumento({ rutaLocal: "C:\\suelto.dbml" });
      await e.nuevo("dbml");
      expect(p.sesion.guardar).not.toHaveBeenCalled();
      await vi.advanceTimersByTimeAsync(600);
      expect(p.sesion.guardar).toHaveBeenCalledTimes(1);
      const [pestanas] = vi.mocked(p.sesion.guardar).mock.calls[0]!;
      expect(pestanas.map((x) => x.documentoId)).toEqual(["d1", "s1", "n1"]);
      const vistas = pestanas.map((x) => JSON.parse(x.vista));
      expect(vistas[0]).toEqual({ ref: { proyecto: { ruta: "C:\\ventas", paquete: false }, proyectoId: "p1", documentoId: "d1" }, seleccion: [2, 5] });
      expect(vistas[1]).toEqual({ ref: { rutaLocal: "C:\\suelto.dbml" } });
      expect(vistas.at(-1)).toEqual({ ref: { sinTitulo: true, nombre: "Sin título 1", tipo: "dbml" } });
      expect(pestanas.at(-1)?.activa).toBe(true);
    } finally {
      vi.useRealTimers();
    }
  });

  it("restaura proyecto, documento suelto y borrador; cuenta lo que no se puede reabrir y no vuelve a guardar mientras restaura", async () => {
    vi.useFakeTimers();
    try {
      const { p } = puertos();
      const abrir = vi.fn(async (ref: { proyectoId?: string; documentoId?: string; rutaLocal?: string }) => {
        if (ref.rutaLocal === "C:\\falta.dbml") throw new FalloDominio({ codigo: "DOC-NO-ENCONTRADO", parametros: {} });
        return doc({ id: ref.documentoId ?? "s1", ...(ref.proyectoId ? { proyectoId: ref.proyectoId } : {}) });
      });
      p.documentos.abrir = abrir;
      p.sesion.cargar = vi.fn(async () => [
        { documentoId: "d1", vista: JSON.stringify({ ref: { proyecto: { ruta: "C:\\ventas", paquete: false }, proyectoId: "p1", documentoId: "d1" }, seleccion: [2, 5] }) },
        { documentoId: "s9", vista: JSON.stringify({ ref: { rutaLocal: "C:\\falta.dbml" } }) },
        { documentoId: "n1", activa: true, vista: JSON.stringify({ ref: { sinTitulo: true, nombre: "Sin título 1", tipo: "dbml" } }) },
        { documentoId: "x", vista: "no es json" },
      ]);
      const e = crearEspacio(p);
      await e.restaurarSesion();
      expect(p.proyectos.abrirCarpeta).toHaveBeenCalledWith("C:\\ventas");
      expect(p.sesion.recuperarBorrador).toHaveBeenCalledWith("n1", "Sin título 1", "dbml");
      expect(e.documentos.map((d) => d.id)).toEqual(["d1", "n1"]);
      expect(e.activo).toBe("n1");
      expect(e.seleccion("d1")).toEqual({ desde: 2, hasta: 5 });
      expect(e.avisoApertura).toBe(2);
      await vi.advanceTimersByTimeAsync(600);
      expect(p.sesion.guardar).not.toHaveBeenCalled();
    } finally {
      vi.useRealTimers();
    }
  });
});

describe("cierre de la ventana (RF-007)", () => {
  it("la sesión conserva lo guardado o mantenido como borrador, olvida lo descartado y después autoriza salir", async () => {
    vi.useFakeTimers();
    try {
      const { p, emitir } = puertos();
      p.documentos.abrir = vi.fn(async (ref) => doc({ id: ref.rutaLocal === "C:\\b.dbml" ? "b" : "a", estado: ref.rutaLocal === "C:\\b.dbml" ? "limpio" : "modificado" }));
      p.documentos.nuevo = vi.fn(async () => doc({ id: "n1", nombre: "Sin título 1", texto: "x", estado: "modificado" }));
      p.documentos.cerrar = vi.fn(async (ids: string[]) => ({ cerrados: ids, abiertos: [] }));
      const e = crearEspacio(p);
      e.conectar();
      await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
      await e.abrirDocumento({ rutaLocal: "C:\\b.dbml" });
      await e.nuevo("dbml");
      await vi.advanceTimersByTimeAsync(600);
      vi.mocked(p.sesion.guardar).mockClear();

      emitir("cerrarVentana", { documentos: ["a", "n1"] });
      expect(e.cierreVentanaPedido).toBe(1);
      e.iniciarCierreVentana();
      await e.cerrar(["a"], "mantener-borradores");
      await e.cerrar(["n1", "b"], "descartar");
      await vi.advanceTimersByTimeAsync(600);
      expect(p.sesion.guardar).not.toHaveBeenCalled();
      await e.salir();
      const [pestanas] = vi.mocked(p.sesion.guardar).mock.calls[0]!;
      expect(pestanas.map((x) => x.documentoId)).toEqual(["a", "b"]);
      expect(p.sesion.permitirCierre).toHaveBeenCalledTimes(1);
    } finally {
      vi.useRealTimers();
    }
  });

  it("cancelar el cierre de la ventana vuelve a guardar la sesión con lo que sigue abierto", async () => {
    vi.useFakeTimers();
    try {
      const { p } = puertos();
      const e = crearEspacio(p);
      await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
      e.iniciarCierreVentana();
      e.cancelarCierreVentana();
      await vi.advanceTimersByTimeAsync(600);
      expect(p.sesion.guardar).toHaveBeenCalled();
      expect(p.sesion.permitirCierre).not.toHaveBeenCalled();
    } finally {
      vi.useRealTimers();
    }
  });
});

describe("recientes", () => {
  it("se refrescan al abrir un proyecto o un documento suelto", async () => {
    const { p } = puertos();
    const e = crearEspacio(p);
    await e.abrirCarpeta("C:\\ventas");
    await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
    expect(p.proyectos.recientes).toHaveBeenCalledTimes(2);
  });
});

// 002 T042 (RF-015a, CA-015a): el aviso de un proyecto duplicado.
describe("proyecto duplicado", () => {
  const duplicado = () =>
    new FalloDominio({ codigo: "PRY-DUPLICADO", parametros: { ruta: "C:\\ventas", nombre: "Ventas" } });
  const copia: ProyectoDTO = { ...proyecto, id: "p1-copia", soloLectura: true, copia: true };

  it("avisa con la copia ya abierta y no abre nada ni lo cuenta como error", async () => {
    const { p } = puertos();
    p.proyectos.abrirCarpeta = vi.fn(async () => {
      throw duplicado();
    });
    const e = crearEspacio(p);
    await e.abrirCarpeta("C:\\otra\\ventas");
    expect(e.duplicado).toEqual({ ruta: "C:\\otra\\ventas", paquete: false, nombre: "Ventas", abierto: "C:\\ventas" });
    expect(e.proyectos).toHaveLength(0);
    expect(e.ultimoError).toBeNull();
  });

  it("Cancelar cierra el aviso sin abrir nada más", async () => {
    const { p } = puertos();
    p.proyectos.abrirPaquete = vi.fn(async () => {
      throw duplicado();
    });
    const e = crearEspacio(p);
    await e.abrirPaquete("C:\\otra.diagramas");
    expect(e.duplicado?.paquete).toBe(true);
    e.cancelarDuplicado();
    expect(e.duplicado).toBeNull();
    expect(p.proyectos.abrirPaquete).toHaveBeenCalledTimes(1);
    expect(e.proyectos).toHaveLength(0);
  });

  it("Abrir en solo lectura repite la apertura confirmada y recuerda la copia para la sesión", async () => {
    const { p } = puertos();
    p.proyectos.abrirCarpeta = vi
      .fn()
      .mockRejectedValueOnce(duplicado())
      .mockResolvedValueOnce(copia);
    const e = crearEspacio(p);
    await e.abrirCarpeta("C:\\otra\\ventas");
    await e.abrirEnSoloLectura();
    expect(p.proyectos.abrirCarpeta).toHaveBeenLastCalledWith("C:\\otra\\ventas", true);
    expect(e.duplicado).toBeNull();
    expect(e.proyectos.map((x) => x.id)).toEqual(["p1-copia"]);
    // La sesión guarda que es una copia para reabrirla en solo lectura tras reiniciar.
    vi.useFakeTimers();
    try {
      await e.abrirDocumento({ proyectoId: "p1-copia", documentoId: "d1" });
      await vi.advanceTimersByTimeAsync(600);
      const [pestanas] = (p.sesion.guardar as ReturnType<typeof vi.fn>).mock.calls.at(-1) as [{ vista: string }[]];
      expect(JSON.parse(pestanas[0]!.vista).ref.proyecto).toEqual({ ruta: "C:\\otra\\ventas", paquete: false, copia: true });
    } finally {
      vi.useRealTimers();
    }
  });

  it("al restaurar la sesión una copia se reabre confirmada, sin avisar", async () => {
    const { p } = puertos();
    p.proyectos.abrirCarpeta = vi.fn(async () => copia);
    p.sesion.cargar = vi.fn(async () => [
      { documentoId: "d1", vista: JSON.stringify({ ref: { proyecto: { ruta: "C:\\otra\\ventas", paquete: false, copia: true }, proyectoId: "p1-copia", documentoId: "d1" } }) },
    ]);
    const e = crearEspacio(p);
    await e.restaurarSesion();
    expect(p.proyectos.abrirCarpeta).toHaveBeenCalledWith("C:\\otra\\ventas", true);
    expect(e.duplicado).toBeNull();
  });
});

// 002 T084 · RF-006 (zoom, posición e inicio en Bienvenida) y RF-007 (cierre silencioso).
describe("sesión: vista del lienzo, inicio y borradores", () => {
  const suelto = (ruta: string, extra: object = {}) => JSON.stringify({ ref: { rutaLocal: ruta }, ...extra });

  it("guarda y restaura el zoom y el desplazamiento del lienzo por documento", async () => {
    vi.useFakeTimers();
    try {
      const { p } = puertos();
      p.sesion.cargar = vi.fn(async () => [{ documentoId: "d1", vista: suelto("C:\\a.dbml", { lienzo: { x: -40, y: 12.5, zoom: 0.5 } }) }]);
      const e = crearEspacio(p);
      await e.restaurarSesion();
      expect(e.vistaLienzo("d1")).toEqual({ x: -40, y: 12.5, zoom: 0.5 });
      e.recordarLienzo("d1", { x: 3, y: 4, zoom: 2 });
      await vi.advanceTimersByTimeAsync(600);
      const [pestanas] = vi.mocked(p.sesion.guardar).mock.calls[0]!;
      expect(JSON.parse(pestanas[0]!.vista).lienzo).toEqual({ x: 3, y: 4, zoom: 2 });
    } finally {
      vi.useRealTimers();
    }
  });

  it("una vista de lienzo no válida no se guarda ni se restaura", async () => {
    const { p } = puertos();
    const e = crearEspacio(p);
    await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
    e.recordarLienzo("d1", { x: Number.NaN, y: 0, zoom: 1 });
    e.recordarLienzo("d1", { x: 0, y: 0, zoom: 0 });
    expect(e.vistaLienzo("d1")).toBeUndefined();
  });

  it("con inicio en Bienvenida solo reabre lo que tiene cambios sin guardar y no lo activa", async () => {
    const { p } = puertos();
    p.sesion.cargar = vi.fn(async () => [
      { documentoId: "d1", activa: true, vista: suelto("C:\\a.dbml") },
      { documentoId: "n1", vista: JSON.stringify({ ref: { sinTitulo: true, nombre: "Sin título 1", tipo: "dbml" }, borrador: true }) },
    ]);
    const e = crearEspacio(p);
    await e.restaurarSesion({ inicio: "bienvenida" });
    expect(p.documentos.abrir).not.toHaveBeenCalled();
    expect(e.documentos.map((d) => d.id)).toEqual(["n1"]);
    expect(e.activo).toBeNull();
  });

  it("si la persona ya ha elegido algo, la restauración reabre las pestañas sin arrebatarle la vista", async () => {
    const { p } = puertos();
    p.documentos.abrir = vi.fn(async (ref) => doc({ id: ref.rutaLocal === "C:\\b.dbml" ? "b" : "a" }));
    let entregar!: (v: { documentoId: string; activa?: boolean; vista: string }[]) => void;
    p.sesion.cargar = vi.fn(() => new Promise<{ documentoId: string; activa?: boolean; vista: string }[]>((r) => (entregar = r)));
    const e = crearEspacio(p);
    const restauracion = e.restaurarSesion();
    e.intervenir();
    entregar([{ documentoId: "a", activa: true, vista: suelto("C:\\a.dbml") }]);
    await restauracion;
    expect(e.documentos.map((d) => d.id)).toEqual(["a"]);
    expect(e.activo).toBeNull();
  });

  it("un documento con ruta y borrador recupera el texto sin guardar al reabrir (CA-007)", async () => {
    const { p } = puertos();
    p.sesion.cargar = vi.fn(async () => [{ documentoId: "d1", activa: true, vista: suelto("C:\\a.dbml", { borrador: true }) }]);
    const e = crearEspacio(p);
    await e.restaurarSesion();
    expect(p.sesion.recuperarBorrador).toHaveBeenCalledWith("d1", "ventas.dbml", "dbml");
    expect(e.documento("d1")?.texto).toBe("x");
  });

  it("si no hay borrador que recuperar se queda con lo del archivo", async () => {
    const { p } = puertos();
    p.sesion.cargar = vi.fn(async () => [{ documentoId: "d1", vista: suelto("C:\\a.dbml", { borrador: true }) }]);
    p.sesion.recuperarBorrador = vi.fn(async () => {
      throw new FalloDominio({ codigo: "DOC-NO-ENCONTRADO", parametros: {} });
    });
    const e = crearEspacio(p);
    await e.restaurarSesion();
    expect(e.documento("d1")?.texto).toBe("Table a {}");
    expect(e.avisoApertura).toBe(0);
  });

  it("la sesión marca los documentos con cambios, también cuando lo dice Go", async () => {
    vi.useFakeTimers();
    try {
      const { p, emitir } = puertos();
      const e = crearEspacio(p);
      e.conectar();
      await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
      await vi.advanceTimersByTimeAsync(600);
      vi.mocked(p.sesion.guardar).mockClear();
      emitir("estado", { documentoId: "d1", estado: "modificado", soloLectura: false });
      await vi.advanceTimersByTimeAsync(600);
      const [pestanas] = vi.mocked(p.sesion.guardar).mock.calls[0]!;
      expect(JSON.parse(pestanas[0]!.vista).borrador).toBe(true);
    } finally {
      vi.useRealTimers();
    }
  });

  it("el cierre silencioso mantiene los borradores, conserva la sesión y autoriza salir", async () => {
    const { p } = puertos();
    p.documentos.nuevo = vi.fn(async () => doc({ id: "n1", nombre: "Sin título 1", texto: "x", estado: "modificado" }));
    const e = crearEspacio(p);
    await e.nuevo("dbml");
    expect(await e.cerrarEnSilencio()).toBe(true);
    expect(p.documentos.cerrar).toHaveBeenCalledWith(["n1"], "mantener-borradores");
    const [pestanas] = vi.mocked(p.sesion.guardar).mock.calls.at(-1)!;
    expect(JSON.parse(pestanas[0]!.vista).borrador).toBe(true);
    expect(p.sesion.permitirCierre).toHaveBeenCalledTimes(1);
  });

  it("si la protección falla no se cierra en silencio (RF-008, PREG-008)", async () => {
    const { p, emitir } = puertos();
    p.documentos.nuevo = vi.fn(async () => doc({ id: "n1", texto: "x", estado: "modificado" }));
    p.documentos.cerrar = vi.fn(async () => {
      throw new FalloDominio({ codigo: "DOC-PROTECCION-NO-DISPONIBLE", parametros: {} });
    });
    const e = crearEspacio(p);
    e.conectar();
    await e.nuevo("dbml");
    expect(await e.cerrarEnSilencio()).toBe(false);
    expect(p.sesion.permitirCierre).not.toHaveBeenCalled();
    emitir("almacen", { estado: "degradado" });
    vi.mocked(p.documentos.cerrar).mockClear();
    expect(await e.cerrarEnSilencio()).toBe(false);
    expect(p.documentos.cerrar).not.toHaveBeenCalled();
  });
});

describe("convertir (RF-096)", () => {
  it("vacía las vistas, convierte y reabre las pestañas del proyecto", async () => {
    const orden: string[] = [];
    const { p } = puertos();
    p.proyectos.convertir = vi.fn(async () => {
      orden.push("convertir");
      return { ...proyecto, paquete: true };
    });
    const espacio = crearEspacio(p);
    await espacio.abrirCarpeta("C:\\ventas");
    await espacio.abrirDocumento({ proyectoId: proyecto.id, documentoId: "d1" });
    espacio.registrarVaciado("d1", async () => void orden.push("vaciar"));
    vi.mocked(p.documentos.abrir).mockClear();
    await espacio.convertir(proyecto.id, "C:\\ventas.diagramas");
    expect(orden).toEqual(["vaciar", "convertir"]);
    expect(p.documentos.abrir).toHaveBeenCalledWith({ proyectoId: proyecto.id, documentoId: "d1" });
    expect(espacio.proyecto(proyecto.id)?.paquete).toBe(true);
    expect(espacio.documentos.map((d) => d.id)).toEqual(["d1"]);
  });
});

// RF-006: mover la vista no puede dejar la sesión sin guardar.
describe("sesión: movimientos del lienzo", () => {
  it("los movimientos seguidos no aplazan el guardado pendiente", async () => {
    vi.useFakeTimers();
    try {
      const { p } = puertos();
      const e = crearEspacio(p);
      await e.abrirDocumento({ rutaLocal: "C:\\a.dbml" });
      for (let i = 1; i <= 5; i++) {
        await vi.advanceTimersByTimeAsync(200);
        e.recordarLienzo("d1", { x: i, y: 0, zoom: 1 });
      }
      expect(p.sesion.guardar).toHaveBeenCalled();
      await vi.advanceTimersByTimeAsync(600);
      const [pestanas] = vi.mocked(p.sesion.guardar).mock.calls.at(-1)!;
      expect(JSON.parse(pestanas[0]!.vista).lienzo).toEqual({ x: 5, y: 0, zoom: 1 });
    } finally {
      vi.useRealTimers();
    }
  });
});
