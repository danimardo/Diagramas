// Dobles en memoria de los puertos de 015 (arnés aislado y pruebas de
// componente). Reproducen lo que decide Go: destructivas excluidas, simulación
// obligatoria con riesgo alto, simulación obsoleta al cambiar el destino.
import type { ComparacionCmp, ComparacionGuardada, ConfigurarMig, Conjunto, Correspondencia, Migracion, OperacionMig, ProgresoSimulacion } from "../../shared/contratos-migraciones";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosMigraciones } from "../../shared/puertos-migraciones";

export interface Dobles {
  puertos: PuertosMigraciones;
  enlaces: { origen: string; destino: string }[];
  generaciones: string[];
  /** Comparaciones pedidas: base de tres bandas e informes de vistas escritos. */
  bases: (string | undefined)[];
  /** Lo hecho sobre el modelo con «Actualizar el modelo» (RF-060b). */
  modelo: string[];
  fallarModelo(codigo: string | null): void;
  informes: string[];
  /** Emite un estado de la simulación «t1» como haría el servicio. */
  progreso(estado: string): void;
  /** Simula que la simulación anterior superó el umbral (RF-063q): solo ofrece pasar a manual. */
  ofrecerManual(): void;
  /** Con todo bloqueado, Generar devuelve solo informe y revisión. */
  bloquearTodo(): void;
}

const op = (id: string, tipo: string, objeto: string, p: Partial<OperacionMig> = {}): OperacionMig => ({
  id, tipo, objeto, riesgo: "bajo", reversibilidad: "reversible", destructiva: false, estado: "incluida", dependencias: [], autorizada: false, ...p,
});

const columna = (id: string, nombre: string, detalle: string) => ({ id, tipo: "columna", nombre, detalle });
const tabla = (id: string, nombre: string, partes: ComparacionCmp["estructura"]["antes"][number]["partes"]) => ({ id, tipo: "tabla", nombre, partes });

export const COMPARACION: ComparacionCmp = {
  id: "cmp-1",
  alcance: "estructura",
  diferencias: [
    { id: "d1", tipo: "alta", elementoTipo: "tabla", objeto: "tabla:public.nueva", nombre: "nueva" },
    { id: "d2", tipo: "baja", elementoTipo: "tabla", objeto: "tabla:public.viejo", nombre: "viejo" },
    { id: "d3", tipo: "cambio", elementoTipo: "columna", objeto: "columna:public.t.x", nombre: "x", aspecto: "tipo", valorAntes: "integer", valorDespues: "bigint" },
    { id: "d4", tipo: "baja", elementoTipo: "columna", objeto: "columna:public.t.nombre", tabla: "tabla:public.t", nombre: "nombre" },
    { id: "d5", tipo: "alta", elementoTipo: "columna", objeto: "columna:public.t.name", tabla: "tabla:public.t", nombre: "name" },
  ],
  conflictos: [],
  soloOrigen: [],
  soloDestino: [],
  sinDiferencias: false,
  estructura: {
    antes: [
      tabla("tabla:public.t", "t", [columna("columna:public.t.x", "x", "integer"), columna("columna:public.t.nombre", "nombre", "text")]),
      tabla("tabla:public.viejo", "viejo", [columna("columna:public.viejo.id", "id", "integer")]),
    ],
    despues: [
      tabla("tabla:public.nueva", "nueva", [{ id: "foranea:fk", tipo: "foranea", nombre: "fk", detalle: "t → x", referencia: "tabla:public.t" }]),
      tabla("tabla:public.t", "t", [columna("columna:public.t.x", "x", "bigint"), columna("columna:public.t.name", "name", "text")]),
    ],
  },
};

