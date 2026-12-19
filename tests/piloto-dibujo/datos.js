// Escena determinista del banco: 1.000 tablas en cuadrícula y 3.000 relaciones.
// No usa distribución automática: el banco mide solo dibujo, navegación y zoom.
export const N = 1000;
export const COLUMNAS = 40;
export const PASO_X = 260;
export const PASO_Y = 200;
export const ANCHO = 180;
export const ALTO = 120;
export const CAMPOS = ["id integer", "nombre varchar", "estado varchar", "creado timestamp"];

export function tablas() {
  return Array.from({ length: N }, (_, i) => ({
    id: `t${i}`,
    x: (i % COLUMNAS) * PASO_X,
    y: Math.floor(i / COLUMNAS) * PASO_Y,
    titulo: `tabla_${i}`,
  }));
}

// Tres relaciones por tabla hacia i+1, i+7 e i+41 (módulo N): 3.000 en total.
export function relaciones() {
  const r = [];
  for (const salto of [1, 7, 41]) for (let i = 0; i < N; i++) r.push({ id: `r${r.length}`, de: i, a: (i + salto) % N });
  return r;
}

// Extensión de la escena en coordenadas de la escena.
export const EXTENSION = {
  ancho: (COLUMNAS - 1) * PASO_X + ANCHO,
  alto: (Math.ceil(N / COLUMNAS) - 1) * PASO_Y + ALTO,
};
