// 009 RF-115a y b · Puntas de las relaciones: cada tipo y color es un marcador
// SVG propio (`context-stroke` no está en todos los navegadores de escritorio).

export const TIPOS_PUNTA = ["flecha", "triangulo", "rombo", "rombo-hueco", "circulo", "cruz", "flecha-abierta", "defecto"] as const;

export interface Punta {
  id: string;
  tipo: string;
  color: string;
}

export function idPunta(tipo: string, color?: string): string {
  return `dg-punta-${tipo}${color ? `-${color.replace("#", "")}` : ""}`;
}

/** Los marcadores que necesitan unas relaciones, sin repetir. */
export function puntasDe(relaciones: readonly { puntaOrigen?: string | undefined; puntaDestino?: string | undefined; color?: string | undefined }[]): Punta[] {
  const out = new Map<string, Punta>();
  for (const r of relaciones) {
    for (const tipo of [r.puntaOrigen, r.puntaDestino]) {
      if (!tipo) continue;
      const id = idPunta(tipo, r.color);
      out.set(id, { id, tipo, color: r.color ?? "var(--canvas-relation)" });
    }
  }
  return [...out.values()];
}
