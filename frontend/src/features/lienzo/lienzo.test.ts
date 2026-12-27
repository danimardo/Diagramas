// 005 · Lógica del lienzo sin motor de dibujo: geometría, selección,
// extensiones y estado con puertos falsos (T010). El dibujo real con
// @xyflow/svelte y konva se comprueba en tests/e2e/lienzo.spec.ts.
import { describe, expect, it, vi } from "vitest";
import type { EscenaDTO } from "../../shared/contratos-escena";
import type { ComplementoDTO, ResultadoDistribucionDTO } from "../../shared/contratos-lienzo";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosLienzo } from "../../shared/puertos-lienzo";
import { EstadoLienzo } from "./estado.svelte";
import { describir, nivelPorZoom, registrarNiveles, registrarTipoNodo, seDibujaDentro, tipoNodo } from "./extensiones";
import { acompanarContenedores, ajustarACuadricula, alinear, desplazar, distribuirUniforme, ladosDeRelacion, limitesDe, redimensionar, TAMANO_MINIMO, type Caja } from "./geometria";
import { aCss, estiloDe } from "./estilo";
import { Seleccion } from "./seleccion.svelte";

const caja = (id: string, x: number, y: number, ancho = 10, alto = 10): Caja => ({ id, x, y, ancho, alto });

describe("geometría", () => {
  it("ajusta a la cuadrícula y no cambia con paso 0", () => {
    expect(ajustarACuadricula(13, 8)).toBe(16);
    expect(ajustarACuadricula(3, 8)).toBe(0);
    expect(ajustarACuadricula(13, 0)).toBe(13);
  });

  it("une una relación por los lados que se miran", () => {
    const o = caja("o", 0, 0);
    expect(ladosDeRelacion(o, caja("d", 30, 5))).toEqual(["derecha", "izquierda"]);
    expect(ladosDeRelacion(o, caja("d", -30, 5))).toEqual(["izquierda", "derecha"]);
    expect(ladosDeRelacion(o, caja("d", 2, 30))).toEqual(["abajo", "arriba"]);
    expect(ladosDeRelacion(o, caja("d", 12, -30))).toEqual(["arriba", "abajo"]);
    expect(ladosDeRelacion(o, o)).toEqual(["derecha", "izquierda"]);
  });

  it("alinea a la izquierda, derecha y centros y omite lo que no se mueve", () => {
    const cs = [caja("a", 0, 0, 10, 10), caja("b", 30, 20, 20, 10), caja("c", 5, 40, 10, 30)];
    expect(alinear(cs, "izquierda")).toEqual([
      { id: "b", x: 0, y: 20 },
      { id: "c", x: 0, y: 40 },
    ]);
    expect(alinear(cs, "derecha").find((m) => m.id === "a")).toEqual({ id: "a", x: 40, y: 0 });
    expect(alinear(cs, "centro-h").find((m) => m.id === "b")).toEqual({ id: "b", x: 15, y: 20 });
    expect(alinear(cs, "arriba").find((m) => m.id === "c")).toEqual({ id: "c", x: 5, y: 0 });
    expect(alinear(cs, "abajo").find((m) => m.id === "a")).toEqual({ id: "a", x: 0, y: 60 });
    expect(alinear([cs[0]!], "izquierda")).toEqual([]);
  });

  it("distribuye con huecos iguales y exige tres cajas", () => {
    const cs = [caja("a", 0, 0), caja("b", 12, 0), caja("c", 90, 0)];
    expect(distribuirUniforme(cs, "horizontal")).toEqual([{ id: "b", x: 45, y: 0 }]);
    expect(distribuirUniforme(cs.slice(0, 2), "horizontal")).toEqual([]);
    expect(distribuirUniforme([caja("a", 0, 0), caja("b", 0, 5), caja("c", 0, 40)], "vertical")).toEqual([{ id: "b", x: 0, y: 20 }]);
  });

  it("desplaza con o sin cuadrícula y calcula límites", () => {
    expect(desplazar([caja("a", 3, 3)], 8, 0, 8)).toEqual([{ id: "a", x: 8, y: 0 }]);
    expect(desplazar([caja("a", 3, 3)], 5, 5, null)).toEqual([{ id: "a", x: 8, y: 8 }]);
    expect(limitesDe([caja("a", 0, 0, 10, 10), caja("b", 20, 5, 10, 10)])).toEqual({ x: 0, y: 0, ancho: 30, alto: 15 });
    expect(limitesDe([])).toEqual({ x: 0, y: 0, ancho: 0, alto: 0 });
  });
});

