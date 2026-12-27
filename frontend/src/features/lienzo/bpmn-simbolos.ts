// 008 RF-113d · Geometría de los símbolos BPMN, en un cuadro de 100 × 100;
// internal/export/bpmn.go dibuja la misma.

/** Trazos interiores de cada compuerta: «x1 y1 x2 y2». */
export const MARCAS_COMPUERTA: Readonly<Record<string, readonly (readonly [number, number, number, number])[]>> = {
  "compuerta-exclusiva": [[35, 35, 65, 65], [65, 35, 35, 65]],
  "compuerta-paralela": [[50, 26, 50, 74], [26, 50, 74, 50]],
  "compuerta-compleja": [[50, 26, 50, 74], [26, 50, 74, 50], [33, 33, 67, 67], [67, 33, 33, 67]],
};

export const PENTAGONO = "50,36 63.3,45.7 58.2,61.3 41.8,61.3 36.7,45.7";

/** Radios de los círculos de la compuerta inclusiva y de la basada en eventos. */
export const CIRCULOS_COMPUERTA: Readonly<Record<string, readonly number[]>> = {
  "compuerta-inclusiva": [22],
  "compuerta-eventos": [27, 21],
};
