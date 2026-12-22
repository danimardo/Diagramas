// Adaptador de los bindings de Wails (único punto que los importa, ARCHITECTURE).
// Valida cada respuesta con Zod y convierte los rechazos en FalloDominio.
import { Events } from "@wailsio/runtime";
import { AplicacionService, PreferenciasService, RegistroService } from "../../bindings/diagramas/services";
import { RegistroEstado, SistemaApariencia } from "../../bindings/events";
import { aErrorDominio, aparienciaEventoDTO, estadoAplicacionDTO, preferenciasDTO, registroEventoDTO } from "../shared/contratos";
import { FalloDominio, type Puertos } from "../shared/puertos";

async function llamar<T>(promesa: Promise<unknown>, validar: (v: unknown) => T): Promise<T> {
  let valor: unknown;
  try {
    valor = await promesa;
  } catch (e) {
    throw new FalloDominio(aErrorDominio(e));
  }
  try {
    return validar(valor);
  } catch {
    throw new FalloDominio({ codigo: "APP-RESPUESTA-INVALIDA" });
  }
}

export function crearPuertosWails(): Puertos {
  return {
    aplicacion: {
      estado: () => llamar(AplicacionService.Estado(), (v) => estadoAplicacionDTO.parse(v)),
    },
    preferencias: {
      obtener: () => llamar(PreferenciasService.Obtener(), (v) => preferenciasDTO.parse(v)),
      actualizar: (c) => llamar(PreferenciasService.Actualizar({ clave: c.clave, valor: c.valor }), (v) => preferenciasDTO.parse(v)),
      restablecer: () => llamar(PreferenciasService.Restablecer(), (v) => preferenciasDTO.parse(v)),
    },
    registro: {
      registrar: (codigo, campos) => llamar(RegistroService.Registrar({ codigo, campos: campos ?? {} }), () => undefined),
    },
    sistema: {
      alCambiarApariencia: (cb) =>
        Events.On(SistemaApariencia, (ev) => {
          const r = aparienciaEventoDTO.safeParse(ev.data);
          if (r.success) cb(r.data);
        }),
      alCambiarRegistro: (cb) =>
        Events.On(RegistroEstado, (ev) => {
          const r = registroEventoDTO.safeParse(ev.data);
          if (r.success) cb(r.data.estado);
        }),
    },
  };
}
