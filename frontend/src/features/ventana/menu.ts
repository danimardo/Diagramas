// Barra de menú nativa (001 T053): etiquetas traducidas y conexión de cada
// entrada con la misma acción que su atajo.
import type { ClaveTexto, Traductor } from "../../shared/i18n/index.svelte";
import type { PuertosMenu } from "../../shared/puertos-menu";

/** Claves que Go exige, en el orden de internal/menu (menu.Claves). */
export const CLAVES_MENU = [
  "menu.archivo",
  "menu.archivo.nuevo",
  "menu.archivo.abrir",
  "menu.archivo.guardar",
  "menu.archivo.salir",
  "menu.ayuda",
  "menu.ayuda.preferencias",
  "menu.ayuda.acercaDe",
] as const satisfies readonly ClaveTexto[];

export function etiquetasMenu(t: Traductor["t"]): Record<string, string> {
  return Object.fromEntries(CLAVES_MENU.map((k) => [k, t(k)]));
}

export interface AccionesMenu {
  nuevo(): void;
  abrir(): void;
  guardar(): void;
  preferencias(): void;
  acercaDe(): void;
}

/** «salir» lo resuelve Go (cierra la ventana por su camino normal, RF-007). */
export function ejecutarAccionMenu(accion: string, a: AccionesMenu): void {
  switch (accion) {
    case "nuevo":
      return a.nuevo();
    case "abrir":
      return a.abrir();
    case "guardar":
      return a.guardar();
    case "preferencias":
      return a.preferencias();
    case "acerca-de":
      return a.acercaDe();
  }
}

export interface MenuConectado {
  /** Envía las etiquetas del idioma actual; un rechazo de Go no rompe la ventana. */
  sincronizar(): Promise<void>;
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
    liberar,
  };
}
