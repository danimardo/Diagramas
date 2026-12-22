// 014 · RF-061c: lo que el explorador puede hacer con una vista guardada.
// Las dos rechazan con FalloDominio.
export interface GestionVistas {
  renombrar(documentoId: string, vistaId: string, nombre: string): Promise<void>;
  borrar(documentoId: string, vistaId: string): Promise<void>;
}
