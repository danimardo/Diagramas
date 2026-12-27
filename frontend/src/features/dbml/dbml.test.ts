// 006 · Lógica de la vista ER sin motor de dibujo: escena filtrada, niveles de
// detalle, descripción de tablas y estado de exploración y vistas con puertos
// falsos (T010, T011, T012, T018). El dibujo real se comprueba en
// tests/e2e/dbml.spec.ts.
import { describe, expect, it, vi } from "vitest";
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { ExploracionPreviaDTO, SugerenciaDTO, TablaDetalleDTO, VistaGuardadaDTO, VistaResumenDTO } from "../../shared/contratos-modelo";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosModelo } from "../../shared/puertos-modelo";
import { Seleccion } from "../lienzo/seleccion.svelte";
import { describir, nivelPorZoom } from "../lienzo/extensiones";
import { EstadoDbml } from "./estado.svelte";
import { ausentes, construirEscena, relacionadasPorTabla, type RelacionExtra } from "./modelo";
import { nivelEfectivo, registrarDbml, UMBRALES } from "./niveles";

registrarDbml();

const g = { x: 0, y: 0, ancho: 240, alto: 56 };
const tabla = (n: string, padre?: string) => ({ id: `tabla:public.${n}`, tipo: "tabla", geometria: g, etiqueta: n, ...(padre ? { padre } : {}) });
const col = (t: string, n: string, estilo = "columna") => ({ id: `columna:public.${t}.${n}`, tipo: "columna", geometria: g, etiqueta: n, estilo, padre: `tabla:public.${t}` });
const rel = (id: string, o: string, d: string) => ({ id, tipo: "fisica", origen: o, destino: d, puntos: [] });

/** A → B → C → A, con un grupo que contiene A, una enumeración usada por C y una nota. */
function escenaCiclo(): EscenaDTO {
  return {
    documentoId: "d",
    revision: 1,
    estado: "vigente",
    motor: { nombre: "dbml", version: "1" },
    elementos: [
      { id: "grupo:ventas", tipo: "grupo", geometria: { x: -10, y: -10, ancho: 300, alto: 200 }, etiqueta: "ventas" },
      tabla("a", "grupo:ventas"),
      col("a", "id", "columna-pk"),
      col("a", "b_id", "columna-fk"),
      tabla("b"),
      col("b", "id", "columna-pk"),
      col("b", "c_id", "columna-fk"),
      tabla("c"),
      col("c", "id", "columna-pk"),
      col("c", "a_id", "columna-fk"),
      col("c", "estado"),
      { id: "enumeracion:public.estado", tipo: "enumeracion", geometria: g, etiqueta: "estado" },
      { id: "valor:public.estado.nuevo", tipo: "valor-enumeracion", geometria: g, etiqueta: "nuevo", padre: "enumeracion:public.estado" },
      { id: "nota:aviso", tipo: "nota", geometria: g, etiqueta: "Revisar" },
    ],
    relaciones: [
      rel("ref:a-b", "columna:public.a.b_id", "columna:public.b.id"),
      rel("ref:b-c", "columna:public.b.c_id", "columna:public.c.id"),
      rel("ref:c-a", "columna:public.c.a_id", "columna:public.a.id"),
      { id: "uso:c-estado", tipo: "uso-enumeracion", origen: "columna:public.c.estado", destino: "enumeracion:public.estado", puntos: [] },
    ],
    limites: { x: 0, y: 0, ancho: 1000, alto: 1000 },
  };
}

const ids = (e: EscenaDTO) => e.elementos.map((x) => x.id);

