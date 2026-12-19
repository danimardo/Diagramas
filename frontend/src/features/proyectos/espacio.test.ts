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
      acceso: vi.fn(async () => ({ ajeno: true, recursos: [] })),
      concederAcceso: vi.fn(async () => ({ ajeno: false, recursos: [{ recurso: "proyecto", lectura: true, escritura: false, concedida: "" }] })),
      relocalizar: vi.fn(async (id) => doc({ id })),
      convertir: vi.fn(async () => proyecto),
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
    },
    eventos: {
      alRevision: (cb) => ((oyentes.revision = cb as (d: unknown) => void), () => {}),
      alEstado: (cb) => ((oyentes.estado = cb as (d: unknown) => void), () => {}),
      alAlmacen: (cb) => ((oyentes.almacen = cb as (d: unknown) => void), () => {}),
      alRecuperacion: (cb) => ((oyentes.recuperacion = cb as (d: unknown) => void), () => {}),
      alAbrir: (cb) => ((oyentes.abrir = cb as (d: unknown) => void), () => {}),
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
