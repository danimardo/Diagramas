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

/** Sintaxis a las que se puede convertir un documento según su tipo de 002 (RF-108); vacío si no es de secuencias. */
export function destinosConversionDeTipo(tipo: string | undefined): string[] {
  switch (tipo) {
    case "plantuml":
      return ["mermaid", "diagrams"];
    case "mermaid":
      return ["plantuml", "diagrams"];
    case "diagrams":
      return ["mermaid", "plantuml"];
    default:
      return [];
  }
}