describe("escena de la vista (T018, T011)", () => {
  it("sin filtro conserva grupos, enumeraciones y notas (PAR-033, PAR-034, PAR-035)", () => {
    const e = construirEscena(escenaCiclo(), { tablas: null, previsualizadas: new Set(), extras: [] });
    expect(ids(e)).toEqual(ids(escenaCiclo()));
    expect(e.relaciones).toHaveLength(4);
  });

  it("con una vista deja solo sus tablas, sus columnas, sus relaciones y lo que las usa", () => {
    const e = construirEscena(escenaCiclo(), { tablas: ["tabla:public.a", "tabla:public.b"], previsualizadas: new Set(), extras: [] });
    expect(ids(e).filter((i) => i.startsWith("tabla:"))).toEqual(["tabla:public.a", "tabla:public.b"]);
    expect(ids(e)).toContain("grupo:ventas");
    expect(ids(e)).not.toContain("enumeracion:public.estado");
    expect(ids(e)).not.toContain("nota:aviso");
    expect(e.relaciones.map((r) => r.id)).toEqual(["ref:a-b"]);
  });

  it("incluye la enumeración si una columna visible la usa", () => {
    const e = construirEscena(escenaCiclo(), { tablas: ["tabla:public.c"], previsualizadas: new Set(), extras: [] });
    expect(ids(e)).toContain("enumeracion:public.estado");
    expect(ids(e)).toContain("valor:public.estado.nuevo");
    expect(e.relaciones.map((r) => r.id)).toEqual(["uso:c-estado"]);
  });

  it("añade las previsualizadas sin duplicar la tabla y las relaciones entre ellas", () => {
    const e = construirEscena(escenaCiclo(), { tablas: ["tabla:public.a"], previsualizadas: new Set(["tabla:public.b", "tabla:public.a"]), extras: [] });
    expect(ids(e).filter((i) => i === "tabla:public.a")).toHaveLength(1);
    expect(ids(e)).toContain("tabla:public.b");
    expect(e.relaciones.map((r) => r.id)).toEqual(["ref:a-b"]);
  });

  it("dibuja las lógicas y sugeridas como relaciones de su tipo entre tablas visibles", () => {
    const extras: RelacionExtra[] = [
      { id: "logica:a-c", tipo: "logica", origen: "tabla:public.a", destino: "tabla:public.c" },
      { id: "sugerencia:b-a", tipo: "sugerida", origen: "tabla:public.b", destino: "tabla:public.a" },
    ];
    const e = construirEscena(escenaCiclo(), { tablas: ["tabla:public.a", "tabla:public.c"], previsualizadas: new Set(), extras });
    expect(e.relaciones.filter((r) => r.tipo === "logica" || r.tipo === "sugerida").map((r) => [r.id, r.tipo])).toEqual([["logica:a-c", "logica"]]);
    const sin = construirEscena(escenaCiclo(), { tablas: null, previsualizadas: new Set(), extras, ocultarSugeridas: true });
    expect(sin.relaciones.map((r) => r.tipo)).not.toContain("sugerida");
  });

  it("aplica la distribución guardada a la tabla y desplaza sus columnas", () => {
    const e = construirEscena(escenaCiclo(), { tablas: ["tabla:public.b"], previsualizadas: new Set(), extras: [], distribucion: { "tabla:public.b": { x: 100, y: 50 } } });
    expect(e.elementos.find((x) => x.id === "tabla:public.b")?.geometria).toMatchObject({ x: 100, y: 50 });
    expect(e.elementos.find((x) => x.id === "columna:public.b.id")?.geometria).toMatchObject({ x: 100, y: 50 });
  });

  it("calcula las tablas relacionadas ausentes de la vista (RF-055a) sin duplicados", () => {
    const rel = relacionadasPorTabla(escenaCiclo(), []);
    expect([...(rel.get("tabla:public.a") ?? [])].sort()).toEqual(["tabla:public.b", "tabla:public.c"]);
    expect(ausentes("tabla:public.a", new Set(["tabla:public.a", "tabla:public.b"]), rel)).toEqual(["tabla:public.c"]);
    expect(ausentes("tabla:public.a", new Set(["tabla:public.a", "tabla:public.b", "tabla:public.c"]), rel)).toEqual([]);
  });
});

