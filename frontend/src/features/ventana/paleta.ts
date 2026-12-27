// Órdenes de la paleta (002 T048): las entradas de la barra de menú, en su
// orden y con su atajo. Un test de Go (internal/menu) comprueba que coinciden
// con menu.Estructura().
import type { ClaveTexto } from "../../shared/i18n/index.svelte";

export interface Orden {
  accion: string;
  clave: ClaveTexto;
  atajo: string;
}

export const ORDENES: readonly Orden[] = [
  { accion: "nuevo", clave: "menu.archivo.nuevo", atajo: "Ctrl+N" },
  { accion: "nuevo-proyecto", clave: "menu.archivo.nuevoProyecto", atajo: "" },
  { accion: "abrir", clave: "menu.archivo.abrir", atajo: "" },
  { accion: "anadir-a-proyecto", clave: "menu.archivo.anadirAProyecto", atajo: "" },
  { accion: "guardar", clave: "menu.archivo.guardar", atajo: "Ctrl+S" },
  { accion: "guardar-como", clave: "menu.archivo.guardarComo", atajo: "" },
  { accion: "guardar-proyecto", clave: "menu.archivo.guardarProyecto", atajo: "" },
  { accion: "guardar-ventana", clave: "menu.archivo.guardarVentana", atajo: "" },
  { accion: "guardar-todo", clave: "menu.archivo.guardarTodo", atajo: "Ctrl+Shift+S" },
  { accion: "cerrar", clave: "menu.archivo.cerrar", atajo: "Ctrl+W" },
  { accion: "cerrar-todo", clave: "menu.archivo.cerrarTodo", atajo: "" },
  { accion: "salir", clave: "menu.archivo.salir", atajo: "" },
  { accion: "renombrar", clave: "menu.editar.renombrar", atajo: "F2" },
  { accion: "inicio", clave: "menu.ver.inicio", atajo: "" },
  { accion: "historial", clave: "menu.ver.historial", atajo: "" },
  { accion: "comparar", clave: "menu.ver.comparar", atajo: "" },
  { accion: "preferencias", clave: "menu.ayuda.preferencias", atajo: "Ctrl+," },
  { accion: "diagnostico", clave: "menu.ayuda.diagnostico", atajo: "" },
  { accion: "acerca-de", clave: "menu.ayuda.acercaDe", atajo: "" },
];

/** Para comparar textos sin distinguir acentos ni mayúsculas. */
export const plano = (s: string) => s.normalize("NFD").replace(/\p{Diacritic}/gu, "").toLocaleLowerCase();

const CLAVE_RECIENTES = "ds.paleta.recientes";
const MAXIMO_RECIENTES = 5;

export function recientes(): string[] {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(CLAVE_RECIENTES) ?? "[]");
    return Array.isArray(v) ? v.filter((x): x is string => typeof x === "string").slice(0, MAXIMO_RECIENTES) : [];
  } catch {
    return [];
  }
}

export function recordarOrden(accion: string): void {
  try {
    localStorage.setItem(CLAVE_RECIENTES, JSON.stringify([accion, ...recientes().filter((x) => x !== accion)].slice(0, MAXIMO_RECIENTES)));
  } catch {
    // Sin almacenamiento la paleta no recuerda.
  }
}

/** Todas las palabras buscadas deben estar en el nombre; las recientes van arriba. */
export function filtrarOrdenes(ordenes: readonly Orden[], busqueda: string, usadas: readonly string[], nombre: (o: Orden) => string): Orden[] {
  const palabras = plano(busqueda).split(/\s+/).filter(Boolean);
  const puesto = (o: Orden) => {
    const i = usadas.indexOf(o.accion);
    return i < 0 ? usadas.length : i;
  };
  return ordenes.filter((o) => palabras.every((p) => plano(nombre(o)).includes(p))).sort((a, b) => puesto(a) - puesto(b));
}
