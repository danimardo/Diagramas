// Dobles en memoria de los puertos de 015 (arnés aislado y pruebas de
// componente). Reproducen lo que decide Go: destructivas excluidas, simulación
// obligatoria con riesgo alto, simulación obsoleta al cambiar el destino.
import type { ComparacionCmp, ConfigurarMig, Migracion, OperacionMig, ProgresoSimulacion } from "../../shared/contratos-migraciones";
import type { PuertosMigraciones } from "../../shared/puertos-migraciones";

export interface Dobles {
  puertos: PuertosMigraciones;
  enlaces: { origen: string; destino: string }[];
  generaciones: string[];
  /** Con todo bloqueado, Generar devuelve solo informe y revisión. */
  bloquearTodo(): void;
}

const op = (id: string, tipo: string, objeto: string, p: Partial<OperacionMig> = {}): OperacionMig => ({
  id, tipo, objeto, riesgo: "bajo", reversibilidad: "reversible", destructiva: false, estado: "incluida", dependencias: [], autorizada: false, ...p,
});

export const COMPARACION: ComparacionCmp = {
  id: "cmp-1",
  alcance: "estructura",
  diferencias: [
    { id: "d1", tipo: "alta", elementoTipo: "tabla", objeto: "tabla:public.nueva", nombre: "nueva" },
    { id: "d2", tipo: "baja", elementoTipo: "tabla", objeto: "tabla:public.viejo", nombre: "viejo" },
    { id: "d3", tipo: "cambio", elementoTipo: "columna", objeto: "columna:public.t.x", nombre: "x", aspecto: "tipo", valorAntes: "integer", valorDespues: "bigint" },
  ],
  conflictos: [],
  soloOrigen: ["public.t.nombre"],
  soloDestino: ["public.t.name"],
  sinDiferencias: false,
};

export function crearDobles(): Dobles {
  let simulado = false;
  let excluidas = new Set<string>(["op-baja"]);
  let autorizadas = new Set<string>();
  let motor = "postgres";
  let todoBloqueado = false;
  let escuchas: ((p: ProgresoSimulacion) => void)[] = [];
  const d: Dobles = { puertos: undefined as unknown as PuertosMigraciones, enlaces: [], generaciones: [], bloquearTodo: () => (todoBloqueado = true) };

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
      instantaneaAnterior: false, pendientes: [],
    };
  };
  let motorCambiado = false;
  d.puertos = {
    comparacion: {
      comparar: async () => COMPARACION,
      resolver: async () => COMPARACION,
      enlazar: async (_p, _c, origen, destino) => void d.enlaces.push({ origen, destino }),
    },
    migraciones: {
      preparar: async () => estado(),
      configurar: async (_p, _m, c: ConfigurarMig) => {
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
        return { id: "c1", escrito: false, archivos: [{ nombre: "001-migracion.sql", orden: 1, tipo: "principal", contenido: "" }, { nombre: "informe.md", orden: 2, tipo: "informe", contenido: "" }], nadaGenerable: false };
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