describe("niveles de detalle (T010, D-006-1)", () => {
  it("el zoom elige el nivel por los umbrales de D-006-1", () => {
    expect(UMBRALES).toEqual({ relaciones: 0.25, compacto: 0.4, completo: 0.45 });
    expect(nivelPorZoom("dbml", 0.1)).toBe("esquematico");
    expect(nivelPorZoom("dbml", 0.25)).toBe("relaciones");
    expect(nivelPorZoom("dbml", 0.399)).toBe("relaciones");
    expect(nivelPorZoom("dbml", 0.4)).toBe("compacto");
    expect(nivelPorZoom("dbml", 0.449)).toBe("compacto");
    // Modelo pequeño a media anchura (005 RF-150): encaja hacia el 46 %.
    expect(nivelPorZoom("dbml", 0.45)).toBe("completo");
    expect(nivelPorZoom("dbml", 3)).toBe("completo");
  });

  it("una tabla fijada no cambia con el zoom ni con el nivel global; las demás sí (CA-054)", () => {
    const cfg = { global: null, porTabla: { "tabla:public.a": { nivel: "completo" as const, fijada: true } } };
    expect(nivelEfectivo(cfg, "tabla:public.a", 0.1)).toEqual({ nivel: "completo", fijada: true });
    expect(nivelEfectivo(cfg, "tabla:public.b", 0.1)).toEqual({ nivel: "esquematico", fijada: false });
    expect(nivelEfectivo({ ...cfg, global: "compacto" }, "tabla:public.b", 3)).toEqual({ nivel: "compacto", fijada: false });
    expect(nivelEfectivo({ ...cfg, global: "compacto" }, "tabla:public.a", 3)).toEqual({ nivel: "completo", fijada: true });
    // «Detallado» solo se alcanza por tabla o global, nunca por zoom.
    expect(nivelPorZoom("dbml", 100)).not.toBe("detallado");
  });

  const detalle: TablaDetalleDTO = {
    id: "tabla:public.c",
    nota: "Cobros",
    columnas: [
      { id: "columna:public.c.id", nombre: "id", tipo: "integer", nulable: false, pk: true, unica: false, incremento: true },
      { id: "columna:public.c.a_id", nombre: "a_id", tipo: "integer", nulable: true, pk: false, unica: false, incremento: false, predeterminado: "0" },
      { id: "columna:public.c.estado", nombre: "estado", tipo: "estado", nulable: false, pk: false, unica: true, incremento: false, nota: "Ciclo de vida" },
    ],
    indices: [{ nombre: "ix_c", columnas: ["a_id", "estado"], unico: false, pk: false }],
  };
  const c = escenaCiclo().elementos.find((x) => x.id === "tabla:public.c")!;
  const fila = (id: string, familia: "numero" | "enumeracion", tipo: string, m: Record<string, boolean> = {}) => ({
    ...escenaCiclo().elementos.find((x) => x.id === id)!,
    campo: { familia, tipo, ...m },
  });
  const hijos = [
    fila("columna:public.c.id", "numero", "integer", { pk: true }),
    fila("columna:public.c.a_id", "numero", "integer", { fk: true, nulable: true, indice: true }),
    fila("columna:public.c.estado", "enumeracion", "estado", { unico: true, indice: true }),
  ];
  const ver = (nivel: string, ...extra: [unknown?]) => describir("dbml", c, hijos, { nivel, extra: extra.length > 0 ? extra[0] : detalle });
  /** Cada fila como texto: marcas, nombre, tipo y «?», tal como se ven. */
  const filas = (nivel: string, ...extra: [unknown?]) =>
    (ver(nivel, ...extra).campos ?? []).map((f) =>
      [f.pk && "PK", f.fk && "FK", f.unico && "UQ", f.indice && "IX", f.nombre, f.tipo && `${f.tipo}${f.nulable ? "?" : ""}`, f.extra].filter(Boolean).join(" "),
    );

  it("esquemático: solo el nombre; relaciones: solo PK y FK, sin tipo", () => {
    expect(ver("esquematico").titulo).toBe("c");
    expect(ver("esquematico").campos).toBeUndefined();
    expect(filas("relaciones")).toEqual(["PK id", "FK a_id"]);
  });

  it("compacto: todas las columnas sin tipos, con la familia de su icono", () => {
    expect(filas("compacto")).toEqual(["PK id", "FK a_id", "estado"]);
    expect(ver("compacto").campos?.map((f) => f.familia)).toEqual(["numero", "numero", "enumeracion"]);
  });

  it("completo: tipos, nulabilidad, claves y restricciones", () => {
    expect(filas("completo")).toEqual(["PK id integer", "FK IX a_id integer?", "UQ IX estado estado"]);
    expect(ver("completo").campos?.map((f) => f.id)).toEqual(hijos.map((h) => h.id));
  });

  it("detallado: añade índices, valores predeterminados y comentarios", () => {
    const l = filas("detallado");
    expect(l[0]).toBe("PK id integer AUTOINCREMENT");
    expect(l[1]).toBe("FK IX a_id integer? = 0");
    expect(l[2]).toBe("UQ IX estado estado — Ciclo de vida");
    expect(ver("detallado").lineas).toEqual(["IX ix_c (a_id, estado)"]);
    expect(ver("detallado").subtitulo).toBe("Cobros");
  });

  it("sin detalle del modelo, completo conserva tipos y marcas de la escena", () => {
    expect(filas("completo", undefined)).toEqual(["PK id integer", "FK IX a_id integer?", "UQ IX estado estado"]);
  });
});