export function crearDobles(): Dobles {
  const conflicto = (id: string) => ({ id, objeto: `columna:public.t.${id}`, aspecto: "tipo", base: "varchar(100)", local: "varchar(200)", remoto: "varchar(150)", resolucion: "pendiente" });
  const TRES_BANDAS: ComparacionCmp = {
    ...COMPARACION,
    id: "cmp-3",
    diferencias: [{ id: "r1", tipo: "alta", elementoTipo: "tabla", objeto: "tabla:public.remota", nombre: "remota", origen: "remoto" }],
    conflictos: [conflicto("a"), conflicto("b")],
  };
  // Como el servicio: la resolución decide la consecuencia (RF-060a).
  const consecuencia: Record<string, string> = { pendiente: "pendiente", remoto: "solo-modelo", local: "operacion", manual: "operacion" };
  const conResumen = (): ComparacionCmp => ({
    ...TRES_BANDAS,
    resumenMigracion: [
      { id: "r1", objeto: "tabla:public.remota", consecuencia: "solo-modelo" },
      ...TRES_BANDAS.conflictos.map((c) => ({ id: c.id, objeto: c.objeto, aspecto: c.aspecto, consecuencia: consecuencia[c.resolucion]! })),
    ],
  });
  let simulado = false;
  let excluidas = new Set<string>(["op-baja"]);
  let autorizadas = new Set<string>();
  let motor = "postgres";
  let todoBloqueado = false;
  let falloModelo: string | null = null;
  let escuchas: ((p: ProgresoSimulacion) => void)[] = [];
  const d: Dobles = { puertos: undefined as unknown as PuertosMigraciones, enlaces: [], generaciones: [], bases: [], modelo: [], fallarModelo: (c) => (falloModelo = c), informes: [], bloquearTodo: () => (todoBloqueado = true), ofrecerManual: () => (ofertaManual = true), progreso: (e) => escuchas.forEach((cb) => cb({ tareaId: "t1", migracionId: "mig-1", estado: e, progreso: 0 })) };

  const estado = (): Migracion => {
    const ops: OperacionMig[] = [
      op("op-crear", "crear-tabla", "tabla:public.nueva", { riesgo: "alto", reversibilidad: "reversible" }),
      op("op-baja", "borrar-tabla", "tabla:public.viejo", {
        riesgo: "critico", reversibilidad: "irreversible", destructiva: true, estado: excluidas.has("op-baja") && !autorizadas.has("op-baja") ? "excluida" : "incluida", autorizada: autorizadas.has("op-baja"),
      }),
      op("op-dep", "crear-foranea", "foranea:public.nueva.fk", { dependencias: ["op-crear"], estado: excluidas.has("op-crear") ? "revision-manual" : "incluida", motivo: excluidas.has("op-crear") ? "depende-de:op-crear" : undefined }),
    ].map((o) => (o.id === "op-crear" && excluidas.has("op-crear") ? { ...o, estado: "excluida" as const } : o));
    const habilitado = simulado;
    return {
      id: "mig-1", proyectoId: "p1", motor, version: "16", estrategia: "global", modalidad: "unico",
      recomendacion: { estrategia: "global", motivo: "todas-transaccionales" }, avisos: [], operaciones: ops,
      arboles: excluidas.has("op-crear") ? { "op-crear": { raiz: "op-crear", ramas: [{ operacion: "op-dep", requisito: "op-crear", ramas: [] }] } } : {},
      simulacion: simulado ? { vigente: !motorCambiado, completadaEn: "2026-12-21T12:00:00Z", correctas: ["op-crear"], errores: [], bloqueadas: [], advertencias: [] } : null,
      simulacionDescartada: false,
      secciones: [
        { id: "destino", estado: "completa" }, { id: "operaciones", estado: "completa" }, { id: "estrategia", estado: "completa" },
        { id: "simulacion", estado: simulado && !motorCambiado ? "completa" : "pendiente", motivo: simulado ? undefined : "sin-simular" },
        { id: "generacion", estado: habilitado && !motorCambiado ? "completa" : "bloqueada" },
      ],
      generarHabilitado: (habilitado && !motorCambiado) || todoBloqueado,
      motivoGenerar: (habilitado && !motorCambiado) || todoBloqueado ? undefined : motorCambiado ? "MIG-SIMULACION-OBSOLETA" : "MIG-SIMULACION-REQUERIDA",
      instantaneaAnterior: false, pendientes: [], modoRecalculo: manual ? "manual" : "automatico", factorRecalculo: manual ? "preferencia" : undefined, umbralSegundos: umbral,
      ofertaManual: ofertaManual && !manual, origenModo: modoLocal ? "proyecto" : "predeterminado", origenUmbral: umbralLocal ? "proyecto" : "predeterminado",
    };
  };
  let motorCambiado = false;
  let manual = false;
  let umbral = 10;
  // Excepciones del proyecto y oferta por duración previa (RF-018a, RF-063q).
  let modoLocal = false;
  let umbralLocal = false;
  let ofertaManual = false;
  // Como el servicio: vincular convierte la baja y el alta en un renombrado.
  const vinculos = new Map<string, string>();
  let conjuntos: Conjunto[] = [];
  const nombre = (id: string) => id.replace(/^[a-z]+:/, "");
  const comparacion = (): ComparacionCmp => ({
    ...COMPARACION,
    diferencias: COMPARACION.diferencias.flatMap((x) => {
      if ([...vinculos.values()].includes(x.objeto)) return [];
      const destino = vinculos.get(x.objeto);
      return [destino ? { ...x, id: `ren-${x.id}`, tipo: "renombrado" as const, destino } : x];
    }),
  });
  const propuestas = (): Correspondencia[] =>
    [...vinculos].map(([o, dst]) => ({
      diferenciaId: `ren-${COMPARACION.diferencias.find((x) => x.objeto === o)?.id}`,
      origen: { nombre: nombre(o), huella: "h" }, destino: { nombre: nombre(dst), huella: "h" }, confianza: 1, nivel: "alta" as const, estado: "confirmada",
    }));
  const guardadas: ComparacionGuardada[] = [];
  d.puertos = {
    comparacion: {
      guardar: async (_p, _id, nombre) => {
        const g = { id: `cmg-${guardadas.length + 1}`, nombre, creada: "2026-12-25T10:00:00Z" };
        guardadas.push({ ...g, comparacion: structuredClone(comparacion()) });
        return g;
      },
      guardadas: async () => guardadas.map(({ id, nombre, creada }) => ({ id, nombre, creada })),
      abrir: async (_p, id) => structuredClone(guardadas.find((g) => g.id === id)!),
      comparar: async (_p, _o, _d, base) => {
        d.bases.push(base?.tipo);
        return base ? conResumen() : { ...comparacion(), noComparados: ["vistas", "indicesNoEscritos"] };
      },
      proponerModelo: async () => {
        if (falloModelo) throw new FalloDominio({ codigo: falloModelo });
        return {
          propuestaId: "prop-1",
          cambios: [{ id: "r1", objeto: "columna:public.pedidos.importe", aspecto: "tipo", antes: "  importe numeric(10,2)", despues: "  importe numeric(12,2)" }],
          manuales: [{ id: "r2", objeto: "clave:tabla:public.lineas", motivo: "clave-primaria" }],
        };
      },
      aplicarModelo: async () => {
        d.modelo.push("aplicar");
        return { operacionId: "op-1" };
      },
      descartarModelo: async () => {
        d.modelo.push("descartar");
      },
      deshacerModelo: async () => {
        d.modelo.push("deshacer");
      },
      compararVistas: async (_p, _doc, _a, _b, ruta) => {
        if (ruta) d.informes.push(ruta);
        return { ...COMPARACION, id: "cmp-v", diferencias: [], sinDiferencias: true, fueraDeVista: ["public.clientes"], sinConfirmar: ["public.pagos"] };
      },
      resolver: async (id, ids, resolucion) => {
        if (id !== TRES_BANDAS.id) return comparacion();
        TRES_BANDAS.conflictos = TRES_BANDAS.conflictos.map((c) => (ids.includes(c.id) ? { ...c, resolucion } : c));
        return conResumen();
      },
      correspondencias: async (x) => {
        const c = conjuntos.find((y) => y.id === x.conjuntoId);
        let aplicacion;
        if (x.accion === "enlazar" && x.origen && x.destino) {
          vinculos.set(x.origen, x.destino);
          d.enlaces.push({ origen: x.origen, destino: x.destino });
        } else if (x.accion === "pendiente") {
          for (const o of [...vinculos.keys()]) if (`ren-${COMPARACION.diferencias.find((y) => y.objeto === o)?.id}` === x.diferenciaId) vinculos.delete(o);
        } else if (x.accion === "guardar") {
          conjuntos.push({ id: `cj-${conjuntos.length + 1}`, nombre: x.nombre ?? "", ubicacion: x.ubicacion === "biblioteca" ? "biblioteca" : "proyecto", modo: "copia", version: 1, correspondencias: propuestas(), excepciones: [], cambios: [] });
        } else if (x.accion === "eliminar") {
          conjuntos = conjuntos.filter((y) => y !== c);
        } else if (x.accion === "excepcionar" && c) {
          c.excepciones = [{ origen: { nombre: x.origen ?? "", huella: "h" }, destino: { nombre: x.destino ?? "", huella: "h" }, confianza: 1, nivel: "alta", estado: "confirmada" }];
        } else if (x.accion === "aplicar" && c) {
          aplicacion = { simulada: Boolean(x.simular), aplicadas: [] as string[], conflictos: [] as { origen: string; actual: string; nuevo: string }[], pendientes: [] as string[] };
          for (const k of c.correspondencias) {
            const o = COMPARACION.diferencias.find((y) => nombre(y.objeto) === k.origen.nombre)?.objeto ?? "";
            const dst = COMPARACION.diferencias.find((y) => nombre(y.objeto) === k.destino.nombre)?.objeto ?? "";
            const actual = vinculos.get(o);
            if (actual && actual !== dst && !x.origenes?.includes(k.origen.nombre)) aplicacion.conflictos.push({ origen: k.origen.nombre, actual: nombre(actual), nuevo: k.destino.nombre });
            else {
              aplicacion.aplicadas.push(k.origen.nombre);
              if (!x.simular) vinculos.set(o, dst);
            }
          }
        }
        return structuredClone({ propuestas: propuestas(), conjuntos, ...(aplicacion ? { aplicacion } : {}) });
      },
      vincular: async (_p, id, modo) => {
        const c = conjuntos.find((y) => y.id === id)!;
        const n: Conjunto = { ...structuredClone(c), id: `cj-${conjuntos.length + 1}`, ubicacion: "proyecto", modo };
        conjuntos.push(n);
        return n;
      },
      publicar: async (_p, id) => {
        const c = conjuntos.find((y) => y.id === id)!;
        c.excepciones = [];
        return c;
      },
      exportar: async () => undefined,
      importar: async () => conjuntos[0]!,
    },
    migraciones: {
      preparar: async () => estado(),
      configurar: async (_p, _m, c: ConfigurarMig) => {
        if (c.recalculoManual !== undefined) {
          manual = c.recalculoManual;
          modoLocal = true;
          ofertaManual = false;
        }
        if (c.umbralSegundos !== undefined) {
          umbral = c.umbralSegundos;
          umbralLocal = true;
        }
        if (c.restablecerModo) {
          manual = false;
          modoLocal = false;
        }
        if (c.restablecerUmbral) {
          umbral = 10;
          umbralLocal = false;
        }
        c.excluir?.forEach((i) => excluidas.add(i));
        c.incluir?.forEach((i) => excluidas.delete(i));
        c.autorizar?.forEach((i) => autorizadas.add(i));
        c.revocar?.forEach((i) => autorizadas.delete(i));
        if (c.motor && c.motor !== motor) {
          motor = c.motor;
          motorCambiado = simulado;
        }
        return estado();
      },
      simular: async () => {
        simulado = true;
        motorCambiado = false;
        d.progreso("en-curso");
        queueMicrotask(() => escuchas.forEach((cb) => cb({ tareaId: "t1", migracionId: "mig-1", estado: "completada", progreso: 1 })));
        return "t1";
      },
      cancelarSimulacion: async () => undefined,
      obtener: async () => estado(),
      descartarSimulacion: async () => estado(),
      generar: async (_p, _m, ruta) => {
        d.generaciones.push(ruta);
        if (todoBloqueado) {
          return { id: "c1", escrito: false, archivos: [{ nombre: "informe.md", orden: 1, tipo: "informe", contenido: "" }, { nombre: "revision-manual.sql", orden: 2, tipo: "revision-manual", contenido: "" }], nadaGenerable: true, codigo: "MIG-NADA-GENERABLE" };
        }
        return { id: "c1", escrito: Boolean(ruta), ruta, archivos: [{ nombre: "001-migracion.sql", orden: 1, tipo: "principal", contenido: "CREATE TABLE nueva ();" }, { nombre: "informe.md", orden: 2, tipo: "informe", contenido: "" }], nadaGenerable: false };
      },
      alProgreso: (cb) => {
        escuchas.push(cb);
        return () => (escuchas = escuchas.filter((x) => x !== cb));
      },
    },
  };
  void excluidas; void autorizadas;
  excluidas = new Set(["op-baja"]);
  autorizadas = new Set();
  return d;
}
