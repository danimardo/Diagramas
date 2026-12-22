// 004 · Texto de una corrección para el menú y para la vista previa (UI-DEC-008).
// El núcleo solo envía diferencias; el texto lo compone la interfaz en el idioma activo.
import type { Text } from "@codemirror/state";
import type { Correccion, Diferencia } from "../../shared/contratos-editor";
import type { ClaveTexto } from "../../shared/i18n/index.svelte";

type Traducir = (clave: ClaveTexto, marcas?: Record<string, string | number>) => string;

const MAX = 24;
const recortar = (s: string) => {
  const v = s.replace(/\n/g, "↵");
  return v.length > MAX ? `${v.slice(0, MAX - 1)}…` : v;
};

export function resumenDiferencia(d: Diferencia, t: Traducir): string {
  if (d.antes === "") return t("correccion.insertar", { texto: recortar(d.despues) });
  if (d.despues === "") return t("correccion.eliminar", { texto: recortar(d.antes) });
  return t("correccion.reemplazar", { antes: recortar(d.antes), despues: recortar(d.despues) });
}

/** Resumen de una corrección: su primer cambio y, si tiene más, cuántos faltan. */
export function resumenCorreccion(c: Correccion, t: Traducir): string {
  const primero = c.diferencias[0];
  if (!primero) return c.id;
  const base = resumenDiferencia(primero, t);
  return c.diferencias.length > 1 ? `${base} (+${c.diferencias.length - 1})` : base;
}

/** Línea (desde 1) de una posición de la revisión base, acotada al documento. */
export function lineaDe(doc: Text, pos: number): number {
  return doc.lineAt(Math.max(0, Math.min(pos, doc.length))).number;
}
