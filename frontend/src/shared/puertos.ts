// Puertos que la interfaz usa para hablar con Go. Solo src/adapters/ los
// implementa con los bindings de Wails; las pruebas usan dobles.
import { getContext, setContext } from "svelte";
import type { AparienciaSistema, CambioPreferencia, ErrorDominio, EstadoAplicacion, EstadoRegistro, Preferencias } from "./contratos";

export class FalloDominio extends Error implements ErrorDominio {
  readonly codigo: string;
  readonly parametros?: Record<string, string>;

  constructor(error: ErrorDominio) {
    super(error.codigo);
    this.name = "FalloDominio";
    this.codigo = error.codigo;
    if (error.parametros) this.parametros = error.parametros;
  }
}

export interface Puertos {
  aplicacion: { estado(): Promise<EstadoAplicacion> };
  preferencias: {
    obtener(): Promise<Preferencias>;
    actualizar(cambio: CambioPreferencia): Promise<Preferencias>;
    restablecer(): Promise<Preferencias>;
  };
  registro: { registrar(codigo: string, campos?: Record<string, string>): Promise<void> };
  sistema: {
    /** Devuelve la función que libera la suscripción. */
    alCambiarApariencia(cb: (a: AparienciaSistema) => void): () => void;
    alCambiarRegistro(cb: (e: EstadoRegistro) => void): () => void;
  };
}

const CLAVE = Symbol("puertos");

export function fijarPuertos(p: Puertos): void {
  setContext(CLAVE, p);
}

export function usarPuertos(): Puertos {
  const p = getContext<Puertos | undefined>(CLAVE);
  if (!p) throw new Error("Puertos sin fijar: el componente raíz debe llamar a fijarPuertos");
  return p;
}
