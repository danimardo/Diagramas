// Barra de menú nativa (001 T053): etiquetas traducidas y conexión de cada
// entrada con la misma acción que su atajo.
import type { ClaveTexto, Traductor } from "../../shared/i18n/index.svelte";
import type { PuertosMenu } from "../../shared/puertos-menu";

/** Claves que Go exige, en el orden de internal/menu (menu.Claves). */
export const CLAVES_MENU = [
  "menu.archivo",
  "menu.archivo.nuevo",
  "menu.archivo.nuevoProyecto",
  "menu.archivo.abrir",
  "menu.archivo.anadirAProyecto",
  "menu.archivo.guardar",
  "menu.archivo.guardarComo",
  "menu.archivo.guardarProyecto",
  "menu.archivo.guardarVentana",
  "menu.archivo.guardarTodo",
  "menu.archivo.cerrar",
  "menu.archivo.cerrarTodo",
  "menu.archivo.salir",
  "menu.editar",
  "menu.editar.renombrar",
  "menu.ver",
  "menu.ver.inicio",
  "menu.ver.historial",
  "menu.ver.comparar",
  "menu.ayuda",
  "menu.ayuda.preferencias",
  "menu.ayuda.diagnostico",
  "menu.ayuda.acercaDe",
] as const satisfies readonly ClaveTexto[];

export function etiquetasMenu(t: Traductor["t"]): Record<string, string> {
  return Object.fromEntries(CLAVES_MENU.map((k) => [k, t(k)]));
}

export interface AccionesMenu {
  nuevo(): void;
  nuevoProyecto(): void;
  anadirAProyecto(): void;
  abrir(): void;
  guardar(): void;
  guardarComo(): void;
  guardarProyecto(): void;
  guardarVentana(): void;
  guardarTodo(): void;
  cerrar(): void;
  cerrarTodo(): void;
  inicio(): void;
  renombrar(): void;
  historial(): void;
  comparar(): void;
  preferencias(): void;
  diagnostico(): void;
  acercaDe(): void;
}

/** Lo que decide qué entradas condicionales del menú proceden (001 T054). */
export interface EstadoMenu {
  renombrar: boolean;
  historial: boolean;
  comparar: boolean;
  guardarComo: boolean;
  guardarProyecto: boolean;
  guardarVentana: boolean;
  anadirAProyecto: boolean;
  cerrar: boolean;
  cerrarTodo: boolean;
}

/** Acciones condicionales habilitadas, en un orden estable, tal como las pide Go. */
export function accionesHabilitadas(e: EstadoMenu): string[] {
  const procede = {
    renombrar: e.renombrar,
    historial: e.historial,
    comparar: e.comparar,
    "guardar-como": e.guardarComo,
    "guardar-proyecto": e.guardarProyecto,
    "guardar-ventana": e.guardarVentana,
    "anadir-a-proyecto": e.anadirAProyecto,
    cerrar: e.cerrar,
    "cerrar-todo": e.cerrarTodo,
  };
  return Object.entries(procede).flatMap(([a, si]) => (si ? [a] : []));
}

/** ¿Está la pulsación en un campo donde la tecla escribe o edita? F2 no se atiende allí. */
export function esCampoDeTexto(destino: EventTarget | null): boolean {
  if (!(destino instanceof Element)) return false;
  if (destino.closest("input, textarea, select") !== null) {
    const x = destino.closest("input");
    return x === null || !["checkbox", "radio", "button", "submit", "reset", "range", "file", "image", "color"].includes(x.type);
  }
  return destino.closest('[contenteditable]:not([contenteditable="false"])') !== null;
}

/** «salir» lo resuelve Go (cierra la ventana por su camino normal, RF-007). */
export function ejecutarAccionMenu(accion: string, a: AccionesMenu): void {
  switch (accion) {
    case "nuevo":
      return a.nuevo();
    case "nuevo-proyecto":
      return a.nuevoProyecto();
    case "anadir-a-proyecto":
      return a.anadirAProyecto();
    case "abrir":
      return a.abrir();
    case "guardar":
      return a.guardar();
    case "guardar-como":
      return a.guardarComo();
    case "guardar-proyecto":
      return a.guardarProyecto();
    case "guardar-ventana":
      return a.guardarVentana();
    case "guardar-todo":
      return a.guardarTodo();
    case "cerrar":
      return a.cerrar();
    case "cerrar-todo":
      return a.cerrarTodo();
    case "inicio":
      return a.inicio();
    case "renombrar":
      return a.renombrar();
    case "historial":
      return a.historial();
    case "comparar":
      return a.comparar();
    case "preferencias":
      return a.preferencias();
    case "diagnostico":
      return a.diagnostico();
    case "acerca-de":
      return a.acercaDe();
  }
}

export interface MenuConectado {
  /** Envía las etiquetas del idioma actual; un rechazo de Go no rompe la ventana. */
  sincronizar(): Promise<void>;
  /** Envía qué entradas condicionales proceden ahora; un rechazo de Go no rompe la ventana. */
  fijarHabilitadas(acciones: string[]): Promise<void>;
  liberar(): void;
}

export function conectarMenu(p: PuertosMenu, t: Traductor, alAccion: (accion: string) => void): MenuConectado {
  const liberar = p.alAccion(alAccion);
  return {
    async sincronizar() {
      try {
        await p.fijarEtiquetas(etiquetasMenu(t.t));
      } catch {
        // Sin menú nativo la ventana sigue funcionando con los atajos y la barra de actividades.
      }
    },
    async fijarHabilitadas(acciones) {
      try {
        await p.fijarHabilitadas(acciones);
      } catch {
        // Sin menú nativo, o con un estado rechazado, las entradas conservan el último estado.
      }
    },
    liberar,
  };
}
