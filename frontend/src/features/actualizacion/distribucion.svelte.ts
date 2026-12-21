// Estado de la política y del actualizador en la ventana (016 T011). Se
// alimenta de los eventos de Go; no decide nada: Go aplica la guarda y la
// máquina de estados.
import type { AvisoRestauracion, EstadoActualizacion, EstadoPolitica } from "../../shared/contratos-distribucion";
import type { PuertosDistribucion } from "../../shared/puertos-distribucion";

export class EstadoDistribucion {
  politica = $state<EstadoPolitica | null>(null);
  actualizacion = $state<EstadoActualizacion | null>(null);
  /** Se volvió a la versión anterior (T026): se muestra una vez, sin bloquear. */
  restauracion = $state<AvisoRestauracion | null>(null);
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
    // Una sola petición por arranque: Go borra el aviso al darlo.
    this.puertos.actualizacion.avisoRestauracion().then(
      (a) => {
        if (a.hay) this.restauracion = a;
      },
      () => {},
    );
    return () => liberar.forEach((f) => f());
  }

  get restringido(): boolean {
    return this.politica?.modo === "restringido";
  }

  descartarRestauracion(): void {
    this.restauracion = null;
  }

  buscar(): void {
    void this.puertos.actualizacion.buscar().catch(() => {});
  }
}
