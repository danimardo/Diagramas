// 017 T011 · Cálculo de una SerieMedida (data-model.md). Sin E/S, para poder
// probarlo solo.
export const VERSION_ESQUEMA = 1;
export const EJECUCIONES = 20;

/** Objetivos de RNF-071. `max`: no superar (percentil 95); `min`: no bajar (percentil 5). */
export const OBJETIVOS = {
  arranque: { unidad: "ms", max: 3000 },
  apertura: { unidad: "ms", max: 5000 },
  editor: { unidad: "ms", max: 100 },
  navegacion: { unidad: "fps", min: 45 },
  busqueda: { unidad: "ms", max: 1000 },
  exportacionSvg: { unidad: "ms", max: 5000 },
  memoria: { unidad: "bytes", max: 1024 ** 3 },
};

/** Percentil por rango más cercano: siempre es una de las medidas, sin interpolar. */
export function percentil(valores, p) {
  if (valores.length === 0) return null;
  const o = [...valores].sort((a, b) => a - b);
  return o[Math.max(0, Math.ceil((p / 100) * o.length) - 1)];
}

/** `cumple` es null si la serie no tiene las 20 ejecuciones o alguna falló. */
export function serie({ indicador, escenarioId, equipo, versionProducto, valores, fallos = [] }) {
  const o = OBJETIVOS[indicador];
  if (!o) throw new Error(`indicador desconocido: ${indicador}`);
  const p = o.min === undefined ? 95 : 5;
  const valor = percentil(valores, p);
  const completa = valores.length === EJECUCIONES && fallos.length === 0;
  return {
    version: VERSION_ESQUEMA,
    indicador,
    escenarioId,
    equipo,
    versionProducto,
    unidad: o.unidad,
    ejecuciones: valores,
    fallos,
    percentil: p,
    valor,
    objetivo: o.min ?? o.max,
    cumple: completa ? (o.min === undefined ? valor <= o.max : valor >= o.min) : null,
  };
}
