// 005 T012 · Enlace entre la ventana principal y la del lienzo. Go guarda el
// estado (documento, selección y si la ventana está abierta); cada ventana
// aplica los cambios de la otra e ignora el eco de los suyos.
import type { OrigenVentana, VentanaLienzo } from "../../shared/contratos-ventana-lienzo";
import type { PuertosVentanaLienzo } from "../../shared/puertos-ventana-lienzo";
import type { EstadoLienzo } from "../lienzo/estado.svelte";

/** Lo que la ventana necesita del modelo de un documento para releer sus vistas. */
export interface ModeloVistas {
  vistaModificada(vistaId: string, borrada: boolean): Promise<void>;
}

const INICIAL: VentanaLienzo = { disponible: false, abierta: false, documentoId: "", lenguaje: "", soloLectura: false, seleccion: [], origen: "" };

export class EnlaceLienzo {
  estado = $state<VentanaLienzo>(INICIAL);
  /** La última apertura no se pudo completar. */
  fallo = $state(false);
  #lienzo: EstadoLienzo | null = null;
  #soltar: (() => void) | null = null;
  #aplicando = false;
  #modelos: ((documentoId: string) => ModeloVistas | null | undefined) | null = null;

  constructor(
    private readonly puertos: PuertosVentanaLienzo,
    readonly origen: OrigenVentana,
  ) {}

  conectar(): () => void {
    let vivo = true;
    let evento = false;
    const fin = [
      this.puertos.alCambiar((e) => {
        evento = true;
        this.#recibir(e);
      }),
      this.puertos.alCambiarComplemento((c) => {
        if (this.#lienzo?.documentoId === c.documentoId) void this.#lienzo.sincronizar(c.revisionVisual);
      }),
      this.puertos.alCambiarVista((c) => void this.#modelos?.(c.documentoId)?.vistaModificada(c.vistaId, c.borrada)),
    ];
    void this.puertos.estado().then(
      (e) => {
        if (vivo && !evento) this.#recibir(e); // un evento es más reciente que esta respuesta
      },
      () => {},
    );
    return () => {
      vivo = false;
      fin.forEach((f) => f());
      this.#soltar?.();
    };
  }

  /** Modelos ya cargados en esta ventana: una vista renombrada o borrada fuera de ella los actualiza (014 RF-061c). */
  vincularModelos(buscar: (documentoId: string) => ModeloVistas | null | undefined): void {
    this.#modelos = buscar;
  }

  /** Lienzo cuya selección se comparte; null si no hay documento. */
  vincular(l: EstadoLienzo | null): void {
    if (this.#lienzo === l) return;
    this.#soltar?.();
    this.#lienzo = l;
    this.#soltar = l
      ? l.seleccion.suscribir((ids) => {
          if (this.#aplicando || !this.estado.abierta) return;
          void this.puertos.fijarSeleccion(l.documentoId, [...ids], this.origen).catch(() => {});
        })
      : null;
    this.#aplicarSeleccion();
  }

  #recibir(e: VentanaLienzo): void {
    this.estado = e;
    this.#aplicarSeleccion();
  }

  #aplicarSeleccion(): void {
    const e = this.estado;
    const l = this.#lienzo;
    if (!e.abierta || !l || l.documentoId !== e.documentoId || e.origen === this.origen) return;
    const antes = l.seleccion.ids;
    this.#aplicando = true;
    l.seleccion.fijar(e.seleccion);
    this.#aplicando = false;
    // Elegir en la estructura o en la búsqueda lleva el lienzo hasta el elemento.
    const nuevo = e.seleccion.find((id) => !antes.includes(id));
    if (this.origen === "lienzo" && nuevo) l.seleccion.pedirRevelar(nuevo);
  }

  async abrir(titulo: string): Promise<boolean> {
    this.fallo = false;
    try {
      await this.puertos.abrir(titulo);
      return true;
    } catch {
      this.fallo = true;
      return false;
    }
  }

  async cerrar(): Promise<void> {
    await this.puertos.cerrar().catch(() => {});
  }

  async anunciarDocumento(documentoId: string): Promise<void> {
    await this.puertos.fijarDocumento(documentoId).catch(() => {});
  }
}