describe("selección", () => {
  it("avisa solo cuando cambia y permite alternar y limpiar", () => {
    const s = new Seleccion();
    const oyente = vi.fn();
    const baja = s.suscribir(oyente);
    s.fijar(["a", "b"]);
    s.fijar(["b", "a"]); // mismo conjunto: sin aviso
    s.alternar("c");
    s.alternar("a");
    s.limpiar();
    expect(oyente.mock.calls.map((c) => c[0])).toEqual([["a", "b"], ["a", "b", "c"], ["b", "c"], []]);
    baja();
    s.fijar(["z"]);
    expect(oyente).toHaveBeenCalledTimes(4);
  });

  it("pide revelar un elemento con un contador que cambia aunque sea el mismo", () => {
    const s = new Seleccion();
    s.pedirRevelar("a");
    const n1 = s.revelar?.n;
    s.pedirRevelar("a");
    expect(s.revelar?.n).toBe((n1 ?? 0) + 1);
  });
});

describe("puntos de extensión", () => {
  const el = { id: "tabla:a", tipo: "tabla", geometria: { x: 0, y: 0, ancho: 1, alto: 1 }, etiqueta: "usuarios" };
  const col = { id: "columna:a.id", tipo: "columna", geometria: { x: 0, y: 0, ancho: 1, alto: 1 }, etiqueta: "id", padre: "tabla:a" };

  it("describe por defecto con el título y las etiquetas de los hijos", () => {
    expect(describir("dbml", el)).toEqual({ titulo: "usuarios" });
    expect(describir("dbml", el, [col])).toEqual({ titulo: "usuarios", lineas: ["id"] });
  });

  it("un lenguaje registra su tipo de nodo y lo retira", () => {
    const baja = registrarTipoNodo("bpmn", { tipo: "carril", contenedor: true, ancho: 400 });
    expect(tipoNodo("bpmn", "carril").contenedor).toBe(true);
    expect(tipoNodo("dbml", "carril").contenedor).toBeUndefined();
    expect(seDibujaDentro("bpmn", { ...el, tipo: "carril" })).toBe(false);
    expect(seDibujaDentro("dbml", el)).toBe(true);
    baja();
    expect(tipoNodo("bpmn", "carril").ancho).toBe(160);
  });

  it("el nivel de detalle sale del zoom y se puede sustituir por lenguaje", () => {
    expect(nivelPorZoom(undefined, 0.1)).toBe("esquematico");
    expect(nivelPorZoom(undefined, 0.4)).toBe("resumen");
    expect(nivelPorZoom(undefined, 2)).toBe("completo");
    const baja = registrarNiveles("dbml", { niveles: [{ nivel: "uno", desde: 0 }, { nivel: "dos", desde: 1 }] });
    expect(nivelPorZoom("dbml", 0.5)).toBe("uno");
    expect(nivelPorZoom("dbml", 1)).toBe("dos");
    baja();
    expect(nivelPorZoom("dbml", 1)).toBe("completo");
  });
});

describe("estilo", () => {
  it("traduce tokens a variables CSS y descarta grosores no válidos", () => {
    expect(aCss("token:cat-0")).toBe("var(--cat-0)");
    expect(aCss("#112233")).toBe("#112233");
    expect(
      estiloDe([
        { propiedad: "relleno", valor: "token:surface-raised", origen: "tema" },
        { propiedad: "borde", valor: "#336699", origen: "manual" },
        { propiedad: "grosor", valor: "3", origen: "tema" },
      ]),
    ).toEqual({ relleno: "var(--surface-raised)", borde: "#336699", grosor: 3, acento: "#336699" });
    expect(estiloDe([{ propiedad: "grosor", valor: "-1", origen: "tema" }])).toEqual({});
    expect(estiloDe([{ propiedad: "grosor", valor: "999", origen: "tema" }])).toEqual({});
  });
});