describe("enumeraciones y notas (PAR-034, PAR-035)", () => {
  it("la enumeración lista sus valores y la nota muestra su contenido", () => {
    const e = escenaCiclo();
    const en = e.elementos.find((x) => x.tipo === "enumeracion")!;
    expect(describir("dbml", en, e.elementos.filter((x) => x.padre === en.id), { nivel: "completo" })).toMatchObject({ titulo: "estado", subtitulo: "enum", tarjeta: true, icono: "list", campos: [{ nombre: "nuevo" }] });
    const nota = e.elementos.find((x) => x.tipo === "nota")!;
    expect(describir("dbml", nota, [], { nivel: "esquematico" })).toEqual({ titulo: "Revisar" });
  });
});

// ---- Estado con puertos falsos ----

function puertos(sobre: Partial<PuertosModelo> = {}) {
  const guardadas: VistaGuardadaDTO[] = [];
  const base: PuertosModelo = {
    sugerencias: vi.fn(async () => []),
    decidir: vi.fn(async (_d, id) => ({ id, origen: { tabla: "tabla:public.a", columnas: ["x"] }, destino: { tabla: "tabla:public.b", columnas: ["id"] }, motivo: "m", estado: "aceptada" as const })),
    logicas: vi.fn(async () => []),
    detalle: vi.fn(async () => []),
    // Recorrido en anchura a mano sobre el ciclo A → B → C → A.
    explorar: vi.fn(async (_d, _r, e): Promise<ExploracionPreviaDTO> => {
      const orden = ["tabla:public.a", "tabla:public.b", "tabla:public.c"];
      const i = orden.indexOf(e.origen);
      const n = Math.min(e.profundidad + 1, 3);
      return { tablas: Array.from({ length: n }, (_, k) => ({ id: orden[(i + k) % 3]!, nivel: k })), relaciones: [] };
    }),
    vistas: vi.fn(async (): Promise<VistaResumenDTO[]> => guardadas.map((v, i) => ({ id: `v${i}`, nombre: v.nombre, modalidad: v.modalidad, desactualizada: false, tablas: v.tablas }))),
    vistasGuardadas: vi.fn(async () => guardadas.map((v, i) => ({ id: `v${i}`, nombre: v.nombre, modalidad: v.modalidad }))),
    guardarVista: vi.fn(async (v) => {
      guardadas.push({ documentoId: v.documentoId, nombre: v.nombre, modalidad: v.modalidad, exploracion: v.exploracion, tablas: v.tablas, distribucion: v.distribucion, personalizaciones: v.personalizaciones });
      return { vistaId: `v${guardadas.length - 1}` };
    }),
    abrirVista: vi.fn(async (_d, _r, id) => guardadas[Number(id.slice(1))]!),
    renombrarVista: vi.fn(async () => {}),
    borrarVista: vi.fn(async () => {}),
    diferencias: vi.fn(async () => ({ altas: [], bajas: [] })),
    aceptarDiferencias: vi.fn(async (_d, _r, id) => guardadas[Number(id.slice(1))]!),
    ...sobre,
  };
  return base;
}

