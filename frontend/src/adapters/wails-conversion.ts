// Adaptador de 007 (único punto que importa los bindings, ARCHITECTURE): conversión de secuencias.
import { ConversionService, MotorPlantUMLService } from "../../bindings/diagramas/services";
import { informeConversionDTO, motorPlantUMLDTO } from "../shared/contratos-conversion";
import { documentoDTO } from "../shared/contratos-espacio";
import type { PuertosConversion } from "../shared/puertos-conversion";
import { llamar } from "./wails-espacio";

export function crearPuertosConversionWails(): PuertosConversion {
  return {
    previsualizar: (documentoId, revision, destino) => llamar(ConversionService.Previsualizar({ documentoId, revision, destino }), informeConversionDTO),
    crear: (documentoId, revision, destino, huella) => llamar(ConversionService.Crear({ documentoId, revision, destino, ...(huella ? { huella } : {}) }), documentoDTO),
    motor: {
      estado: () => llamar(MotorPlantUMLService.Estado(), motorPlantUMLDTO),
      configurar: (javaRuta, motorRuta) => llamar(MotorPlantUMLService.Configurar({ javaRuta, motorRuta }), motorPlantUMLDTO),
    },
  };
}
