// 011 RF-042a · Nivel de detalle que cada lienzo está enseñando, para que
// «como se ve» de Exportar no dependa del motor de dibujo.
const niveles = new Map<string, string>();

export function fijarNivelVisto(documentoId: string, nivel: string): void {
  niveles.set(documentoId, nivel);
}

/** Nivel de exportación que corresponde a lo que enseña el lienzo. */
export function nivelExportacionVisto(documentoId: string): "titulos" | "claves" | "compacto" | "completo" {
  const n = niveles.get(documentoId);
  return n === "esquematico" ? "titulos" : n === "relaciones" ? "claves" : n === "compacto" ? "compacto" : "completo";
}
