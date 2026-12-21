// Ajustes que muestra Preferencias (UI-SCR-004, UI-DEC-004). Cada funcionalidad
// añadirá aquí los suyos con su categoría; una categoría sin ajustes no se muestra.
import { ADMITIDOS, IDIOMAS, type ClavePreferencia } from "../../shared/contratos";
import type { ClaveTexto } from "../../shared/i18n/index.svelte";

export type Categoria = "general" | "apariencia" | "guardado" | "editor";

export interface Ajuste {
  clave: ClavePreferencia;
  categoria: Categoria;
  etiqueta: ClaveTexto;
  ayuda: ClaveTexto;
  control: "selector" | "opciones" | "interruptor";
  opciones: ReadonlyArray<{ valor: string; texto: ClaveTexto }>;
}

export const CATEGORIAS: ReadonlyArray<{ id: Categoria; texto: ClaveTexto }> = [
  { id: "general", texto: "pref.cat.general" },
  { id: "apariencia", texto: "pref.cat.apariencia" },
  { id: "guardado", texto: "pref.cat.guardado" },
  { id: "editor", texto: "pref.cat.editor" },
];

export const AJUSTES: readonly Ajuste[] = [
  {
    clave: "idioma",
    categoria: "general",
    etiqueta: "pref.idioma",
    ayuda: "pref.idioma.ayuda",
    control: "selector",
    opciones: [
      { valor: "sistema", texto: "pref.idioma.sistema" },
      ...IDIOMAS.map((i) => ({ valor: i, texto: `idioma.${i}` as ClaveTexto })),
    ],
  },
  {
    clave: "apariencia",
    categoria: "apariencia",
    etiqueta: "pref.apariencia",
    ayuda: "pref.apariencia.ayuda",
    control: "opciones",
    opciones: ADMITIDOS.apariencia.map((v) => ({ valor: v, texto: `pref.apariencia.${v}` as ClaveTexto })),
  },
  {
    clave: "efectos",
    categoria: "apariencia",
    etiqueta: "pref.efectos",
    ayuda: "pref.efectos.ayuda",
    control: "opciones",
    opciones: ADMITIDOS.efectos.map((v) => ({ valor: v, texto: `pref.efectos.${v}` as ClaveTexto })),
  },
  // 002 (RF-002, RF-004): el interruptor guarda `activado` o `desactivado`.
  {
    clave: "autoguardado",
    categoria: "guardado",
    etiqueta: "pref.autoguardado",
    ayuda: "pref.autoguardado.ayuda",
    control: "interruptor",
    opciones: ADMITIDOS.autoguardado.map((v) => ({ valor: v, texto: `pref.autoguardado.${v}` as ClaveTexto })),
  },
  {
    clave: "intervaloGuardado",
    categoria: "guardado",
    etiqueta: "pref.intervaloGuardado",
    ayuda: "pref.intervaloGuardado.ayuda",
    control: "selector",
    opciones: ADMITIDOS.intervaloGuardado.map((v) => ({ valor: v, texto: `pref.intervaloGuardado.${v}` as ClaveTexto })),
  },
];

const normalizar = (s: string) =>
  s
    .normalize("NFD")
    .replace(/\p{Diacritic}/gu, "")
    .toLocaleLowerCase();

/** Ajustes cuyo nombre, ayuda u opciones contienen el texto, en el idioma activo. */
export function buscar(texto: string, t: (c: ClaveTexto) => string): Ajuste[] {
  const q = normalizar(texto.trim());
  if (!q) return [];
  return AJUSTES.filter((a) =>
    [a.etiqueta, a.ayuda, ...a.opciones.map((o) => o.texto)].some((c) => normalizar(t(c)).includes(q)),
  );
}