const escena: EscenaDTO = {
  documentoId: "doc", revision: 4, estado: "vigente", motor: { nombre: "p", version: "1" },
  elementos: [
    { id: "tabla:a", tipo: "tabla", geometria: { x: 10, y: 20, ancho: 100, alto: 50 }, etiqueta: "a" },
    { id: "tabla:b", tipo: "tabla", geometria: { x: 200, y: 20, ancho: 100, alto: 50 }, etiqueta: "b" },
  ],
  relaciones: [], limites: { x: 0, y: 0, ancho: 300, alto: 70 },
};

function puertos(extra: Partial<PuertosLienzo> = {}): PuertosLienzo & { llamadas: string[] } {
  const llamadas: string[] = [];
  let rev = 0;
  const comp = (): ComplementoDTO => ({ documentoId: "doc", revisionVisual: rev, elementos: [{ id: "tabla:a", x: 50, y: 60, fijado: true, ajustes: {} }], reglas: [], estilos: [] });
  const registrar = <A extends unknown[], R>(n: string, r: (...a: A) => R) => (...a: A): R => (llamadas.push(n), r(...a));
  return {
    llamadas,
    obtener: registrar("obtener", () => Promise.resolve(comp())),
    aplicar: registrar("aplicar", () => Promise.resolve({ revisionVisual: ++rev })),
    resolver: registrar("resolver", (_d: string, id: string) => Promise.resolve([{ propiedad: "relleno", valor: id === "tabla:a" ? "#336699" : "token:surface-raised", origen: id === "tabla:a" ? ("manual" as const) : ("tema" as const) }])),
    quitarAjuste: registrar("quitarAjuste", () => Promise.resolve({ revisionVisual: ++rev })),
    estilos: registrar("estilos", () => Promise.resolve({ ambito: "proyecto" as const, huella: "h", soloLectura: false, estilos: [], reglas: [] })),
    guardarEstilos: registrar("guardarEstilos", () => Promise.resolve({ ambito: "proyecto" as const, huella: "i", soloLectura: false, estilos: [], reglas: [] })),
    deshacer: registrar("deshacer", () => Promise.resolve({ revisionVisual: ++rev })),
    rehacer: registrar("rehacer", () => Promise.resolve({ revisionVisual: ++rev })),
    distribuir: registrar("distribuir", () => Promise.resolve({ operacionId: "op1" })),
    resultadoDistribucion: registrar("resultado", (): Promise<ResultadoDistribucionDTO> => Promise.resolve({ operacionId: "op1", terminada: true, estado: "terminada", posiciones: {}, desplazamientoMedio: 0, cruces: 0, crucesAntes: 0 })),
    aplicarDistribucion: registrar("aplicarDistribucion", () => Promise.resolve({ revisionVisual: ++rev })),
    cancelarDistribucion: registrar("cancelar", () => Promise.resolve()),
    ...extra,
  };
}

