// 017 · Memoria (RNF-071). Con `onlyRenderVisibleElements`, @xyflow monta en el
// DOM todo nodo sin `measured`, esté o no a la vista, para medirlo. Cada
// reconstrucción de la lista perdía esa medida y volvía a montar el modelo
// entero para desmontarlo a continuación. Lógica pura, sin Svelte.

interface Medible {
  id: string;
  width?: number;
  height?: number;
  measured?: { width?: number; height?: number };
}

/** Pasa la medida anterior a los nodos nuevos que no han cambiado de tamaño. */
export function conservarMedidas<T extends Medible>(nuevos: readonly T[], anteriores: readonly T[]): T[] {
  const previos = new Map(anteriores.map((n) => [n.id, n]));
  return nuevos.map((n) => {
    const a = previos.get(n.id);
    return a?.measured && a.width === n.width && a.height === n.height ? { ...n, measured: a.measured } : n;
  });
}