function estado(p: PuertosModelo = puertos()) {
  const sel = new Seleccion();
  const e = new EstadoDbml(p, "d", sel);
  return { e, sel, p };
}

describe("exploración (T011, RF-055a, RF-055b)", () => {
  it("explorar desde una tabla de la vista completa parte de esa tabla y cancelar restaura la vista exacta (CA-055c)", async () => {
    const { e } = estado();
    await e.cargar(escenaCiclo());
    expect(e.tablasVista).toBeNull();
    await e.explorar("tabla:public.a");
    expect(e.tablasVista).toEqual(["tabla:public.a"]);
    expect(e.exploracion.activa).toBe(true);
    expect([...e.previsualizadas].sort()).toEqual(["tabla:public.b"]);
    e.cancelarExploracion();
    expect(e.tablasVista).toBeNull();
    expect(e.exploracion.activa).toBe(false);
    expect(e.previsualizadas.size).toBe(0);
  });

  it("con un ciclo de tres tablas, uno a tres niveles no duplica el origen y la vista solo cambia al incorporar", async () => {
    const { e } = estado();
    await e.cargar(escenaCiclo());
    await e.explorar("tabla:public.a");
    for (const [prof, previstas] of [[1, 1], [2, 2], [3, 2]] as const) {
      await e.ajustarExploracion({ profundidad: prof });
      expect(e.previsualizadas.size, `profundidad ${prof}`).toBe(previstas);
      expect(e.previsualizadas.has("tabla:public.a")).toBe(false);
      expect(e.tablasVista).toEqual(["tabla:public.a"]);
    }
    await e.incorporar();
    expect(e.tablasVista).toEqual(["tabla:public.a", "tabla:public.b", "tabla:public.c"]);
    expect(e.exploracion.activa).toBe(false);
    expect(e.previsualizadas.size).toBe(0);
  });

  it("previsualizar una relacionada ausente, cerrar y no cambiar la vista; incorporarla sin duplicar (CA-055a)", async () => {
    const { e } = estado();
    await e.cargar(escenaCiclo());
    await e.abrirVistaDeTablas(["tabla:public.a"]);
    e.previsualizarTabla("tabla:public.b");
    expect(e.previsualizadas.has("tabla:public.b")).toBe(true);
    e.cancelarExploracion();
    expect(e.tablasVista).toEqual(["tabla:public.a"]);
    e.previsualizarTabla("tabla:public.b");
    await e.incorporar();
    await e.incorporar();
    expect(e.tablasVista).toEqual(["tabla:public.a", "tabla:public.b"]);
  });

  it("los indicadores cuentan las relacionadas ausentes y se pueden ocultar", async () => {
    const { e } = estado();
    await e.cargar(escenaCiclo());
    await e.abrirVistaDeTablas(["tabla:public.a"]);
    expect(e.ausentesDe("tabla:public.a").sort()).toEqual(["tabla:public.b", "tabla:public.c"]);
    expect(e.decoraciones.nodos.get("tabla:public.a")?.indicador?.texto).toBe("+2");
    e.ocultarIndicadores = true;
    expect(e.decoraciones.nodos.get("tabla:public.a")?.indicador).toBeUndefined();
  });

  it("las previsualizadas se marcan y las incorporadas ya no", async () => {
    const { e } = estado();
    await e.cargar(escenaCiclo());
    await e.explorar("tabla:public.a");
    expect(e.decoraciones.nodos.get("tabla:public.b")?.previsualizacion).toBe(true);
    expect(e.decoraciones.nodos.get("tabla:public.a")?.previsualizacion).toBeUndefined();
  });

  it("un fallo del servicio deja la vista intacta y expone el código", async () => {
    const { e } = estado(puertos({ explorar: vi.fn(async () => { throw new FalloDominio({ codigo: "REL-EXPLORACION-NO-VALIDA" }); }) }));
    await e.cargar(escenaCiclo());
    await e.explorar("tabla:public.a");
    expect(e.error?.codigo).toBe("REL-EXPLORACION-NO-VALIDA");
    expect(e.previsualizadas.size).toBe(0);
    e.cancelarExploracion();
    expect(e.tablasVista).toBeNull();
  });

  it("una respuesta tardía de una exploración anterior no pisa la nueva", async () => {
    let soltar: () => void = () => {};
    const lenta = new Promise<void>((r) => (soltar = r));
    let n = 0;
    const { e } = estado(
      puertos({
        explorar: vi.fn(async (_d, _r, x): Promise<ExploracionPreviaDTO> => {
          if (++n === 1) await lenta;
          return { tablas: x.profundidad === 1 ? [{ id: "tabla:public.a", nivel: 0 }, { id: "tabla:public.b", nivel: 1 }] : [{ id: "tabla:public.a", nivel: 0 }, { id: "tabla:public.c", nivel: 1 }], relaciones: [] };
        }),
      }),
    );
    await e.cargar(escenaCiclo());
    const primera = e.explorar("tabla:public.a"); // profundidad 1 → B, pero llega tarde
    await Promise.resolve();
    const segunda = e.ajustarExploracion({ profundidad: 2 });
    await segunda;
    soltar();
    await primera;
    expect([...e.previsualizadas]).toEqual(["tabla:public.c"]);
  });

  it("contraer una rama incorporada retira solo lo que incorporó", async () => {
    const { e } = estado();
    await e.cargar(escenaCiclo());
    await e.explorar("tabla:public.a");
    await e.incorporar();
    expect(e.tablasVista).toHaveLength(2);
    e.contraerRama("tabla:public.a");
    expect(e.tablasVista).toEqual(["tabla:public.a"]);
  });
});