describe("EstadoLienzo", () => {
  it("el complemento manda sobre la geometría de la escena y los fijados salen de él", async () => {
    const e = new EstadoLienzo(puertos(), "doc");
    await e.cargar(escena);
    expect(e.cajas(escena).get("tabla:a")).toEqual({ id: "tabla:a", x: 50, y: 60, ancho: 100, alto: 50 });
    expect(e.cajas(escena).get("tabla:b")?.x).toBe(200);
    expect([...e.fijados]).toEqual(["tabla:a"]);
    expect(e.estilos.get("tabla:a")?.relleno).toBe("#336699");
    expect(e.estilos.get("tabla:b")?.relleno).toBe("var(--surface-raised)");
  });

  it("mover aplica un grupo de posiciones con la revisión visual vigente y recarga", async () => {
    const p = puertos();
    const aplicar = vi.spyOn(p, "aplicar");
    const e = new EstadoLienzo(p, "doc");
    await e.cargar(escena);
    expect(await e.mover([{ id: "tabla:b", x: 8, y: 16 }], escena)).toBe(true);
    expect(aplicar).toHaveBeenCalledWith({ documentoId: "doc", revisionVisualBase: 0, grupo: "mover", cambios: [{ tipo: "posicion", elementoId: "tabla:b", x: 8, y: 16 }] });
    expect(e.revisionVisual).toBe(1); // recargó el complemento tras aplicar
    expect(p.llamadas.filter((l) => l === "obtener").length).toBe(2);
  });

  it("un rechazo de Go queda en `error` con sus parámetros y el estado se resincroniza", async () => {
    const p = puertos({ aplicar: () => Promise.reject(new FalloDominio({ codigo: "CMP-COLOR-SIN-CONTRASTE", parametros: { relacion: "2.10", minimo: "3", tema: "claro" } })) });
    const e = new EstadoLienzo(p, "doc");
    await e.cargar(escena);
    const ok = await e.aplicar([{ tipo: "ajuste", elementoId: "tabla:b", propiedad: "relleno", valor: "#EEEEEE" }], "estilo", escena);
    expect(ok).toBe(false);
    expect(e.error).toEqual({ codigo: "CMP-COLOR-SIN-CONTRASTE", parametros: { relacion: "2.10", minimo: "3", tema: "claro" } });
    expect(p.llamadas.filter((l) => l === "obtener").length).toBe(2);
  });

  it("reorganizar envía los fijados y, si hay selección, solo ella; luego aplica en un paso", async () => {
    const p = puertos();
    const distribuir = vi.spyOn(p, "distribuir");
    const e = new EstadoLienzo(p, "doc");
    await e.cargar(escena);
    e.seleccion.fijar(["tabla:b"]);
    expect(await e.reorganizar({ modo: "inteligente", alcance: "seleccion" }, 4, escena)).toBe(true);
    expect(distribuir).toHaveBeenCalledWith({ documentoId: "doc", revision: 4, modo: "inteligente", alcance: "seleccion", seleccion: ["tabla:b"], fijados: ["tabla:a"] });
    expect(p.llamadas).toContain("aplicarDistribucion");
    expect(e.reorganizacion).toBe("aplicada");
    expect(e.aplicadas).toBe(1);
  });

  it("si el motor falla no se aplica nada y se informa del código", async () => {
    const p = puertos({
      resultadoDistribucion: () => Promise.resolve({ operacionId: "op1", terminada: true, estado: "fallida", codigo: "REN-TOPE-SUPERADO", posiciones: {}, desplazamientoMedio: 0, cruces: 0, crucesAntes: 0 }),
    });
    const e = new EstadoLienzo(p, "doc");
    await e.cargar(escena);
    expect(await e.reorganizar({ modo: "automatica", alcance: "todo" }, 4, escena)).toBe(false);
    expect(p.llamadas).not.toContain("aplicarDistribucion");
    expect(e.reorganizacion).toBe("fallida");
    expect(e.error?.codigo).toBe("REN-TOPE-SUPERADO");
  });

  it("deshacer y rehacer llaman a Go y recargan", async () => {
    const p = puertos();
    const e = new EstadoLienzo(p, "doc");
    await e.cargar(escena);
    await e.deshacer(escena);
    await e.rehacer(escena);
    expect(p.llamadas.filter((l) => l === "deshacer" || l === "rehacer")).toEqual(["deshacer", "rehacer"]);
  });
});

