// Texto de la razón por la que algo falla: el del catálogo de errores si el
// código lo tiene y, si no (por ejemplo un diagnóstico de un motor), el propio
// código estable.
import { CATALOGOS, type Traductor } from "../../shared/i18n/index.svelte";

export function razon(i18n: Traductor, codigo: string): string {
  return `error.${codigo}` in CATALOGOS.es ? i18n.error(codigo) : codigo;
}