describe("niveles en el estado (T010)", () => {
  it("fijar una tabla la marca con candado y el resto sigue al zoom", async () => {
    const { e } = estado();
    await e.cargar(escenaCiclo());
    e.fijarNivelTabla("tabla:public.a", "completo", true);
    const a = e.decoraciones.nodos.get("tabla:public.a");
    expect(a).toMatchObject({ nivel: "completo", nivelFijado: true });
    expect(e.decoraciones.nodos.get("tabla:public.b")?.nivel).toBeUndefined();
    e.fijarNivelGlobal("compacto");
    expect(e.decoraciones.nodos.get("tabla:public.b")?.nivel).toBe("compacto");
    expect(e.decoraciones.nodos.get("tabla:public.a")?.nivel).toBe("completo");
    e.fijarNivelTabla("tabla:public.a", "completo", false);
    expect(e.decoraciones.nodos.get("tabla:public.a")?.nivelFijado).toBeUndefined();
  });
});

describe("vistas guardadas (T012, RF-055c)", () => {
  it("guarda una vista estática con la exploración, las posiciones y los niveles y no cambia la vista de trabajo", async () => {
    const { e, p } = estado();
    await e.cargar(escenaCiclo(), 7);
    await e.explorar("tabla:public.a");
    await e.incorporar();
    e.fijarNivelTabla("tabla:public.a", "completo", true);
    const antes = [...(e.tablasVista ?? [])];
    await e.guardarVista("Ciclo", "estatica", { "tabla:public.a": { x: 5, y: 6 } });
    expect(p.guardarVista).toHaveBeenCalledWith(
      expect.objectContaining({
        documentoId: "d",
        revision: 7,
        nombre: "Ciclo",
        modalidad: "estatica",
        tablas: antes,
        distribucion: { "tabla:public.a": { x: 5, y: 6 } },
        personalizaciones: { "tabla:public.a": { nivel: "completo", fijada: true, camposOcultos: [] } },
        exploracion: expect.objectContaining({ origen: "tabla:public.a", profundidad: 1 }),
      }),
    );
    expect(e.tablasVista).toEqual(antes);
    expect(e.vistas).toHaveLength(1);
  });

  it("abrir una vista dinámica desactualizada muestra sus diferencias y aceptarlas la actualiza", async () => {
    const { e } = estado(
      puertos({
        vistas: vi.fn(async () => [{ id: "v0", nombre: "Din", modalidad: "dinamica" as const, desactualizada: true, tablas: ["tabla:public.a"] }]),
        abrirVista: vi.fn(async () => ({ documentoId: "d", id: "v0", nombre: "Din", modalidad: "dinamica" as const, exploracion: { origen: "tabla:public.a", profundidad: 1, direccion: "ambas" as const, tipos: [], esquemas: [] }, tablas: ["tabla:public.a"], distribucion: {}, personalizaciones: { "tabla:public.a": { nivel: "completo", fijada: true, camposOcultos: [] } } })),
        diferencias: vi.fn(async () => ({ altas: ["tabla:public.b"], bajas: [] })),
        aceptarDiferencias: vi.fn(async () => ({ documentoId: "d", id: "v0", nombre: "Din", modalidad: "dinamica" as const, exploracion: { origen: "tabla:public.a", profundidad: 1, direccion: "ambas" as const, tipos: [], esquemas: [] }, tablas: ["tabla:public.a", "tabla:public.b"], distribucion: {}, personalizaciones: {} })),
      }),
    );
    await e.cargar(escenaCiclo());
    expect(e.vistas[0]?.desactualizada).toBe(true);
    await e.abrirVista("v0");
    expect(e.tablasVista).toEqual(["tabla:public.a"]);
    expect(e.diferencias).toEqual({ altas: ["tabla:public.b"], bajas: [] });
    expect(e.niveles.porTabla["tabla:public.a"]).toEqual({ nivel: "completo", fijada: true });
    await e.aceptarDiferencias();
    expect(e.tablasVista).toEqual(["tabla:public.a", "tabla:public.b"]);
    expect(e.diferencias).toBeNull();
  });

  it("volver al modelo completo y las vistas que contienen una tabla", async () => {
    const { e } = estado(puertos({ vistas: vi.fn(async () => [{ id: "v0", nombre: "Solo B", modalidad: "estatica" as const, desactualizada: false, tablas: ["tabla:public.b"] }]), abrirVista: vi.fn(async () => ({ documentoId: "d", id: "v0", nombre: "Solo B", modalidad: "estatica" as const, exploracion: { origen: "tabla:public.b", profundidad: 1, direccion: "ambas" as const, tipos: [], esquemas: [] }, tablas: ["tabla:public.b"], distribucion: {}, personalizaciones: {} })) }));
    await e.cargar(escenaCiclo());
    await e.abrirVista("v0");
    expect(e.vistaActiva).toBe("v0");
    e.volverAlModelo();
    expect(e.tablasVista).toBeNull();
    expect(e.vistaActiva).toBeNull();
  });

  it("un nombre vacío no guarda nada", async () => {
    const { e, p } = estado();
    await e.cargar(escenaCiclo());
    await e.guardarVista("   ", "estatica", {});
    expect(p.guardarVista).not.toHaveBeenCalled();
    expect(e.error?.codigo).toBe("DBML-VISTA-NOMBRE-VACIO");
  });
});

