// i18n de la interfaz (RF-069): es, en, pt y fr. Cambiar de idioma no recarga
// la ventana ni toca el contenido de los documentos.
import { getContext, setContext } from "svelte";
import { IDIOMAS, type Idioma } from "../contratos";
import { en } from "./locales/en";
import { es, type ClaveTexto } from "./locales/es";
import { fr } from "./locales/fr";
import { pt } from "./locales/pt";

export type { ClaveTexto };

export const CATALOGOS: Record<Idioma, Record<ClaveTexto, string>> = { es, en, pt, fr };

function esIdioma(v: string): v is Idioma {
  return (IDIOMAS as readonly string[]).includes(v);
}

/** Idioma efectivo: la preferencia o, con «sistema», el de Windows si está admitido; si no, español. */
export function resolverIdioma(preferencia: string, idiomaSistema: string): Idioma {
  if (esIdioma(preferencia)) return preferencia;
  return esIdioma(idiomaSistema) ? idiomaSistema : "es";
}

export interface Traductor {
  readonly idioma: Idioma;
  fijar(idioma: Idioma): void;
  t(clave: ClaveTexto, marcas?: Record<string, string | number>): string;
  error(codigo: string): string;
}

export function crearTraductor(inicial: Idioma): Traductor {
  let idioma = $state<Idioma>(inicial);
  const t = (clave: ClaveTexto, marcas?: Record<string, string | number>) =>
    CATALOGOS[idioma][clave].replace(/\{(\w+)\}/g, (todo, nombre: string) =>
      marcas && nombre in marcas ? String(marcas[nombre]) : todo,
    );
  return {
    get idioma() {
      return idioma;
    },
    fijar(nuevo) {
      idioma = nuevo;
    },
    t,
    error(codigo) {
      const clave = `error.${codigo}`;
      return clave in es ? t(clave as ClaveTexto) : t("error.APP-ERROR-DESCONOCIDO");
    },
  };
}

const CLAVE = Symbol("i18n");

export function fijarTraductor(t: Traductor): void {
  setContext(CLAVE, t);
}

export function usarTraductor(): Traductor {
  const t = getContext<Traductor | undefined>(CLAVE);
  if (!t) throw new Error("Traductor sin fijar");
  return t;
}