describe("mover un contenedor arrastra a sus hijos (008 T007)", () => {
  // Carril con dos tareas y una subtarea anidada; una tarea fuera del carril.
  const padres = new Map<string, string | undefined>([
    ["carril", undefined],
    ["t1", "carril"],
    ["t2", "carril"],
    ["sub", "t2"],
    ["fuera", undefined],
  ]);
  const cajas = new Map<string, Caja>([
    ["carril", caja("carril", 0, 0, 400, 100)],
    ["t1", caja("t1", 20, 20)],
    ["t2", caja("t2", 100, 20)],
    ["sub", caja("sub", 110, 30)],
    ["fuera", caja("fuera", 500, 500)],
  ]);
  const contenedores = new Set(["carril"]);

  it("lleva a los descendientes el mismo desplazamiento que el carril", () => {
    const r = acompanarContenedores([{ id: "carril", x: 40, y: 16 }], cajas, padres, contenedores, new Set());
    expect(Object.fromEntries(r.map((m) => [m.id, [m.x, m.y]]))).toEqual({ carril: [40, 16], t1: [60, 36], t2: [140, 36], sub: [150, 46] });
  });

  it("no mueve dos veces lo que ya se movía, ni lo fijado, ni lo ajeno al carril", () => {
    const r = acompanarContenedores(
      [
        { id: "carril", x: 8, y: 0 },
        { id: "t1", x: 99, y: 99 },
      ],
      cajas,
      padres,
      contenedores,
      new Set(["t2"]),
    );
    const por = Object.fromEntries(r.map((m) => [m.id, [m.x, m.y]]));
    expect(por["t1"]).toEqual([99, 99]);
    expect(por["t2"]).toBeUndefined();
    expect(por["fuera"]).toBeUndefined();
    expect(por["sub"]).toEqual([118, 30]);
  });

  it("deja igual el movimiento de un elemento que no es contenedor", () => {
    const m = [{ id: "t1", x: 28, y: 20 }];
    expect(acompanarContenedores(m, cajas, padres, contenedores, new Set())).toEqual(m);
  });
});

describe("EstadoLienzo con movimientos en cola y un puerto lento", () => {
  // Doble de Go: guarda posiciones y revisión, y no confirma cada cambio hasta `soltar()`.
  function lento() {
    const posiciones = new Map<string, { x: number; y: number }>();
    const espera: ((fallo: boolean) => void)[] = [];
    let rev = 0;
    const p = puertos({
      obtener: () =>
        Promise.resolve({
          documentoId: "doc",
          revisionVisual: rev,
          elementos: [...posiciones].map(([id, v]) => ({ id, ...v, fijado: false, ajustes: {} })),
          reglas: [],
          estilos: [],
        }),
      aplicar: (s) =>
        new Promise((bien, mal) => {
          espera.push((fallo) => {
            if (fallo || s.revisionVisualBase !== rev) return mal(new FalloDominio({ codigo: "CMP-REVISION-OBSOLETA" }));
            for (const c of s.cambios) if (c.tipo === "posicion") posiciones.set(c.elementoId!, { x: c.x!, y: c.y! });
            bien({ revisionVisual: ++rev });
          });
        }),
    });
    const soltar = async (fallo = false) => {
      await vi.waitFor(() => expect(espera.length).toBeGreaterThan(0));
      espera.shift()!(fallo);
    };
    return { p, posiciones, soltar, cambioExterno: (id: string, x: number, y: number) => (posiciones.set(id, { x, y }), ++rev) };
  }
  const y = (e: EstadoLienzo, id = "tabla:b") => e.cajas(escena).get(id)!.y;
  /** Como el teclado: el paso siguiente sale de lo que se ve. */
  const bajar = (e: EstadoLienzo) => e.mover([{ id: "tabla:b", x: 200, y: y(e) + 80 }], escena);

  it("no retrocede al confirmarse un cambio mientras quedan otros en cola", async () => {
    const { p, posiciones, soltar } = lento();
    const e = new EstadoLienzo(p, "doc");
    await e.cargar(escena);
    const a = bajar(e);
    const b = bajar(e);
    expect(y(e)).toBe(180);
    await soltar();
    await a;
    expect(y(e)).toBe(180); // antes volvía a 100
    const c = bajar(e);
    await soltar();
    await soltar();
    await Promise.all([b, c]);
    expect(y(e)).toBe(260);
    expect(posiciones.get("tabla:b")).toEqual({ x: 200, y: 260 });
    expect(e.error).toBeNull();
  });

  it("un cambio que falla no deja su posición y los siguientes se conservan", async () => {
    const { p, soltar } = lento();
    const e = new EstadoLienzo(p, "doc");
    await e.cargar(escena);
    const a = e.mover([{ id: "tabla:a", x: 8, y: 8 }], escena);
    const b = bajar(e);
    await soltar(true);
    expect(await a).toBe(false);
    expect(e.cajas(escena).get("tabla:a")?.y).toBe(20);
    expect(y(e)).toBe(100);
    await soltar(true);
    expect(await b).toBe(false);
    expect(y(e)).toBe(20);
    expect(e.error?.codigo).toBe("CMP-REVISION-OBSOLETA");
  });

  it("deshacer en cola y una recarga externa respetan lo pendiente y acaban en lo que dice Go", async () => {
    const { p, soltar, cambioExterno } = lento();
    const e = new EstadoLienzo(p, "doc");
    await e.cargar(escena);
    const a = bajar(e);
    const d = e.deshacer(escena);
    // Otra ventana cambia el complemento antes de que se confirme el movimiento.
    const revision = cambioExterno("tabla:a", 400, 400);
    const s = e.sincronizar(revision);
    await e.cargar(escena);
    expect(y(e)).toBe(100);
    expect(y(e, "tabla:a")).toBe(400);
    await soltar(); // revisión obsoleta: se rechaza y se resincroniza
    expect(await a).toBe(false);
    await Promise.all([d, s]);
    expect(y(e)).toBe(20);
    expect(y(e, "tabla:a")).toBe(400);
  });
});