describe("vistas borradas o renombradas fuera de la barra (014 T024, RF-061c)", () => {
  it("borrar la vista abierta deja sus tablas y posiciones como vista de trabajo sin guardar", async () => {
    let lista: VistaResumenDTO[] = [{ id: "v0", nombre: "Solo B", modalidad: "estatica", desactualizada: false, tablas: ["tabla:public.b"] }];
    const { e } = estado(puertos({ vistas: vi.fn(async () => lista), abrirVista: vi.fn(async () => ({ documentoId: "d", id: "v0", nombre: "Solo B", modalidad: "estatica" as const, exploracion: { origen: "tabla:public.b", profundidad: 1, direccion: "ambas" as const, tipos: [], esquemas: [] }, tablas: ["tabla:public.b"], distribucion: { "tabla:public.b": { x: 3, y: 4 } }, personalizaciones: {} })) }));
    await e.cargar(escenaCiclo());
    await e.abrirVista("v0");
    lista = [];
    await e.vistaModificada("v0", true);
    expect(e.vistaActiva).toBeNull();
    expect(e.tablasVista).toEqual(["tabla:public.b"]);
    expect(e.distribucionVista).toEqual({ "tabla:public.b": { x: 3, y: 4 } });
    expect(e.vistas).toEqual([]);
  });

  it("renombrar relee los nombres sin cambiar la vista abierta", async () => {
    let nombre = "Antes";
    const { e } = estado(puertos({ vistas: vi.fn(async () => [{ id: "v0", nombre, modalidad: "estatica" as const, desactualizada: false, tablas: [] }]) }));
    await e.cargar(escenaCiclo());
    e.vistaActiva = "v0";
    nombre = "Después";
    await e.vistaModificada("v0", false);
    expect(e.vistaActiva).toBe("v0");
    expect(e.vistas[0]?.nombre).toBe("Después");
  });

  it("si releer los nombres falla, conserva la lista y el aviso siguiente la recupera", async () => {
    let nombre = "Antes";
    let falla = false;
    const vistas = vi.fn(async () => {
      if (falla) throw new Error("sin respuesta");
      return [{ id: "v0", nombre, modalidad: "estatica" as const, desactualizada: false, tablas: [] }];
    });
    const { e } = estado(puertos({ vistas }));
    await e.cargar(escenaCiclo());
    nombre = "Después";
    falla = true;
    await e.vistaModificada("v0", false);
    expect(e.vistas[0]?.nombre).toBe("Antes");
    falla = false;
    await e.vistaModificada("v0", false);
    expect(e.vistas[0]?.nombre).toBe("Después");
  });
});

