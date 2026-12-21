// 007 · Textos de la conversión: efectos SEQ-CNV-* y errores de dominio.
import { es } from "../../shared/i18n/locales/es";
import type { ClaveTexto, Traductor } from "../../shared/i18n/index.svelte";

export function textoEfecto(t: Traductor["t"], efecto: string): string {
  const clave = `conversion.efecto.${efecto}`;
  return clave in es ? t(clave as ClaveTexto) : efecto;
}

export function textoErrorConversion(t: Traductor["t"], codigo: string): string {
  const clave = `conversion.error.${codigo}`;
  return clave in es ? t(clave as ClaveTexto) : t("conversion.error.otro", { codigo });
}