describe("EstadoLienzo con una recarga que se contesta tarde", () => {
  // La escena nueva recarga fuera de la cola: su respuesta puede llegar después
  // de un cambio posterior. Cada lectura se toma al pedirla y `retener` la demora.
  function tardio(fallaUnaVez = false) {
    let posicion = 20;
    let rev = 0;
    let retener = false;
    let pendiente: (() => void) | null = null;
    let fallar = fallaUnaVez;
    const p = puertos({
      obtener: () => {
        const foto = { documentoId: "doc", revisionVisual: rev, elementos: [{ id: "tabla:b", x: 200, y: posicion, fijado: false, ajustes: {} }], reglas: [], estilos: [] };
        if (!retener) return Promise.resolve(foto);
        retener = false;
        return new Promise((bien) => (pendiente = () => bien(foto)));
      },
      aplicar: (s) => {
        if (fallar) {
          fallar = false;
          return Promise.reject(new FalloDominio({ codigo: "CMP-ESCRITURA" }));
        }
        for (const c of s.cambios) if (c.tipo === "posicion") posicion = c.y!;
        return Promise.resolve({ revisionVisual: ++rev });
      },
      deshacer: () => Promise.resolve(((posicion = 20), { revisionVisual: ++rev })),
    });
    const e = new EstadoLienzo(p, "doc");
    const recargaTardia = async () => {
      retener = true;
      const c = e.cargar(escena);
      return async () => {
        pendiente!();
        await c;
      };
    };
    return { e, recargaTardia };
  }
  const y = (e: EstadoLienzo) => e.cajas(escena).get("tabla:b")!.y;
  const mover = (e: EstadoLienzo, a: number) => e.mover([{ id: "tabla:b", x: 200, y: a }], escena);

  it("no pisa un movimiento confirmado después de pedirla", async () => {
    const { e, recargaTardia } = tardio();
    await e.cargar(escena);
    const llegar = await recargaTardia();
    await mover(e, 300);
    await llegar();
    expect(y(e)).toBe(300); // antes volvía a 20 aunque Go tenía 300
    expect(e.revisionVisual).toBe(1);
  });

  it("no recupera lo que un deshacer posterior quitó", async () => {
    const { e, recargaTardia } = tardio();
    await e.cargar(escena);
    await mover(e, 300);
    const llegar = await recargaTardia();
    await e.deshacer(escena);
    await llegar();
    expect(y(e)).toBe(20);
  });

  it("tras un cambio rechazado conserva el error, y el siguiente se aplica", async () => {
    const { e, recargaTardia } = tardio(true);
    await e.cargar(escena);
    const llegar = await recargaTardia();
    expect(await mover(e, 300)).toBe(false);
    await llegar();
    expect(y(e)).toBe(20);
    expect(e.error?.codigo).toBe("CMP-ESCRITURA");
    expect(await mover(e, 400)).toBe(true);
    expect(y(e)).toBe(400);
  });
});

