// Dobles en memoria de los puertos de 013 (pruebas de componente y arnés
// aislado). Los fallos se programan por conexión para simular las clases de
// RF-123 sin servidor. Nunca guardan credenciales: solo anotan que llegaron.
import type { Autorizacion, AvisoEvento, Categoria, Conexion, EstadoEvento, Lectura } from "../../shared/contratos-conexiones";
import { FalloDominio } from "../../shared/puertos";
import type { PuertosConexiones } from "../../shared/puertos-conexiones";

export const CATEGORIAS: Categoria[] = [
  { id: "desarrollo", nombre: "Desarrollo", etiqueta: "DES", icono: "codigo", clase: "no-produccion" },
  { id: "pruebas", nombre: "Pruebas", etiqueta: "PRU", icono: "matraz", clase: "no-produccion" },
  { id: "preproduccion", nombre: "Preproducción", etiqueta: "PRE", icono: "reloj", clase: "no-produccion" },
  { id: "produccion", nombre: "Producción", etiqueta: "PRO", icono: "alerta", avisoAlConectar: true, clase: "produccion" },
];

export interface DoblesConexiones {
  puertos: PuertosConexiones;
  conexiones: Conexion[];
  /** Fallo que devolverá `probar` por conexión (código de la frontera y parámetros). */
  fallos: Record<string, { codigo: string; parametros?: Record<string, string> }>;
  guardados: Conexion[];
  categorias: Categoria[];
  /** Lo que devolverá `estados`. */
  estados: EstadoEvento[];
  probadas: string[];
  comprobadas: string[];
  /** Conexiones en las que se confirmó reutilizar las credenciales rechazadas. */
  reutilizadas: string[];
  credenciales: { id: string; guardar: boolean; longitud: number }[];
  autorizaciones: Record<string, Autorizacion>;
  /** Hace que el almacén de Windows rechace guardar. */
  almacenNoDisponible: boolean;
  emitirAviso(e: AvisoEvento): void;
  emitirEstado(e: EstadoEvento): void;
}

export function crearDoblesConexiones(): DoblesConexiones {
  const escuchasEstado: ((e: EstadoEvento) => void)[] = [];
  const escuchasAviso: ((e: AvisoEvento) => void)[] = [];
  let n = 0;
  const d: DoblesConexiones = {
    conexiones: [],
    fallos: {},
    guardados: [],
    reutilizadas: [],
    categorias: structuredClone(CATEGORIAS),
    estados: [],
    probadas: [],
    comprobadas: [],
    credenciales: [],
    autorizaciones: {},
    almacenNoDisponible: false,
    puertos: undefined as unknown as PuertosConexiones,
    emitirAviso: (e) => escuchasAviso.forEach((cb) => cb(e)),
    emitirEstado: (e) => escuchasEstado.forEach((cb) => cb(e)),
  };
  const sinAutorizar = (proyectoId: string, id: string): Autorizacion => ({ proyectoId, conexionId: id, horarios: [], zona: "", aceptadaEn: "", vigente: false, motivo: "sin-autorizacion", proximas: [] });
  d.puertos = {
    listar: async () => structuredClone(d.conexiones),
    guardar: async (x) => {
      const id = x.id ?? `c${++n}`;
      const previa = d.conexiones.find((c) => c.id === id);
      const guardada: Conexion = { ...x, id };
      d.conexiones = [...d.conexiones.filter((c) => c.id !== id), guardada];
      d.guardados.push(guardada);
      const invalidadas: string[] = [];
      const au = d.autorizaciones[id];
      if (previa && au?.vigente && JSON.stringify(previa.parametros) !== JSON.stringify(x.parametros)) {
        d.autorizaciones[id] = { ...au, vigente: false, motivo: "huella-cambiada" };
        invalidadas.push(x.proyectoId ?? "p1");
      }
      return { conexion: guardada, autorizacionInvalidada: invalidadas };
    },
    borrar: async (id) => {
      d.conexiones = d.conexiones.filter((c) => c.id !== id);
    },
    categorias: async () => structuredClone(d.categorias),
    guardarCategoria: async (x) => {
      const c = x.id ? { ...x } : { ...x, id: `cat-${d.categorias.length + 1}` };
      d.categorias = x.id ? d.categorias.map((y) => (y.id === x.id ? c : y)) : [...d.categorias, c];
      return c;
    },
    borrarCategoria: async (id) => {
      d.categorias = d.categorias.filter((c) => c.id !== id);
    },
    estados: async () => structuredClone(d.estados),
    comprobarAhora: async (_proyectoId, id) => {
      d.comprobadas.push(id);
      const f = d.fallos[id];
      if (f) throw new FalloDominio({ codigo: f.codigo, ...(f.parametros ? { parametros: f.parametros } : {}) });
      return { comparada: true, nuevos: 2, resueltos: 0, parcial: false };
    },
    probarReutilizando: async (id) => {
      d.reutilizadas.push(id);
      delete d.fallos[id];
      return { motor: "postgres", version: "18.1", admitida: true };
    },
    probar: async (id) => {
      d.probadas.push(id);
      const f = d.fallos[id];
      if (f) throw new FalloDominio({ codigo: f.codigo, ...(f.parametros ? { parametros: f.parametros } : {}) });
      return { motor: "postgres", version: "18.1", admitida: true };
    },
    credenciales: async (id, secreto, guardar) => {
      d.credenciales.push({ id, guardar, longitud: secreto.length });
      if (guardar && d.almacenNoDisponible) throw new FalloDominio({ codigo: "CRED-ALMACEN-NO-DISPONIBLE" });
    },
    olvidar: async () => {},
    autorizacion: async (proyectoId, id) => d.autorizaciones[id] ?? sinAutorizar(proyectoId, id),
    autorizar: async (proyectoId, id, horarios, zona) => {
      d.autorizaciones[id] = { proyectoId, conexionId: id, horarios, zona, aceptadaEn: "2026-12-21T09:00:00Z", vigente: true, proximas: [] };
      return d.autorizaciones[id];
    },
    suspender: async (proyectoId, id, hasta) => {
      const au = d.autorizaciones[id];
      if (!au) return sinAutorizar(proyectoId, id);
      const activa = Date.parse(hasta) > Date.now();
      const nueva: Autorizacion = { ...au, suspendidaHasta: hasta, vigente: !activa };
      if (activa) nueva.motivo = "suspendida";
      else delete nueva.motivo;
      d.autorizaciones[id] = nueva;
      return nueva;
    },
    actividad: async (id): Promise<Lectura[]> => [
      { id: "l1", conexionId: id, proyectos: ["p1"], origen: "manual", inicio: "2026-12-21T09:00:00Z", fin: "2026-12-21T09:00:01Z", resultado: "exito", partesNoLeidas: [] },
    ],
    alEstado: (cb) => {
      escuchasEstado.push(cb);
      return () => escuchasEstado.splice(escuchasEstado.indexOf(cb), 1);
    },
    alAviso: (cb) => {
      escuchasAviso.push(cb);
      return () => escuchasAviso.splice(escuchasAviso.indexOf(cb), 1);
    },
  };
  return d;
}

export function conexion(parcial: Partial<Conexion> = {}): Conexion {
  return { id: "c0", nombre: "Ventas", ambito: "global", motor: "postgres", parametros: { servidor: "db.local", base: "ventas", usuario: "lector", autenticacion: "contrasena" }, categoriaId: "desarrollo", etiquetas: [], ...parcial };
}