describe("sugerencias (RF-055)", () => {
  it("aceptar una sugerencia la deja como relación lógica y no cambia la escena física", async () => {
    const sug = { id: "sugerencia:x", origen: { tabla: "tabla:public.a", columnas: ["x"] }, destino: { tabla: "tabla:public.b", columnas: ["id"] }, motivo: "nombre-tabla-id", estado: "propuesta" as const };
    let lista = [sug];
    let logicas: { id: string; origen: typeof sug.origen; destino: typeof sug.destino }[] = [];
    const { e } = estado(
      puertos({
        sugerencias: vi.fn(async () => lista),
        logicas: vi.fn(async () => logicas),
        decidir: vi.fn(async () => {
          lista = [];
          logicas = [{ id: "logica:x", origen: sug.origen, destino: sug.destino }];
          return { ...sug, estado: "aceptada" as const };
        }),
      }),
    );
    await e.cargar(escenaCiclo());
    expect(e.extras.map((x) => [x.id, x.tipo])).toEqual([["sugerencia:x", "sugerida"]]);
    await e.decidir("sugerencia:x", "aceptar");
    expect(e.extras.map((x) => [x.id, x.tipo])).toEqual([["logica:x", "logica"]]);
    expect(e.escenaVista?.relaciones.map((r) => r.tipo)).toContain("logica");
  });

  it("rechazar u ocultar una sugerencia la retira del dibujo", async () => {
    const sug = { id: "sugerencia:x", origen: { tabla: "tabla:public.a", columnas: ["x"] }, destino: { tabla: "tabla:public.b", columnas: ["id"] }, motivo: "nombre-tabla-id", estado: "propuesta" as const };
    let lista: SugerenciaDTO[] = [sug];
    const { e } = estado(puertos({ sugerencias: vi.fn(async () => lista), decidir: vi.fn(async () => { lista = [{ ...sug, estado: "rechazada" as const }]; return lista[0]!; }) }));
    await e.cargar(escenaCiclo());
    await e.decidir("sugerencia:x", "rechazar");
    expect(e.extras).toEqual([]);
  });
});
