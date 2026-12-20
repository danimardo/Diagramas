// Estado de la política y del actualizador en la ventana (016 T011). Se
// alimenta de los eventos de Go; no decide nada: Go aplica la guarda y la
// máquina de estados.
import type { EstadoActualizacion, EstadoPolitica } from "../../shared/contratos-distribucion";
import type { PuertosDistribucion } from "../../shared/puertos-distribucion";

export class EstadoDistribucion {
  politica = $state<EstadoPolitica | null>(null);
  actualizacion = $state<EstadoActualizacion | null>(null);
  readonly puertos: PuertosDistribucion;

  constructor(puertos: PuertosDistribucion) {
    this.puertos = puertos;
  }

  /** Oye los eventos y carga el estado inicial; devuelve la función que deja de oír. */
  conectar(): () => void {
    const liberar = [this.puertos.politica.alCambiar((e) => (this.politica = e)), this.puertos.actualizacion.alCambiar((e) => (this.actualizacion = e))];
    this.puertos.politica.estado().then(
      (e) => (this.politica ??= e),
      () => {},
    );
    this.puertos.actualizacion.estado().then(
      (e) => (this.actualizacion ??= e),
      () => {},
    );
    return () => liberar.forEach((f) => f());
  }

  get restringido(): boolean {
    return this.politica?.modo === "restringido";
  }

  buscar(): void {
    void this.puertos.actualizacion.buscar().catch(() => {});
  }
}
