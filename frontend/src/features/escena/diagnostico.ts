// Adaptación del DTO validado al tipo del compositor de diagnósticos
// (exactOptionalPropertyTypes no admite `undefined` explícito en los opcionales).
import type { DiagnosticoDTO } from "../../shared/contratos-escena";
import type { Diagnostico } from "../../shared/diagnosticos/diagnosticos";

export function aDiagnostico(d: DiagnosticoDTO): Diagnostico {
  return {
    codigo: d.codigo, gravedad: d.gravedad, clase: d.clase, documentoId: d.documentoId,
    ...(d.rango ? { rango: d.rango } : {}),
    ...(d.parametros ? { parametros: d.parametros } : {}),
  };
}
