// 005 RF-138 (PAR-016) · Qué se destaca al pasar el puntero, común a los dos
// motores: con un elemento, sus relaciones y los extremos; con una relación,
// ella y sus extremos. Sin relaciones no se destaca nada.
export interface Extremos {
  id: string;
  origen: string;
  destino: string;
}

export interface Destacado {
  relaciones: Set<string>;
  elementos: Set<string>;
}

export function destacar(id: string, relaciones: readonly Extremos[]): Destacado | undefined {
  const d: Destacado = { relaciones: new Set(), elementos: new Set() };
  for (const r of relaciones) {
    if (r.id !== id && r.origen !== id && r.destino !== id) continue;
    d.relaciones.add(r.id);
    d.elementos.add(r.origen).add(r.destino);
  }
  return d.relaciones.size > 0 ? d : undefined;
}

/** En una secuencia todo lo de un participante apunta a su línea de vida, y el rótulo de un mensaje, al mensaje. */
export function claveDeSecuencia(id: string): string {
  const [tipo, nombre] = id.split(":");
  if (tipo === "participante" || tipo === "activacion" || tipo === "linea-de-vida") return `linea-de-vida:${nombre}`;
  return tipo === "etiqueta-mensaje" ? `mensaje:${nombre}` : id;
}
