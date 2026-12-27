import type { TipoDocumento } from "../../shared/contratos-espacio";

/** Color de categoría de cada lenguaje en Inicio y en Nuevo documento (UI-DEC-044). */
export const COLOR_LENGUAJE: Record<TipoDocumento, string> = {
  dbml: "var(--cat-0)",
  mermaid: "var(--cat-1)",
  plantuml: "var(--cat-4)",
  diagrams: "var(--cat-6)",
  bpmn: "var(--cat-7)",
};
