// 003 · RF-101, R-006: compone el texto de un diagnóstico en el idioma
// activo a partir de su código y sus parámetros. El núcleo no envía texto.
import type { ClaveTexto, Traductor } from "../i18n/index.svelte";
import { es } from "../i18n/locales/es";

export type Gravedad = "error" | "advertencia" | "recomendacion" | "informacion";

export interface Diagnostico {
  codigo: string;
  gravedad: Gravedad;
  clase: "sintaxis" | "semantica";
  rango?: { desde: number; hasta: number };
  parametros?: Record<string, string>;
  documentoId: string;
}

/** Códigos de 003 (contracts/escena.md); cada lenguaje añade los suyos. */
export const CODIGOS_RENDER = [
  "REN-REVISION-DESCONOCIDA",
  "REN-LENGUAJE-NO-ADMITIDO",
  "REN-OPERACION-DESCONOCIDA",
  "REN-MOTOR-FALLO",
  "REN-TOPE-SUPERADO",
  "REN-CANCELADA",
  "REN-SOLICITUD-NO-VALIDA",
] as const;

export interface DiagnosticoCompuesto {
  codigo: string;
  gravedad: string;
  texto: string;
}

const tieneTexto = (clave: string): clave is ClaveTexto => clave in es;

/** Texto del diagnóstico; una marca sin parámetro se sustituye por «…». */
export function componerDiagnostico(traductor: Traductor, d: Diagnostico): DiagnosticoCompuesto {
  const t = traductor.t;
  const clave = `diag.${d.codigo}`;
  const marcas = { ...d.parametros };
  const plantilla = tieneTexto(clave) ? t(clave, marcas) : t("diag.desconocido", { codigo: d.codigo });
  return {
    codigo: d.codigo,
    gravedad: t(`diag.gravedad.${d.gravedad}`),
    texto: plantilla.replace(/\{\w+\}/g, "…"),
  };
}
