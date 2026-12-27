// 006 · Niveles de detalle de RF-054 con los umbrales de D-006-1, y el
// registro de DBML en los puntos de extensión del lienzo (005).
import type { NivelDetalle } from "../../shared/contratos-modelo";
import { registrarNiveles, registrarTipoNodo, registrarTrazos } from "../lienzo/extensiones";
import { describirEnumeracion, describirNota, describirTabla, describirVistaBd } from "./descripcion";

/** D-006-1: zoom desde el que se aplica cada nivel. «Detallado» nunca sale del zoom. */
export const UMBRALES = { relaciones: 0.25, compacto: 0.4, completo: 0.45 } as const;

export interface ConfigNiveles {
  /** Nivel de todas las tablas no fijadas; null deja mandar al zoom. */
  global: NivelDetalle | null;
  porTabla: Record<string, { nivel: NivelDetalle; fijada: boolean }>;
}

export const SIN_NIVELES: ConfigNiveles = { global: null, porTabla: {} };

/** Nivel de una tabla: la fijada manda, después el global y, por último, el zoom. */
export function nivelEfectivo(cfg: ConfigNiveles, tabla: string, zoom: number): { nivel: NivelDetalle; fijada: boolean } {
  const propia = cfg.porTabla[tabla];
  if (propia?.fijada) return { nivel: propia.nivel, fijada: true };
  if (cfg.global) return { nivel: cfg.global, fijada: false };
  const nivel: NivelDetalle = zoom >= UMBRALES.completo ? "completo" : zoom >= UMBRALES.compacto ? "compacto" : zoom >= UMBRALES.relaciones ? "relaciones" : "esquematico";
  return { nivel, fijada: false };
}

let registrado = false;

/** Registra DBML en el lienzo: niveles por zoom, trazos de relación y tipos de nodo. Idempotente. */
export function registrarDbml(): void {
  if (registrado) return;
  registrado = true;
  registrarNiveles("dbml", {
    niveles: [
      { nivel: "esquematico", desde: 0 },
      { nivel: "relaciones", desde: UMBRALES.relaciones },
      { nivel: "compacto", desde: UMBRALES.compacto },
      { nivel: "completo", desde: UMBRALES.completo },
    ],
  });
  registrarTrazos("dbml", { fisica: "continuo", logica: "discontinuo", sugerida: "punteado", "uso-enumeracion": "continuo", "vista-bd": "raya-punto" });
  registrarTipoNodo("dbml", { tipo: "vista", describir: describirVistaBd });
  registrarTipoNodo("dbml", { tipo: "tabla", describir: describirTabla });
  registrarTipoNodo("dbml", { tipo: "grupo", contenedor: true });
  registrarTipoNodo("dbml", { tipo: "enumeracion", describir: describirEnumeracion });
  registrarTipoNodo("dbml", { tipo: "nota", describir: describirNota });
}