describe("redimensionar (010 RF-116)", () => {
  it("cambia ancho y alto desde la esquina superior izquierda, ajustando a la cuadrícula", () => {
    expect(redimensionar([caja("a", 3, 5, 100, 50)], 8, 0, null)).toEqual([{ id: "a", x: 3, y: 5, ancho: 108, alto: 50 }]);
    expect(redimensionar([caja("a", 3, 5, 100, 50)], 0, -8, 8)).toEqual([{ id: "a", x: 3, y: 5, ancho: 100, alto: 40 }]);
  });

  it("no baja del mínimo ni agranda lo que ya era menor, y omite lo que no cambia", () => {
    expect(redimensionar([caja("a", 0, 0, 30, 30)], -80, 0, null)).toEqual([{ id: "a", x: 0, y: 0, ancho: TAMANO_MINIMO, alto: 30 }]);
    expect(redimensionar([caja("a", 0, 0, 10, 10)], -8, -8, null)).toEqual([]);
  });

  it("los elementos proporcionales (eventos y compuertas) conservan la proporción y el mínimo", () => {
    const prop = new Set(["e"]);
    expect(redimensionar([caja("e", 0, 0, 36, 36)], 8, 0, null, prop)).toEqual([{ id: "e", x: 0, y: 0, ancho: 44, alto: 44 }]);
    expect(redimensionar([caja("e", 0, 0, 36, 36)], 0, 80, null, prop)).toEqual([{ id: "e", x: 0, y: 0, ancho: 116, alto: 116 }]);
    expect(redimensionar([caja("e", 0, 0, 100, 50)], -80, 0, null, prop)).toEqual([{ id: "e", x: 0, y: 0, ancho: 48, alto: 24 }]);
    expect(redimensionar([caja("e", 0, 0, 24, 24), caja("t", 0, 0, 40, 40)], -8, 0, null, prop)).toEqual([{ id: "t", x: 0, y: 0, ancho: 32, alto: 40 }]);
  });

  it("aplica posición y tamaño en un solo grupo y solo envía la posición si cambia", async () => {
    const p = puertos();
    const aplicar = vi.spyOn(p, "aplicar");
    const e = new EstadoLienzo(p, "doc");
    await e.cargar(escena);
    const antes = e.cajas(escena).get("tabla:b")!;
    expect(await e.redimensionar([{ id: "tabla:b", x: antes.x, y: antes.y, ancho: 240, alto: 96 }], escena)).toBe(true);
    expect(aplicar).toHaveBeenLastCalledWith({ documentoId: "doc", revisionVisualBase: 0, grupo: "redimensionar", cambios: [{ tipo: "tamano", elementoId: "tabla:b", ancho: 240, alto: 96 }] });
    await e.redimensionar([{ id: "tabla:b", x: 8, y: 16, ancho: 250, alto: 96 }], escena);
    expect(aplicar.mock.calls.at(-1)![0].cambios).toEqual([
      { tipo: "posicion", elementoId: "tabla:b", x: 8, y: 16 },
      { tipo: "tamano", elementoId: "tabla:b", ancho: 250, alto: 96 },
    ]);
  });

  it("muestra el tamaño pedido antes de que Go conteste y recupera el suyo si lo rechaza", async () => {
    let rechazar!: () => void;
    const p = puertos({ aplicar: () => new Promise((_, mal) => (rechazar = () => mal(new FalloDominio({ codigo: "CMP-SOLO-LECTURA" })))) });
    const e = new EstadoLienzo(p, "doc");
    await e.cargar(escena);
    const antes = e.cajas(escena).get("tabla:b")!;
    const pedido = e.redimensionar([{ id: "tabla:b", x: antes.x, y: antes.y, ancho: 300, alto: 120 }], escena);
    expect(e.cajas(escena).get("tabla:b")).toMatchObject({ ancho: 300, alto: 120 });
    await vi.waitFor(() => expect(rechazar).toBeTypeOf("function"));
    rechazar();
    expect(await pedido).toBe(false);
    expect(e.error?.codigo).toBe("CMP-SOLO-LECTURA");
    expect(e.cajas(escena).get("tabla:b")).toEqual(antes);
  });
});
