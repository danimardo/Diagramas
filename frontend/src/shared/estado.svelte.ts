// Estado de la ventana compartido por las funcionalidades: preferencias,
// estado de la aplicación y apariencia efectiva (contracts/servicios.md).
import { calcularAtributos, type Atributos } from "./apariencia";
import { validarCambio, type ClavePreferencia, type EstadoAplicacion, type EstadoRegistro, type Idioma, type Preferencias } from "./contratos";
import { resolverIdioma } from "./i18n/index.svelte";
import { FalloDominio, type Puertos } from "./puertos";

const INICIALES: Preferencias = { idioma: "sistema", apariencia: "sistema", efectos: "automatico", autoguardado: "desactivado", intervaloGuardado: "30", recalculoModo: "predeterminado", recalculoUmbral: "10", inicio: "restaurar", cierre: "preguntar", notificarAlta: "activado", notificarMedia: "activado", notificarBaja: "activado", notificarInformativa: "desactivado", complementoVisual: "local" };
const APP_INICIAL: EstadoAplicacion = {
  version: "",
  depuracion: false,
  idiomaSistema: "es",
  temaSistema: "claro",
  transparencia: true,
  movimientoReducido: false,
  preferenciasIlegibles: false,
};

export interface EstadoVentana {
  readonly preferencias: Preferencias;
  readonly app: EstadoAplicacion;
  readonly errores: Partial<Record<ClavePreferencia, string>>;
  readonly registro: EstadoRegistro;
  readonly idioma: Idioma;
  readonly atributos: Atributos;
  readonly depuracion: boolean;
  readonly ilegibles: boolean;
  readonly cargado: boolean;
  cargar(): Promise<void>;
  cambiar(clave: ClavePreferencia, valor: string): Promise<void>;
  restablecer(): Promise<void>;
  refrescarSistema(): Promise<void>;
  fijarRegistro(e: EstadoRegistro): void;
}

const codigoDe = (e: unknown) => (e instanceof FalloDominio ? e.codigo : "APP-ERROR-DESCONOCIDO");

export function crearEstado(puertos: Puertos): EstadoVentana {
  let preferencias = $state<Preferencias>({ ...INICIALES });
  let app = $state<EstadoAplicacion>({ ...APP_INICIAL });
  let errores = $state<Partial<Record<ClavePreferencia, string>>>({});
  let registro = $state<EstadoRegistro>("activo");
  let cargado = $state(false);
  // Número de la última petición de cambio por clave: solo esa se aplica.
  const ultima: Partial<Record<ClavePreferencia, number>> = {};
  let secuencia = 0;

  const idioma = $derived(resolverIdioma(preferencias.idioma, app.idiomaSistema));
  const atributos = $derived(
    calcularAtributos(preferencias, {
      tema: app.temaSistema,
      transparencia: app.transparencia,
      movimientoReducido: app.movimientoReducido,
    }),
  );

  async function refrescarSistema() {
    try {
      app = await puertos.aplicacion.estado();
    } catch {
      // Sin estado del sistema se mantiene el último conocido.
    }
  }

  return {
    get preferencias() {
      return preferencias;
    },
    get app() {
      return app;
    },
    get errores() {
      return errores;
    },
    get registro() {
      return registro;
    },
    get idioma() {
      return idioma;
    },
    get atributos() {
      return atributos;
    },
    get depuracion() {
      return app.depuracion;
    },
    get ilegibles() {
      return app.preferenciasIlegibles;
    },
    get cargado() {
      return cargado;
    },
    async cargar() {
      await refrescarSistema();
      try {
        preferencias = await puertos.preferencias.obtener();
      } catch {
        preferencias = { ...INICIALES };
      }
      cargado = true;
    },
    async cambiar(clave, valor) {
      const local = validarCambio({ clave, valor });
      if (local) {
        errores = { ...errores, [clave]: local };
        return;
      }
      const n = ++secuencia;
      ultima[clave] = n;
      try {
        const r = await puertos.preferencias.actualizar({ clave, valor });
        if (ultima[clave] !== n) return;
        preferencias = r;
        const { [clave]: _quitado, ...resto } = errores;
        errores = resto;
      } catch (e) {
        if (ultima[clave] !== n) return;
        errores = { ...errores, [clave]: codigoDe(e) };
      }
    },
    async restablecer() {
      try {
        preferencias = await puertos.preferencias.restablecer();
        errores = {};
      } catch (e) {
        errores = { ...errores, idioma: codigoDe(e) };
      }
      await refrescarSistema();
    },
    refrescarSistema,
    fijarRegistro(e) {
      registro = e;
    },
  };
}
