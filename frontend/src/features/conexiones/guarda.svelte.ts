// Aviso antes de conectar a producción (RF-CONEX-02, CA-CONEX-05). Cada acción
// manual que abre una conexión pide paso; solo pregunta si la categoría es de
// producción y tiene el aviso activado. No cambia permisos ni solo lectura.
import type { Categoria, Conexion } from "../../shared/contratos-conexiones";

export class GuardaProduccion {
  pendiente = $state<{ conexion: Conexion; categoria: Categoria } | null>(null);
  #resolver: ((seguir: boolean) => void) | null = null;

  pedir(conexion: Conexion, categoria: Categoria | undefined): Promise<boolean> {
    if (categoria?.clase !== "produccion" || !categoria.avisoAlConectar) return Promise.resolve(true);
    this.responder(false);
    return new Promise((resolver) => {
      this.#resolver = resolver;
      this.pendiente = { conexion, categoria };
    });
  }

  responder(seguir: boolean): void {
    const resolver = this.#resolver;
    this.#resolver = null;
    this.pendiente = null;
    resolver?.(seguir);
  }
}
