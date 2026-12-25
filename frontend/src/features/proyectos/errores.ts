import type { ClaveTexto, Traductor } from "../../shared/i18n/index.svelte";
import { FalloDominio } from "../../shared/puertos";

const CONOCIDOS = ["PRY-CARPETA-NO-VACIA", "PRY-NOMBRE-NO-VALIDO", "PRY-RUTA-NO-VALIDA", "PRY-YA-ES-PROYECTO", "PRY-DUPLICADO", "PRY-CON-CAMBIOS", "DOC-SOLO-LECTURA"];

/** Motivo legible de un rechazo al crear o ampliar un proyecto. */
export function textoError(t: Traductor["t"], e: unknown): string {
  const codigo = e instanceof FalloDominio ? e.codigo : "APP-ERROR";
  return CONOCIDOS.includes(codigo) ? t(`proyecto.error.${codigo}` as ClaveTexto) : t("operacion.error", { codigo });
}
