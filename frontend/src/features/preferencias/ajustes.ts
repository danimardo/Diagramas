// Ajustes que muestra Preferencias (UI-SCR-004, UI-DEC-004). Cada funcionalidad
// añadirá aquí los suyos con su categoría; una categoría sin ajustes no se muestra.
import { ADMITIDOS, IDIOMAS, type ClavePreferencia } from "../../shared/contratos";
import type { ClaveTexto } from "../../shared/i18n/index.svelte";

export type Categoria = "general" | "apariencia" | "guardado" | "editor" | "rendimiento" | "notificaciones" | "almacenamiento";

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
  { id: "rendimiento", texto: "pref.cat.rendimiento" },
  { id: "notificaciones", texto: "pref.cat.notificaciones" },
  { id: "almacenamiento", texto: "pref.cat.almacenamiento" },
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
  // RF-006: restaurar la sesión anterior o empezar en Bienvenida.
  {
    clave: "inicio",
    categoria: "general",
    etiqueta: "pref.inicio",
    ayuda: "pref.inicio.ayuda",
    control: "opciones",
    opciones: ADMITIDOS.inicio.map((v) => ({ valor: v, texto: `pref.inicio.${v}` as ClaveTexto })),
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
  // RF-007: cierre de la ventana con cambios.
  {
    clave: "cierre",
    categoria: "guardado",
    etiqueta: "pref.cierre",
    ayuda: "pref.cierre.ayuda",
    control: "opciones",
    opciones: ADMITIDOS.cierre.map((v) => ({ valor: v, texto: `pref.cierre.${v}` as ClaveTexto })),
  },
  // RF-045a: dónde vive el complemento visual de los documentos sin proyecto.
  {
    clave: "complementoVisual",
    categoria: "guardado",
    etiqueta: "pref.complementoVisual",
    ayuda: "pref.complementoVisual.ayuda",
    control: "opciones",
    opciones: ADMITIDOS.complementoVisual.map((v) => ({ valor: v, texto: `pref.complementoVisual.${v}` as ClaveTexto })),
  },
  // 015 (RF-018a, RF-063o a RF-063q): ajuste general de recálculo; el proyecto
  // puede tener una excepción local que prevalece y se restablece desde la migración.
  {
    clave: "recalculoModo",
    categoria: "rendimiento",
    etiqueta: "pref.recalculoModo",
    ayuda: "pref.recalculoModo.ayuda",
    control: "opciones",
    opciones: ADMITIDOS.recalculoModo.map((v) => ({ valor: v, texto: `pref.recalculoModo.${v}` as ClaveTexto })),
  },
  {
    clave: "recalculoUmbral",
    categoria: "rendimiento",
    etiqueta: "pref.recalculoUmbral",
    ayuda: "pref.recalculoUmbral.ayuda",
    control: "selector",
    opciones: ADMITIDOS.recalculoUmbral.map((v) => ({ valor: v, texto: `pref.recalculoUmbral.${v}` as ClaveTexto })),
  },
  // 014 (RF-059e): notificaciones del sistema por importancia del aviso.
  ...(["notificarAlta", "notificarMedia", "notificarBaja", "notificarInformativa"] as const).map(
    (clave): Ajuste => ({
      clave,
      categoria: "notificaciones",
      etiqueta: `pref.${clave}`,
      ayuda: `pref.${clave}.ayuda`,
      control: "interruptor",
      opciones: ADMITIDOS[clave].map((v) => ({ valor: v, texto: `pref.${clave}.${v}` as ClaveTexto })),
    }),
  ),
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
