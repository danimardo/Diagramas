// Dobles en memoria de los puertos de 014 (pruebas de componente y arnés aislado).
import type { Aplicacion, Arbol, Aviso, Comparacion, Contadores, Exclusion, ModoDescarte, ProgramacionEstado, Propuesta, Recordatorio, Regla } from "../../shared/contratos-ingenieria";
import type { PuertosIngenieria } from "../../shared/puertos-ingenieria";

export const ARBOL: Arbol = {
  motor: "postgres",
  noLeidas: ["esquema:auditoria"],
  esquemas: [
    { esquema: "ventas", estado: "legible", categorias: [{ categoria: "tabla", estado: "legible", objetos: [{ id: "tabla:ventas.clientes", nombre: "clientes" }, { id: "tabla:ventas.pedidos", nombre: "pedidos" }] }] },
    { esquema: "auditoria", estado: "sin-permiso", categorias: [] },
  ],
};

export interface Dobles {
  puertos: PuertosIngenieria;
  perfiles: unknown[];
  confirmaciones: { propuestaId: string; conservar: boolean }[];
  aplicaciones: { simular: boolean; seleccion: string[]; renombrados: string[]; bajasConfirmadas: string[] }[];
  programaciones: unknown[];
  comparacion: Comparacion;
  /** Definiciones que conserva la importación del documento. */
  definiciones: number;
  retiradas: string[];
  recordatorios: Recordatorio[];
  avisos: Aviso[];
  reglas: Regla[];
  exclusiones: Exclusion[];
  descartes: { id: string; modo: ModoDescarte; hasta?: string | undefined; motivo?: string | undefined }[];
  /** Simula que la diferencia cambió: el aviso descartado «mientras no cambie» vuelve. */
  reaparecer(id: string): void;
}

export function crearDobles(): Dobles {
  const d: Dobles = {
    perfiles: [],
    confirmaciones: [],
    aplicaciones: [],
    programaciones: [],
    descartes: [],
    definiciones: 0,
    retiradas: [],
    recordatorios: [],
    comparacion: { diferencias: [], noLeidas: [], pendientes: [] },
    avisos: [],
    reglas: [],
    exclusiones: [],
    puertos: undefined as unknown as PuertosIngenieria,
    reaparecer: (id) => {
      d.exclusiones = d.exclusiones.filter((e) => e.modo !== "identica");
      d.avisos = d.avisos.map((a) => (a.id === id ? { ...a, estado: "pendiente", resolucion: undefined } : a));
      escuchas.forEach((cb) => cb({ proyectos: {} }));
    },
  };
  const escuchas: ((c: Contadores) => void)[] = [];
  const prog: ProgramacionEstado = { pausada: false, detenidaPorZona: false, proximas: [] };
  d.puertos = {
    inversa: {
      explorar: async () => ARBOL,
      proponer: async (_p, _c, perfil): Promise<Propuesta> => {
        d.perfiles.push(perfil);
        const profundidad = perfil.profundidad ?? 0;
        return { propuestaId: "prop-" + d.perfiles.length, objetos: ["tabla:ventas.clientes", "tabla:ventas.pedidos"], dependencias: profundidad > 0 ? Array.from({ length: profundidad }, (_, i) => "tabla:ventas.dep" + i) : [], excluidos: [], noLeidas: ["esquema:auditoria"], recuento: { tabla: 2 } };
      },
      confirmar: async (propuestaId, conservar) => {
        d.confirmaciones.push({ propuestaId, conservar });
        return { documento: { id: "doc-1", nombre: "Sin título 1" }, vistas: [] };
      },
      comparar: async () => d.comparacion,
      vistasBase: async () => [],
      linaje: async () => ({ nodos: [], aristas: [] }),
      definiciones: async () => ({ conservadas: d.definiciones > 0, cantidad: d.definiciones }),
      retirarDefiniciones: async (documentoId) => {
        d.retiradas.push(documentoId);
        d.definiciones = 0;
        return { conservadas: false, cantidad: 0 };
      },
      aplicar: async (a): Promise<Aplicacion> => {
        d.aplicaciones.push({ simular: a.simular, seleccion: a.seleccion, renombrados: a.renombrados, bajasConfirmadas: a.bajasConfirmadas });
        return { revision: 2, puntoPrevioId: a.simular ? undefined : "punto-1", afectadas: a.renombrados.length ? ["tabla:ventas.fac_detalle"] : [] };
      },
      programar: async (_p, _c, p) => {
        d.programaciones.push(p);
        return { ...prog, proximas: Array.from({ length: 3 }, (_, i) => ({ instante: "2026-12-21T10:0" + i + ":00Z", local: `2026-12-21 1${i}:00`, zonaLocal: "Europe/Madrid", zonaConexion: p.zona ?? "" })) };
      },
      pausar: async () => ({ ...prog, pausada: true }),
      reanudar: async () => ({ ...prog }),
      alComprobar: () => () => {},
    },
    avisos: {
      listar: async (f) => d.avisos.filter((a) => (f.estado === "resuelto" ? a.estado === "resuelto" : a.estado === "pendiente")),
      resolver: async () => {},
      descartar: async (id, modo, hasta, motivo) => {
        d.descartes.push({ id, modo, hasta, motivo });
        const a = d.avisos.find((x) => x.id === id);
        if (a) d.exclusiones = [...d.exclusiones, { id: "ex-" + id, proyectoId: a.proyectoId, conexionId: a.conexionId, modo, objeto: a.objeto, tipoCambio: a.tipo, creada: "2026-12-21T09:00:00Z", ...(motivo ? { motivo } : {}), ...(hasta ? { hasta } : {}) }];
        d.avisos = d.avisos.map((x) => (x.id === id ? { ...x, estado: "resuelto", resolucion: "descartado" } : x));
      },
      reglas: async () => d.reglas,
      guardarRegla: async (r) => {
        d.reglas = [...d.reglas.filter((x) => x.id !== r.id), { ...r, id: r.id ?? "r" + (d.reglas.length + 1) }];
      },
      borrarRegla: async (_p, id) => {
        d.reglas = d.reglas.filter((r) => r.id !== id);
      },
      exclusiones: async () => d.exclusiones,
      borrarExclusion: async (_p, id) => {
        d.exclusiones = d.exclusiones.filter((e) => e.id !== id);
      },
      recordatorios: async () => (["alta", "media", "baja", "informativa"] as const).map((importancia) => d.recordatorios.find((r) => r.importancia === importancia) ?? { importancia, horas: 0 }),
      configurarRecordatorio: async (r) => {
        d.recordatorios = [...d.recordatorios.filter((x) => x.importancia !== r.importancia), r];
      },
      alAbrirComparacion: () => () => {},
      alCambiar: (cb) => {
        escuchas.push(cb);
        return () => escuchas.splice(escuchas.indexOf(cb), 1);
      },
    },
  };
  return d;
}

export function aviso(parcial: Partial<Aviso> = {}): Aviso {
  return {
    id: "a1", proyectoId: "p1", conexionId: "c1", objeto: "columna:ventas.pedidos.importe", elementoTipo: "columna", tipo: "baja", importancia: "alta", reglas: [],
    predeterminada: true, dependientes: 2, dependenciasDesconocidas: false, primera: "2026-12-21T09:00:00Z", ultima: "2026-12-21T09:30:00Z", repeticiones: 2, estado: "pendiente", ...parcial,
  };
}
