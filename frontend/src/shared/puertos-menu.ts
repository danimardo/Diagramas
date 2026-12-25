// Puerto de la barra de menú nativa (001 T053). Es opcional: la server build y
// el arnés aislado no tienen menú nativo.
export interface PuertosMenu {
  /** Envía a Go las etiquetas traducidas para (re)construir la barra. */
  fijarEtiquetas(etiquetas: Record<string, string>): Promise<void>;
  /** Envía a Go qué entradas condicionales proceden ahora (`renombrar`, `historial`, `comparar`). */
  fijarHabilitadas(acciones: string[]): Promise<void>;
  /** Cierra la ventana como «Salir» del menú, conservando el trabajo (RF-007). */
  salir?(): Promise<void>;
  /** Acción que se pulsó en el menú; devuelve la función que deja de oír. */
  alAccion(cb: (accion: string) => void): () => void;
}
