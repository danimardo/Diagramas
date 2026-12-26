// Marca de estado de una pestaña o del explorador (UI-EST-008, UI-EST-010,
// UI-EST-011). Prioridad: conflicto > fallo al guardar > guardando > cambios
// > solo lectura.
import type { ClaveTexto } from "../../shared/i18n/index.svelte";
import type { NombreIcono } from "../../design-system";
import type { DocumentoAbierto } from "../proyectos/espacio.svelte";

export interface Marca {
  icono: NombreIcono | null;
  texto: ClaveTexto | null;
  /** Punto de cambios sin guardar. */
  punto: boolean;
}

export function marcaDe(d: DocumentoAbierto): Marca {
  if (d.estado === "en-conflicto") return { icono: "triangle-alert", texto: "pestana.conflicto", punto: true };
  if (d.estado === "fallo-al-guardar" || d.error) return { icono: "circle-alert", texto: "pestana.modificado", punto: true };
  if (d.estado === "guardando") return { icono: "loader-circle", texto: "pestana.guardando", punto: false };
  // El candado de la versión mínima se ve aunque queden cambios (RF-130).
  if (d.estado === "modificado") return { icono: d.motivo === "politica" ? "lock" : null, texto: "pestana.modificado", punto: true };
  if (d.soloLectura) return { icono: "lock", texto: "pestana.soloLectura", punto: false };
  return { icono: null, texto: null, punto: false };
}
