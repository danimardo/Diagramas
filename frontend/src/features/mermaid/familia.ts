// 009 · Familia de un documento Mermaid (RF-114): se deduce de la matriz de
// capacidades de edición, que ya lleva la familia detectada por Go, y de los
// diagnósticos de familia excluida o desconocida. La interfaz no detecta nada.
import type { DiagnosticoDTO } from "../../shared/contratos-escena";
import type { CapacidadDTO } from "../../shared/contratos-mermaid";

/** Inventario de D-009-1 (`internal/languages/mermaid/familia.go`): 33 admitidas o delegadas y 1 excluida. */
export const FAMILIAS = [
  "flowchart", "sequence", "class", "state", "er", "gantt", "journey", "gitGraph", "pie", "mindmap", "timeline", "sankey",
  "quadrantChart", "xychart", "radar", "treemap", "requirement", "c4", "block", "packet", "kanban", "architecture", "venn",
  "ishikawa", "wardley", "cynefin", "treeView", "eventmodeling", "usecase", "railroad", "agentflow", "json", "info", "zenuml",
] as const;

export type FamiliaDocumento = { tipo: "admitida"; id: string } | { tipo: "excluida"; id: string } | { tipo: "desconocida" };

export function familiaDe(capacidades: readonly CapacidadDTO[], diagnosticos: readonly DiagnosticoDTO[]): FamiliaDocumento | null {
  const id = capacidades.find((c) => c.familia)?.familia;
  if (id) return { tipo: "admitida", id };
  const excluida = diagnosticos.find((d) => d.codigo === "MMD-FAMILIA-NO-ADMITIDA");
  if (excluida) return { tipo: "excluida", id: excluida.parametros?.["familia"] ?? "" };
  if (diagnosticos.some((d) => d.codigo === "MMD-FAMILIA-DESCONOCIDA")) return { tipo: "desconocida" };
  return null;
}

/** Qué operaciones de edición gráfica admite la familia y cuáles no (RF-116). */
export function resumenCapacidades(capacidades: readonly CapacidadDTO[]): { admitidas: string[]; noAdmitidas: string[] } {
  const admitidas: string[] = [];
  const noAdmitidas: string[] = [];
  for (const c of capacidades) (c.estado === "no-admitida" ? noAdmitidas : admitidas).push(c.operacion);
  return { admitidas, noAdmitidas };
}
