// Campos de la identidad de una plantilla (011 RF-036), en el orden en que se
// muestran. El título es el del consolidado y no figura aquí.
import type { IdentidadPlantillaDTO } from "../../shared/contratos-intercambio";

export const CAMPOS_IDENTIDAD = [
  "logotipo",
  "colorPrimario",
  "colorAcento",
  "colorTexto",
  "colorFondo",
  "tipografiaTitulos",
  "tipografiaTexto",
  "encabezado",
  "pie",
  "descripcion",
  "autor",
] as const;
export type CampoIdentidad = (typeof CAMPOS_IDENTIDAD)[number];

export function valoresDe(id?: IdentidadPlantillaDTO): Record<CampoIdentidad, string> {
  return Object.fromEntries(CAMPOS_IDENTIDAD.map((c) => [c, id?.[c] ?? ""])) as Record<CampoIdentidad, string>;
}

/** Solo lo escrito; el título viaja con la identidad para guardarse en el perfil. */
export function identidadDe(valores: Record<CampoIdentidad, string>, titulo: string): IdentidadPlantillaDTO | undefined {
  const escritos = [...CAMPOS_IDENTIDAD.map((c) => [c, valores[c].trim()] as const), ["titulo", titulo.trim()] as const].filter(([, v]) => v !== "");
  return escritos.length ? (Object.fromEntries(escritos) as IdentidadPlantillaDTO) : undefined;
}
